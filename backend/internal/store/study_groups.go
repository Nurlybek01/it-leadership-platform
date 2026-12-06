package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) StudyGroupsForTeacher(ctx context.Context, teacherID string) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select g.id::text, g.name, g.created_at, '',
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from study_groups g
		left join study_group_members m on m.group_id = g.id
		left join users u on u.id = m.user_id
		where g.created_by = $1
		order by g.created_at desc, g.id, m.position`, teacherID)
}

func (s *Store) CreateStudyGroup(
	ctx context.Context,
	name, teacherID string,
	studentIDs []string,
) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into study_groups (name, created_by) values ($1, $2) returning id`,
		name, teacherID).Scan(&id); err != nil {
		return "", err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into study_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			id, studentID, i); err != nil {
			return "", studyGroupMembershipError(err)
		}
	}
	return id, tx.Commit(ctx)
}

func (s *Store) UpdateStudyGroup(
	ctx context.Context,
	groupID, teacherID, name string,
	studentIDs []string,
) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`update study_groups set name = $1 where id::text = $2 and created_by::text = $3`,
		name, groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`delete from study_group_members where group_id::text = $1`, groupID); err != nil {
		return err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into study_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			groupID, studentID, i); err != nil {
			return studyGroupMembershipError(err)
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteStudyGroup(ctx context.Context, groupID, teacherID string) error {
	tag, err := s.pool.Exec(ctx,
		`delete from study_groups where id::text = $1 and created_by::text = $2`,
		groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func studyGroupMembershipError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "study_group_members_user_unique_idx" {
		return ErrStudentAlreadyGrouped
	}
	return err
}
