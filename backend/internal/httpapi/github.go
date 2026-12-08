package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend/internal/github"
	"backend/internal/store"
)

const (
	oauthStateTTL = 10 * time.Minute

	// Состояния студента в репозитории команды (поле state в ответах).
	stateNotLinked  = "not_linked"  // не привязал GitHub
	stateLinked     = "linked"      // привязал, репозитория ещё нет
	stateNotInvited = "not_invited" // репозиторий есть, но доступ не выдан
	stateUnknown    = "unknown"     // GitHub не ответил
)

var errGitHubOff = errors.New("интеграция с GitHub не настроена")

// ---------- состояние входа через GitHub ----------
// Возврат с GitHub — это переход в браузере без заголовка Authorization, поэтому
// пользователя определяем по подписанному параметру state (он же защищает от CSRF).

func (a *API) stateMAC(payload string) []byte {
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte("github-oauth-state:" + payload))
	return mac.Sum(nil)
}

func (a *API) signState(userID string, exp time.Time) string {
	payload := userID + "|" + strconv.FormatInt(exp.Unix(), 10)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(a.stateMAC(payload))
}

func (a *API) verifyState(state string) (string, bool) {
	rawPayload, rawMAC, ok := strings.Cut(state, ".")
	if !ok {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(rawPayload)
	if err != nil {
		return "", false
	}
	gotMAC, err := base64.RawURLEncoding.DecodeString(rawMAC)
	if err != nil || !hmac.Equal(gotMAC, a.stateMAC(string(payload))) {
		return "", false
	}
	userID, expRaw, ok := strings.Cut(string(payload), "|")
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if !ok || err != nil || time.Now().Unix() > exp {
		return "", false
	}
	return userID, true
}

// ---------- привязка аккаунта ----------

type githubStatusResponse struct {
	Enabled      bool   `json:"enabled"`
	Org          string `json:"org,omitempty"`
	TemplateRepo string `json:"templateRepo,omitempty"`
}

func (a *API) githubStatus(w http.ResponseWriter, r *http.Request) {
	if a.gh == nil {
		writeJSON(w, http.StatusOK, githubStatusResponse{})
		return
	}
	writeJSON(w, http.StatusOK, githubStatusResponse{Enabled: true, Org: a.gh.Org(), TemplateRepo: a.gh.TemplateRepo()})
}

// startGitHubLink отдаёт адрес входа через GitHub; фронтенд переходит по нему.
func (a *API) startGitHubLink(w http.ResponseWriter, r *http.Request) {
	if a.gh == nil {
		writeError(w, http.StatusServiceUnavailable, errGitHubOff.Error())
		return
	}
	state := a.signState(userFromContext(r.Context()).ID, time.Now().Add(oauthStateTTL))
	writeJSON(w, http.StatusOK, map[string]string{"url": a.gh.AuthorizeURL(state)})
}

// githubCallback принимает пользователя после входа через GitHub и всегда
// возвращает его в профиль, сообщая итог в параметре github.
func (a *API) githubCallback(w http.ResponseWriter, r *http.Request) {
	back := func(result string) {
		http.Redirect(w, r, a.cfg.AppURL+"/dashboard/profile?github="+result, http.StatusFound)
	}
	if a.gh == nil {
		back("disabled")
		return
	}
	q := r.URL.Query()
	userID, ok := a.verifyState(q.Get("state"))
	switch {
	case !ok:
		back("expired")
		return
	case q.Get("error") != "":
		back("denied") // пользователь отказался
		return
	case q.Get("code") == "":
		back("failed")
		return
	}

	token, err := a.gh.ExchangeCode(r.Context(), q.Get("code"))
	if err != nil {
		log.Println("github: обмен кода:", err)
		back("failed")
		return
	}
	ghUser, err := a.gh.UserFromToken(r.Context(), token)
	if err != nil {
		log.Println("github: получение пользователя:", err)
		back("failed")
		return
	}
	if err := a.store.LinkGitHub(r.Context(), userID, ghUser.ID, ghUser.Login); errors.Is(err, store.ErrGitHubTaken) {
		back("taken")
		return
	} else if err != nil {
		log.Println("github: сохранение привязки:", err)
		back("failed")
		return
	}
	// Если команды студента уже получили репозитории, сразу выдаём ему доступ.
	a.syncUserTeams(r.Context(), userID)
	back("linked")
}

// ---------- доступы к репозиториям ----------

// syncTeamAccess выдаёт участникам с привязанным GitHub права на репозиторий:
// лидеру maintain, остальным push. Вызов идемпотентен: им же обновляются права
// при смене лидера. Возвращает false, если хотя бы одно приглашение не удалось.
func (a *API) syncTeamAccess(ctx context.Context, team store.Group, repo string, logins map[string]string) bool {
	allOK := true
	for _, m := range team.Members {
		login := logins[m.ID]
		if login == "" {
			continue
		}
		perm := github.PermMember
		if m.ID == team.LeaderID {
			perm = github.PermLeader
		}
		if err := a.gh.Invite(ctx, repo, login, perm); err != nil {
			log.Printf("github: приглашение %s в %s: %v", login, repo, err)
			allOK = false
		}
	}
	return allOK
}

func memberIDs(team store.Group) []string {
	ids := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		ids = append(ids, m.ID)
	}
	return ids
}

