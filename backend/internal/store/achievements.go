package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func awardProfileAchievement(ctx context.Context, tx pgx.Tx, userID string) error {
	var complete bool
	err := tx.QueryRow(ctx, `
		select btrim(u.name) <> ''
		   and btrim(u.nickname) <> ''
		   and btrim(u.bio) <> ''
		   and btrim(u.direction) <> ''
		   and exists (
		     select 1
		     from study_group_members m
		     join study_groups g on g.id = m.group_id
		     where m.user_id = u.id
		   )
		from users u
		where u.id::text = $1`,
		userID,
	).Scan(&complete)
	if err != nil || !complete {
		return err
	}
	return awardAchievement(ctx, tx, userID, "intro", 50)
}

func awardAchievement(ctx context.Context, tx pgx.Tx, userID, badgeID string, points int) error {
	_, err := tx.Exec(ctx,
		`insert into student_achievements (user_id, badge_id, points)
		 values ($1, $2, $3) on conflict (user_id, badge_id) do nothing`,
		userID, badgeID, points)
	return err
}

func (s *Store) AchievementsForUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`select badge_id from student_achievements where user_id = $1 order by earned_at, badge_id`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) SyncProfileAchievement(ctx context.Context, userID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := awardProfileAchievement(ctx, tx, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) RecordFirstLectureView(ctx context.Context, userID, moduleID string) error {
	var published, firstPublished bool
	err := s.pool.QueryRow(ctx, `
		select exists (
		         select 1 from lecture_modules where id::text = $1 and published
		       ),
		       exists (
		         select 1 from lecture_modules viewed
		         where viewed.id::text = $1
		           and viewed.published
		           and viewed.id = (
		             select id from lecture_modules
		             where published
		             order by position, created_at, id
		             limit 1
		           )
		       )`,
		moduleID,
	).Scan(&published, &firstPublished)
	if err != nil {
		return err
	}
	if !published {
		return ErrNotFound
	}
	if !firstPublished {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := awardAchievement(ctx, tx, userID, "first-lecture", 50); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
