package store

import (
	"context"
	"errors"
)

// ErrLeaderNotMember — лидером команды может быть только её участник.
var ErrLeaderNotMember = errors.New("лидером может быть только участник команды")

func (s *Store) CreateTeam(ctx context.Context, name, ownerID string, memberIDs []string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into student_teams (name, created_by) values ($1, $2) returning id`,
		name, ownerID).Scan(&id); err != nil {
		return "", err
	}
	for i, uid := range append([]string{ownerID}, memberIDs...) {
		if _, err := tx.Exec(ctx,
			`insert into student_team_members (team_id, user_id, position) values ($1, $2, $3)`,
			id, uid, i); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

func (s *Store) TeamsForUser(ctx context.Context, userID string) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select t.id::text, t.name, t.created_at, coalesce(t.leader_id::text, ''),
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from student_teams t
		left join student_team_members m on m.team_id = t.id
		left join users u on u.id = m.user_id
		where exists (
		  select 1 from student_team_members mine
		  where mine.team_id = t.id and mine.user_id = $1
		)
		order by t.created_at desc, t.id, m.position`, userID)
}

func (s *Store) TeamsForTeacher(ctx context.Context) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select t.id::text, t.name, t.created_at, coalesce(t.leader_id::text, ''),
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from student_teams t
		left join student_team_members m on m.team_id = t.id
		left join users u on u.id = m.user_id
		order by t.created_at desc, t.id, m.position`)
}

// SetTeamLeader назначает лидера. Менять может любой участник команды; лидером
// становится только участник той же команды. Для чужой команды — ErrNotFound.
func (s *Store) SetTeamLeader(ctx context.Context, teamID, requesterID, leaderID string) error {
	var teamExists, requesterIn, leaderIn bool
	if err := s.pool.QueryRow(ctx, `
		select exists (select 1 from student_teams where id::text = $1),
		       exists (select 1 from student_team_members where team_id::text = $1 and user_id::text = $2),
		       exists (select 1 from student_team_members where team_id::text = $1 and user_id::text = $3)`,
		teamID, requesterID, leaderID,
	).Scan(&teamExists, &requesterIn, &leaderIn); err != nil {
		return err
	}
	if !teamExists || !requesterIn {
		return ErrNotFound
	}
	if !leaderIn {
		return ErrLeaderNotMember
	}
	_, err := s.pool.Exec(ctx,
		`update student_teams set leader_id = $2 where id::text = $1`, teamID, leaderID)
	return err
}