// syncTeam пересчитывает доступы одной команды, если у неё есть репозиторий.
func (a *API) syncTeam(ctx context.Context, team store.Group) {
	if a.gh == nil {
		return
	}
	repo, err := a.store.TeamRepoByTeam(ctx, team.ID)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			log.Println("github: репозиторий команды:", err)
		}
		return
	}
	logins, err := a.store.GitHubLogins(ctx, memberIDs(team))
	if err != nil {
		log.Println("github: логины участников:", err)
		return
	}
	a.syncTeamAccess(ctx, team, repo.Name, logins)
}

// syncUserTeams выдаёт доступ студенту во все репозитории его команд.
func (a *API) syncUserTeams(ctx context.Context, userID string) {
	teams, err := a.store.TeamsForUser(ctx, userID)
	if err != nil {
		log.Println("github: команды студента:", err)
		return
	}
	for _, team := range teams {
		a.syncTeam(ctx, team)
		// Коммиты, сделанные до привязки, теперь можно приписать этому студенту.
		if err := a.store.RematchTeamCommits(ctx, team.ID); err != nil {
			log.Println("github: сопоставление коммитов:", err)
		}
	}
}

// ---------- представление для интерфейса ----------

type memberGitHub struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Login  string `json:"githubLogin"`
	State  string `json:"state"`
	Leader bool   `json:"leader"`
}

type repoView struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type teamGitHubView struct {
	TeamID    string         `json:"teamId"`
	Enabled   bool           `json:"enabled"`
	Repo      *repoView      `json:"repo"`
	Members   []memberGitHub `json:"members"`
	CanCreate bool           `json:"canCreate"` // зритель — лидер с GitHub, а репозитория нет
}

func (a *API) buildTeamView(ctx context.Context, team store.Group, repo *store.TeamRepo, logins map[string]string, viewerID string) teamGitHubView {
	view := teamGitHubView{
		TeamID:  team.ID,
		Enabled: a.gh != nil,
		Members: make([]memberGitHub, 0, len(team.Members)),
	}
	var states map[string]string
	statesFailed := false
	if repo != nil {
		view.Repo = &repoView{Name: repo.Name}
		if a.gh != nil {
			view.Repo.URL = a.gh.RepoURL(repo.Name)
			var err error
			if states, err = a.gh.CollaboratorStates(ctx, repo.Name); err != nil {
				log.Printf("github: статусы приглашений %s: %v", repo.Name, err)
				statesFailed = true
			}
		}
	}
	for _, m := range team.Members {
		login := logins[m.ID]
		state := stateNotLinked
		switch {
		case login == "":
		case repo == nil:
			state = stateLinked
		case statesFailed || a.gh == nil:
			state = stateUnknown
		default:
			if s, ok := states[strings.ToLower(login)]; ok {
				state = s
			} else {
				state = stateNotInvited
			}
		}
		view.Members = append(view.Members, memberGitHub{
			UserID: m.ID, Name: m.Name, Login: login, State: state, Leader: m.ID == team.LeaderID,
		})
	}
	view.CanCreate = a.gh != nil && repo == nil && team.LeaderID == viewerID && logins[viewerID] != ""
	return view
}

