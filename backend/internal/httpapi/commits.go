package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend/internal/store"
)

const (
	syncCommitPages    = 3  // до 300 последних коммитов за ручную синхронизацию
	detailsPerSync     = 60 // сколько коммитов дообогащать статистикой за один проход
	detailsConcurrency = 4
	maxWebhookBody     = 5 << 20
)

// ---------- синхронизация ----------

// syncTeamCommits загружает коммиты репозитория команды и дообогащает их статистикой
// (additions, deletions, файлы). Повторный вызов безопасен: известные коммиты не
// дублируются, а статистика догружается для тех, у кого её ещё нет.
func (a *API) syncTeamCommits(ctx context.Context, teamID, repoName string) (int, error) {
	branch, err := a.gh.DefaultBranch(ctx, repoName)
	if err != nil {
		return 0, err
	}
	commits, err := a.gh.ListCommits(ctx, repoName, branch, syncCommitPages)
	if err != nil {
		return 0, err
	}
	for _, c := range commits {
		err := a.store.AddCommit(ctx, store.Commit{
			TeamID: teamID, RepoName: repoName, SHA: c.SHA, Message: c.Message,
			AuthorLogin: c.AuthorLogin, AuthorName: c.AuthorName, AuthorEmail: c.AuthorEmail,
			Branch: branch, URL: c.URL, CommittedAt: c.CommittedAt,
		})
		if err != nil {
			return 0, err
		}
	}
	a.enrichCommits(ctx, teamID, repoName)
	return len(commits), nil
}

// enrichCommits догружает статистику недостающих коммитов и пересчитывает авторов.
// Сбой по отдельному коммиту не фатален: он повторится при следующей синхронизации.
func (a *API) enrichCommits(ctx context.Context, teamID, repoName string) {
	if err := a.store.RematchTeamCommits(ctx, teamID); err != nil {
		log.Println("github: сопоставление коммитов:", err)
	}
	shas, err := a.store.CommitsWithoutDetails(ctx, teamID, detailsPerSync)
	if err != nil {
		log.Println("github: коммиты без статистики:", err)
		return
	}
	sem := make(chan struct{}, detailsConcurrency)
	var wg sync.WaitGroup
	for _, sha := range shas {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			d, err := a.gh.CommitDetails(ctx, repoName, sha)
			if err != nil {
				log.Printf("github: детали коммита %s/%s: %v", repoName, sha, err)
				return
			}
			files := make([]store.CommitFile, 0, len(d.Files))
			for _, f := range d.Files {
				files = append(files, store.CommitFile{Path: f.Path, Status: f.Status})
			}
			if err := a.store.SetCommitDetails(ctx, repoName, sha, d.Additions, d.Deletions, files); err != nil {
				log.Println("github: сохранение деталей коммита:", err)
			}
		}()
	}
	wg.Wait()
}

// syncTeamCommitsAsync — первичная загрузка коммитов в фоне (после создания репозитория).
func (a *API) syncTeamCommitsAsync(teamID, repoName string) {
	if a.gh == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if _, err := a.syncTeamCommits(ctx, teamID, repoName); err != nil {
			log.Printf("github: первичная синхронизация коммитов %s: %v", repoName, err)
		}
	}()
}

// ---------- webhook ----------

func validSignature(secret, body []byte, header string) bool {
	hexSig, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSig)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

type pushPayload struct {
	Ref        string `json:"ref"`
	Deleted    bool   `json:"deleted"`
	Repository struct {
		Name     string `json:"name"`
		FullName string `json:"full_name"`
	} `json:"repository"`
	Commits []struct {
		ID        string    `json:"id"`
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
		URL       string    `json:"url"`
		Author    struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Username string `json:"username"`
		} `json:"author"`
		Added    []string `json:"added"`
		Removed  []string `json:"removed"`
		Modified []string `json:"modified"`
	} `json:"commits"`
}

