package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// CommitFile — изменённый в коммите файл; Status: added | modified | removed.
type CommitFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

// Commit — коммит репозитория команды.
type Commit struct {
	TeamID        string
	RepoName      string
	SHA           string
	Message       string
	AuthorLogin   string
	AuthorName    string
	AuthorEmail   string
	StudentID     string // "" — автор не сопоставлен ни с одним участником команды
	Branch        string
	Additions     int
	Deletions     int
	Files         []CommitFile
	DetailsLoaded bool
	URL           string
	CommittedAt   time.Time
}

// ContributionRow — сводка по автору коммитов; StudentID "" — непривязанные.
type ContributionRow struct {
	TeamID       string
	StudentID    string
	Commits      int
	Additions    int
	Deletions    int
	LastCommitAt time.Time
}

// TeamRepoByName находит команду по имени репозитория (для webhook).
func (s *Store) TeamRepoByName(ctx context.Context, repoName string) (TeamRepo, error) {
	var r TeamRepo
	err := s.pool.QueryRow(ctx,
		`select team_id::text, repo_name from team_repos where lower(repo_name) = lower($1)`, repoName).
		Scan(&r.TeamID, &r.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return TeamRepo{}, ErrNotFound
	}
	return r, err
}

// AddCommit сохраняет коммит; уже известный (repo_name, sha) пропускается.
func (s *Store) AddCommit(ctx context.Context, c Commit) error {
	files, err := json.Marshal(nonNilFiles(c.Files))
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		insert into team_commits
		  (team_id, repo_name, sha, message, author_github_login, author_name, author_email,
		   branch, additions, deletions, files_changed, details_loaded, html_url, committed_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		on conflict (repo_name, sha) do nothing`,
		c.TeamID, c.RepoName, c.SHA, c.Message, c.AuthorLogin, c.AuthorName, c.AuthorEmail,
		c.Branch, c.Additions, c.Deletions, files, c.DetailsLoaded, c.URL, c.CommittedAt)
	return err
}

func nonNilFiles(f []CommitFile) []CommitFile {
	if f == nil {
		return []CommitFile{}
	}
	return f
}

// SetCommitDetails записывает статистику и список файлов, полученные из GitHub API.
func (s *Store) SetCommitDetails(ctx context.Context, repoName, sha string, additions, deletions int, files []CommitFile) error {
	raw, err := json.Marshal(nonNilFiles(files))
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		update team_commits
		set additions = $3, deletions = $4, files_changed = $5, details_loaded = true
		where repo_name = $1 and sha = $2`, repoName, sha, additions, deletions, raw)
	return err
}

// CommitsWithoutDetails возвращает SHA коммитов команды, для которых ещё нет статистики.
func (s *Store) CommitsWithoutDetails(ctx context.Context, teamID string, limit int) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		select sha from team_commits
		where team_id::text = $1 and not details_loaded
		order by committed_at desc limit $2`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var shas []string
	for rows.Next() {
		var sha string
		if err := rows.Scan(&sha); err != nil {
			return nil, err
		}
		shas = append(shas, sha)
	}
	return shas, rows.Err()
}

// RematchTeamCommits сопоставляет коммиты команды с её участниками: по привязанному
// GitHub-логину, а если логина нет — по email из коммита. Вызывается после загрузки
// коммитов и после привязки GitHub студентом, поэтому старые коммиты «догоняют» автора.
func (s *Store) RematchTeamCommits(ctx context.Context, teamID string) error {
	_, err := s.pool.Exec(ctx, `
		update team_commits c set student_id = (
		  select tm.user_id
		  from student_team_members tm
		  join users u on u.id = tm.user_id
		  left join github_accounts ga on ga.user_id = u.id
		  where tm.team_id = c.team_id and (
		    (c.author_github_login <> '' and lower(ga.login) = lower(c.author_github_login))
		    or (c.author_email <> '' and lower(u.email) = lower(c.author_email)))
		  order by coalesce(lower(ga.login) = lower(c.author_github_login), false) desc
		  limit 1)
		where c.team_id::text = $1`, teamID)
	return err
}

// Contributions возвращает сводку вклада по всем командам: по строке на (команда, автор).
func (s *Store) Contributions(ctx context.Context) ([]ContributionRow, error) {
	rows, err := s.pool.Query(ctx, `
		select team_id::text, coalesce(student_id::text, ''), count(*),
		       coalesce(sum(additions), 0), coalesce(sum(deletions), 0), max(committed_at)
		from team_commits
		group by team_id, student_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContributionRow
	for rows.Next() {
		var r ContributionRow
		if err := rows.Scan(&r.TeamID, &r.StudentID, &r.Commits, &r.Additions, &r.Deletions, &r.LastCommitAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CommitFilterUnlinked — значение фильтра для коммитов без сопоставленного студента.
const CommitFilterUnlinked = "unlinked"

// TeamCommits возвращает коммиты команды, новые первыми. filter: "" — все,
// CommitFilterUnlinked — непривязанные, иначе id студента. Второе значение — общее
// число подходящих коммитов (для пагинации).
func (s *Store) TeamCommits(ctx context.Context, teamID, filter string, limit, offset int) ([]Commit, int, error) {
	const where = `team_id::text = $1 and (
		$2 = '' or ($2 = 'unlinked' and student_id is null) or student_id::text = $2)`
	var total int
	if err := s.pool.QueryRow(ctx, `select count(*) from team_commits where `+where, teamID, filter).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `
		select team_id::text, repo_name, sha, message, author_github_login, author_name, author_email,
		       coalesce(student_id::text, ''), branch, additions, deletions, files_changed,
		       details_loaded, html_url, committed_at
		from team_commits where `+where+`
		order by committed_at desc, id desc limit $3 offset $4`, teamID, filter, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	commits := []Commit{}
	for rows.Next() {
		var c Commit
		var files []byte
		if err := rows.Scan(&c.TeamID, &c.RepoName, &c.SHA, &c.Message, &c.AuthorLogin, &c.AuthorName,
			&c.AuthorEmail, &c.StudentID, &c.Branch, &c.Additions, &c.Deletions, &files,
			&c.DetailsLoaded, &c.URL, &c.CommittedAt); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(files, &c.Files); err != nil {
			return nil, 0, err
		}
		commits = append(commits, c)
	}
	return commits, total, rows.Err()
}