func isMember(team store.Group, userID string) bool {
	for _, m := range team.Members {
		if m.ID == userID {
			return true
		}
	}
	return false
}

// loadTeamForMember возвращает команду, если студент в ней состоит. Для чужой или
// несуществующей команды отвечает 404 (не раскрывая, существует ли она).
func (a *API) loadTeamForMember(w http.ResponseWriter, r *http.Request) (store.Group, bool) {
	team, err := a.store.TeamByID(r.Context(), r.PathValue("id"))
	if err == nil && isMember(team, userFromContext(r.Context()).ID) {
		return team, true
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		serverError(w, err)
		return store.Group{}, false
	}
	writeError(w, http.StatusNotFound, "команда не найдена")
	return store.Group{}, false
}

func (a *API) viewForTeam(ctx context.Context, team store.Group, viewerID string) (teamGitHubView, error) {
	var repo *store.TeamRepo
	if r, err := a.store.TeamRepoByTeam(ctx, team.ID); err == nil {
		repo = &r
	} else if !errors.Is(err, store.ErrNotFound) {
		return teamGitHubView{}, err
	}
	logins, err := a.store.GitHubLogins(ctx, memberIDs(team))
	if err != nil {
		return teamGitHubView{}, err
	}
	return a.buildTeamView(ctx, team, repo, logins, viewerID), nil
}