// githubWebhook принимает события GitHub App. Нужны только push; остальные
// подтверждаются без обработки.
func (a *API) githubWebhook(w http.ResponseWriter, r *http.Request) {
	if a.gh == nil || len(a.cfg.GitHubWebhookSecret) == 0 {
		writeError(w, http.StatusServiceUnavailable, "приём webhook GitHub не настроен")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody))
	if err != nil || !validSignature(a.cfg.GitHubWebhookSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		writeError(w, http.StatusUnauthorized, "неверная подпись webhook")
		return
	}
	if r.Header.Get("X-GitHub-Event") != "push" {
		w.WriteHeader(http.StatusNoContent) // ping и прочие события
		return
	}
	var p pushPayload
	if err := json.Unmarshal(body, &p); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	branch, isBranch := strings.CutPrefix(p.Ref, "refs/heads/")
	// Чужие организации и удаления веток игнорируем.
	if !isBranch || p.Deleted || !strings.EqualFold(p.Repository.FullName, a.gh.Org()+"/"+p.Repository.Name) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	repo, err := a.store.TeamRepoByName(r.Context(), p.Repository.Name)
	if errors.Is(err, store.ErrNotFound) {
		w.WriteHeader(http.StatusNoContent) // не репозиторий команды
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	for _, c := range p.Commits {
		var files []store.CommitFile
		for _, f := range c.Added {
			files = append(files, store.CommitFile{Path: f, Status: "added"})
		}
		for _, f := range c.Modified {
			files = append(files, store.CommitFile{Path: f, Status: "modified"})
		}
		for _, f := range c.Removed {
			files = append(files, store.CommitFile{Path: f, Status: "removed"})
		}
		err := a.store.AddCommit(r.Context(), store.Commit{
			TeamID: repo.TeamID, RepoName: repo.Name, SHA: c.ID, Message: c.Message,
			AuthorLogin: c.Author.Username, AuthorName: c.Author.Name, AuthorEmail: c.Author.Email,
			Branch: branch, Files: files, URL: c.URL, CommittedAt: c.Timestamp,
		})
		if err != nil {
			serverError(w, err)
			return
		}
	}
	// Статистику (additions/deletions) берём из API уже после ответа: у GitHub на webhook 10 секунд.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		a.enrichCommits(ctx, repo.TeamID, repo.Name)
	}()
	w.WriteHeader(http.StatusAccepted)
}

// ---------- статистика для преподавателя ----------

type contributionStat struct {
	UserID       string     `json:"userId,omitempty"`
	Commits      int        `json:"commits"`
	Percent      float64    `json:"percent"` // доля от всех коммитов команды, 0..100
	Additions    int        `json:"additions"`
	Deletions    int        `json:"deletions"`
	LastCommitAt *time.Time `json:"lastCommitAt,omitempty"`
}

type teamContribution struct {
	TeamID   string             `json:"teamId"`
	Total    int                `json:"total"`
	Members  []contributionStat `json:"members"`
	Unlinked *contributionStat  `json:"unlinked"` // nil, если непривязанных коммитов нет
}

