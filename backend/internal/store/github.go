package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrGitHubTaken = errors.New("этот GitHub-аккаунт уже привязан к другому студенту")
	ErrRepoExists  = errors.New("репозиторий команды уже создан")
)

// TeamRepo — репозиторий команды в организации GitHub.
type TeamRepo struct {
	TeamID string
	Name   string
}

// LinkGitHub привязывает подтверждённый GitHub-аккаунт к пользователю. Повторная
// привязка заменяет прежнюю. Один аккаунт GitHub — один студент.
func (s *Store) LinkGitHub(ctx context.Context, userID string, githubID int64, login string) error {
	_, err := s.pool.Exec(ctx, `
		insert into github_accounts (user_id, github_id, login) values ($1, $2, $3)
		on conflict (user_id) do update
		set github_id = excluded.github_id, login = excluded.login, linked_at = now()`,
		userID, githubID, login)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "github_accounts_github_id_key" {
		return ErrGitHubTaken
	}
	return err
}

// GitHubLogins возвращает userID → логин GitHub для тех, кто привязал аккаунт.
func (s *Store) GitHubLogins(ctx context.Context, userIDs []string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx,
		`select user_id::text, login from github_accounts where user_id::text = any($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logins := map[string]string{}
	for rows.Next() {
		var id, login string
		if err := rows.Scan(&id, &login); err != nil {
			return nil, err
		}
		logins[id] = login
	}
	return logins, rows.Err()
}

// TeamRepos возвращает репозитории всех команд: teamID → репозиторий.
func (s *Store) TeamRepos(ctx context.Context) (map[string]TeamRepo, error) {
	rows, err := s.pool.Query(ctx, `select team_id::text, repo_name from team_repos`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	repos := map[string]TeamRepo{}
	for rows.Next() {
		var r TeamRepo
		if err := rows.Scan(&r.TeamID, &r.Name); err != nil {
			return nil, err
		}
		repos[r.TeamID] = r
	}
	return repos, rows.Err()
}

func (s *Store) TeamRepoByTeam(ctx context.Context, teamID string) (TeamRepo, error) {
	var r TeamRepo
	err := s.pool.QueryRow(ctx,
		`select team_id::text, repo_name from team_repos where team_id::text = $1`, teamID).
		Scan(&r.TeamID, &r.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return TeamRepo{}, ErrNotFound
	}
	return r, err
}

// ClaimTeamRepo закрепляет имя репозитория за командой ДО обращения к GitHub, чтобы
// два одновременных клика не создали два репозитория. ErrRepoExists — уже создан.
func (s *Store) ClaimTeamRepo(ctx context.Context, teamID, name, userID string) error {
	tag, err := s.pool.Exec(ctx, `
		insert into team_repos (team_id, repo_name, created_by)
		values ($1, $2, $3) on conflict do nothing`, teamID, name, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrRepoExists
	}
	return err
}

// ReleaseTeamRepo снимает закрепление, если создать репозиторий на GitHub не удалось.
func (s *Store) ReleaseTeamRepo(ctx context.Context, teamID string) error {
	_, err := s.pool.Exec(ctx, `delete from team_repos where team_id::text = $1`, teamID)
	return err
}

// TeamByID возвращает команду с участниками; ErrNotFound, если её нет.
func (s *Store) TeamByID(ctx context.Context, teamID string) (Group, error) {
	groups, err := s.groupsWithMembers(ctx, `
		select t.id::text, t.name, t.created_at, coalesce(t.leader_id::text, ''),
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from student_teams t
		left join student_team_members m on m.team_id = t.id
		left join users u on u.id = m.user_id
		where t.id::text = $1
		order by m.position`, teamID)
	if err != nil {
		return Group{}, err
	}
	if len(groups) == 0 {
		return Group{}, ErrNotFound
	}
	return groups[0], nil
}