// getTeamGitHub — состояние GitHub для команды студента.
func (a *API) getTeamGitHub(w http.ResponseWriter, r *http.Request) {
	team, ok := a.loadTeamForMember(w, r)
	if !ok {
		return
	}
	view, err := a.viewForTeam(r.Context(), team, userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

const maxReadmeBytes = 100 << 10

type readmeResponse struct {
	HasRepo   bool   `json:"hasRepo"`
	Exists    bool   `json:"exists"`
	Name      string `json:"name,omitempty"`
	Content   string `json:"content,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// writeReadme отвечает текстом README из корня репозитория команды.
func (a *API) writeReadme(w http.ResponseWriter, r *http.Request, teamID string) {
	if a.gh == nil {
		writeError(w, http.StatusServiceUnavailable, errGitHubOff.Error())
		return
	}
	repo, err := a.store.TeamRepoByTeam(r.Context(), teamID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, readmeResponse{})
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	name, content, err := a.gh.Readme(r.Context(), repo.Name)
	if errors.Is(err, github.ErrNoReadme) {
		writeJSON(w, http.StatusOK, readmeResponse{HasRepo: true})
		return
	} else if err != nil {
		log.Printf("github: README %s: %v", repo.Name, err)
		writeError(w, http.StatusBadGateway, "GitHub не ответил, попробуйте позже")
		return
	}
	resp := readmeResponse{HasRepo: true, Exists: true, Name: name, Content: content}
	if len(content) > maxReadmeBytes {
		resp.Content = strings.ToValidUTF8(content[:maxReadmeBytes], "")
		resp.Truncated = true
	}
	writeJSON(w, http.StatusOK, resp)
}

// getTeamReadme — README команды для её участника.
func (a *API) getTeamReadme(w http.ResponseWriter, r *http.Request) {
	team, ok := a.loadTeamForMember(w, r)
	if !ok {
		return
	}
	a.writeReadme(w, r, team.ID)
}

// getTeacherTeamReadme — README любой команды для преподавателя.
func (a *API) getTeacherTeamReadme(w http.ResponseWriter, r *http.Request) {
	team, err := a.store.TeamByID(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "команда не найдена")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	a.writeReadme(w, r, team.ID)
}

// listTeacherTeamsGitHub — состояние GitHub всех команд (для преподавателя).
func (a *API) listTeacherTeamsGitHub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	teams, err := a.store.TeamsForTeacher(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	repos, err := a.store.TeamRepos(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	var allIDs []string
	for _, t := range teams {
		allIDs = append(allIDs, memberIDs(t)...)
	}
	logins, err := a.store.GitHubLogins(ctx, allIDs)
	if err != nil {
		serverError(w, err)
		return
	}

	// Статусы приглашений запрашиваются у GitHub, поэтому команды обрабатываем параллельно.
	views := make([]teamGitHubView, len(teams))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, team := range teams {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var repo *store.TeamRepo
			if r, ok := repos[team.ID]; ok {
				repo = &r
			}
			views[i] = a.buildTeamView(ctx, team, repo, logins, "")
		}()
	}
	wg.Wait()
	writeJSON(w, http.StatusOK, views)
}

// requireTeamLeader проверяет, что запрос делает лидер команды с привязанным GitHub.
func (a *API) requireTeamLeader(w http.ResponseWriter, r *http.Request) (store.Group, bool) {
	if a.gh == nil {
		writeError(w, http.StatusServiceUnavailable, errGitHubOff.Error())
		return store.Group{}, false
	}
	team, ok := a.loadTeamForMember(w, r)
	if !ok {
		return store.Group{}, false
	}
	me := userFromContext(r.Context())
	if team.LeaderID != me.ID {
		writeError(w, http.StatusForbidden, "репозиторием команды управляет только лидер")
		return store.Group{}, false
	}
	if me.GitHubLogin == "" {
		writeError(w, http.StatusBadRequest, "сначала привяжите GitHub в профиле")
		return store.Group{}, false
	}
	return team, true
}

// createTeamRepo создаёт репозиторий команды из шаблона курса и приглашает участников.
func (a *API) createTeamRepo(w http.ResponseWriter, r *http.Request) {
	team, ok := a.requireTeamLeader(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := userFromContext(ctx)
	name := github.RepoName(team.Name, team.ID)

	if err := a.store.ClaimTeamRepo(ctx, team.ID, name, me.ID); errors.Is(err, store.ErrRepoExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	err := a.gh.CreateRepoFromTemplate(ctx, name, "Командный проект «"+team.Name+"»")
	if err != nil && !errors.Is(err, github.ErrRepoExists) {
		// Репозиторий не создан — снимаем закрепление, чтобы можно было повторить.
		if relErr := a.store.ReleaseTeamRepo(ctx, team.ID); relErr != nil {
			log.Println("github: снятие закрепления репозитория:", relErr)
		}
		log.Println("github: создание репозитория:", err)
		writeError(w, http.StatusBadGateway, "GitHub не смог создать репозиторий, попробуйте позже")
		return
	}

	logins, err := a.store.GitHubLogins(ctx, memberIDs(team))
	if err != nil {
		serverError(w, err)
		return
	}
	a.syncTeamAccess(ctx, team, name, logins) // сбои видны в статусах участников, повторить можно кнопкой
	a.syncTeamCommitsAsync(team.ID, name)
	repo := store.TeamRepo{TeamID: team.ID, Name: name}
	writeJSON(w, http.StatusCreated, a.buildTeamView(ctx, team, &repo, logins, me.ID))
}

// resendTeamInvites повторно выдаёт доступы участникам (например, после сбоя GitHub).
func (a *API) resendTeamInvites(w http.ResponseWriter, r *http.Request) {
	team, ok := a.requireTeamLeader(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	repo, err := a.store.TeamRepoByTeam(ctx, team.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "репозиторий команды ещё не создан")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	logins, err := a.store.GitHubLogins(ctx, memberIDs(team))
	if err != nil {
		serverError(w, err)
		return
	}
	a.syncTeamAccess(ctx, team, repo.Name, logins)
	writeJSON(w, http.StatusOK, a.buildTeamView(ctx, team, &repo, logins, userFromContext(ctx).ID))
}