func percentOf(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

func buildContributions(teams []store.Group, rows []store.ContributionRow) []teamContribution {
	byTeam := map[string][]store.ContributionRow{}
	for _, row := range rows {
		byTeam[row.TeamID] = append(byTeam[row.TeamID], row)
	}
	out := make([]teamContribution, 0, len(teams))
	for _, team := range teams {
		tc := teamContribution{TeamID: team.ID, Members: make([]contributionStat, 0, len(team.Members))}
		stats := map[string]*contributionStat{}
		for _, m := range team.Members {
			tc.Members = append(tc.Members, contributionStat{UserID: m.ID})
			stats[m.ID] = &tc.Members[len(tc.Members)-1]
		}
		var unlinked contributionStat
		for _, row := range byTeam[team.ID] {
			tc.Total += row.Commits
			target := stats[row.StudentID]
			if target == nil {
				target = &unlinked // нет студента (или он уже вышел из команды)
			}
			target.Commits += row.Commits
			target.Additions += row.Additions
			target.Deletions += row.Deletions
			if t := row.LastCommitAt; target.LastCommitAt == nil || t.After(*target.LastCommitAt) {
				target.LastCommitAt = &t
			}
		}
		for i := range tc.Members {
			tc.Members[i].Percent = percentOf(tc.Members[i].Commits, tc.Total)
		}
		if unlinked.Commits > 0 {
			unlinked.Percent = percentOf(unlinked.Commits, tc.Total)
			tc.Unlinked = &unlinked
		}
		out = append(out, tc)
	}
	return out
}

// listTeacherContributions — вклад участников во все команды.
func (a *API) listTeacherContributions(w http.ResponseWriter, r *http.Request) {
	teams, err := a.store.TeamsForTeacher(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	rows, err := a.store.Contributions(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, buildContributions(teams, rows))
}

type commitFileView struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

type commitView struct {
	SHA         string           `json:"sha"`
	Message     string           `json:"message"`
	AuthorName  string           `json:"authorName"` // имя на платформе, иначе имя из git
	AuthorLogin string           `json:"authorLogin"`
	StudentID   string           `json:"studentId,omitempty"`
	Branch      string           `json:"branch"`
	Additions   int              `json:"additions"`
	Deletions   int              `json:"deletions"`
	Files       []commitFileView `json:"files"`
	HasDetails  bool             `json:"hasDetails"`
	URL         string           `json:"url"`
	CommittedAt time.Time        `json:"committedAt"`
}

type commitListResponse struct {
	Total   int          `json:"total"`
	Commits []commitView `json:"commits"`
}

func queryInt(r *http.Request, key string, def, min, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || n < min {
		return def
	}
	return min2(n, max)
}

func min2(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (a *API) teacherTeam(w http.ResponseWriter, r *http.Request) (store.Group, bool) {
	team, err := a.store.TeamByID(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "команда не найдена")
		return store.Group{}, false
	} else if err != nil {
		serverError(w, err)
		return store.Group{}, false
	}
	return team, true
}

// listTeacherTeamCommits — коммиты команды; ?author=<id студента | unlinked>&limit=&offset=.
func (a *API) listTeacherTeamCommits(w http.ResponseWriter, r *http.Request) {
	team, ok := a.teacherTeam(w, r)
	if !ok {
		return
	}
	author := strings.TrimSpace(r.URL.Query().Get("author"))
	commits, total, err := a.store.TeamCommits(r.Context(), team.ID, author,
		queryInt(r, "limit", 30, 1, 100), queryInt(r, "offset", 0, 0, 1_000_000))
	if err != nil {
		serverError(w, err)
		return
	}
	names := make(map[string]string, len(team.Members))
	for _, m := range team.Members {
		names[m.ID] = m.Name
	}
	resp := commitListResponse{Total: total, Commits: make([]commitView, 0, len(commits))}
	for _, c := range commits {
		name := names[c.StudentID]
		if name == "" {
			name = c.AuthorName
		}
		if name == "" {
			name = c.AuthorLogin
		}
		files := make([]commitFileView, 0, len(c.Files))
		for _, f := range c.Files {
			files = append(files, commitFileView(f))
		}
		resp.Commits = append(resp.Commits, commitView{
			SHA: c.SHA, Message: c.Message, AuthorName: name, AuthorLogin: c.AuthorLogin,
			StudentID: c.StudentID, Branch: c.Branch, Additions: c.Additions, Deletions: c.Deletions,
			Files: files, HasDetails: c.DetailsLoaded, URL: c.URL, CommittedAt: c.CommittedAt,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// syncTeacherTeamCommits — ручная синхронизация коммитов команды.
func (a *API) syncTeacherTeamCommits(w http.ResponseWriter, r *http.Request) {
	if a.gh == nil {
		writeError(w, http.StatusServiceUnavailable, errGitHubOff.Error())
		return
	}
	team, ok := a.teacherTeam(w, r)
	if !ok {
		return
	}
	repo, err := a.store.TeamRepoByTeam(r.Context(), team.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "репозиторий команды ещё не создан")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	n, err := a.syncTeamCommits(r.Context(), team.ID, repo.Name)
	if err != nil {
		log.Printf("github: синхронизация коммитов %s: %v", repo.Name, err)
		writeError(w, http.StatusBadGateway, "GitHub не ответил, попробуйте позже")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"fetched": n})
}
