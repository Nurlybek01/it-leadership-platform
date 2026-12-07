package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	collectionAchievementThreshold = 10
	masterAchievementXPThreshold   = 1600
	collectorAchievementDownloads  = 5
)

var achievementXP = map[string]int{
	"first-sprint":       100,
	"all-hands":          150,
	"gatekeeper":         150,
	"knowledge-keeper":   120,
	"lifeline":           150,
	"role-master":        250,
	"zero-warnings":      120,
	"atomic":             100,
	"review-master":      120,
	"green-build":        120,
	"no-leaks":           300,
	"no-panic":           100,
	"in-flow":            200,
	"theory-practice":    100,
	"high-bar":           200,
	"numero-uno":         300,
	"intro":              50,
	"first-lecture":      50,
	"cinema":             75,
	"all-lectures":       200,
	"collector":          75,
	"team-builder":       100,
	"collection":         250,
	"master":             500,
	"contributor-bronze": 50,
	"contributor-silver": 150,
	"contributor-gold":   400,
	"reviewer-bronze":    50,
	"reviewer-silver":    150,
	"reviewer-gold":      400,
	"sprinter-bronze":    100,
	"sprinter-silver":    250,
	"sprinter-gold":      500,
	"night-owl":          25,
	"necromancer":        200,
	"refactor":           150,
	"friday-evening":     25,
	"dark-horse":         200,
}

var achievementBonusPoints = map[string]int{
	"all-lectures":    200,
	"cinema":          75,
	"collector":       75,
	"collection":      250,
	"master":          500,
	"theory-practice": 100,
}

func metaAchievements(earnedIDs []string) []string {
	earned := make(map[string]struct{}, len(earnedIDs))
	totalXP := 0
	for _, id := range earnedIDs {
		earned[id] = struct{}{}
		totalXP += achievementXP[id]
	}

	var awards []string
	if _, ok := earned["collection"]; !ok && len(earned) >= collectionAchievementThreshold {
		awards = append(awards, "collection")
		earned["collection"] = struct{}{}
		totalXP += achievementXP["collection"]
	}
	if _, ok := earned["master"]; !ok && totalXP >= masterAchievementXPThreshold {
		awards = append(awards, "master")
	}
	return awards
}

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
	if err != nil {
		return err
	}
	return syncMetaAchievements(ctx, tx, userID)
}

func syncMetaAchievements(ctx context.Context, tx pgx.Tx, userID string) error {
	rows, err := tx.Query(ctx,
		`select badge_id from student_achievements where user_id = $1`,
		userID)
	if err != nil {
		return err
	}
	var earnedIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		earnedIDs = append(earnedIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, badgeID := range metaAchievements(earnedIDs) {
		if _, err := tx.Exec(ctx,
			`insert into student_achievements (user_id, badge_id, points)
			 values ($1, $2, $3) on conflict (user_id, badge_id) do nothing`,
			userID, badgeID, achievementBonusPoints[badgeID]); err != nil {
			return err
		}
	}
	return nil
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
	if err := syncMetaAchievements(ctx, tx, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) RecordMaterialDownload(ctx context.Context, userID, attachmentID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 and role = 'student' for update`,
		userID,
	).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	var storedID string
	if err := tx.QueryRow(ctx,
		`select id::text from module_attachments
		 where id::text = $1 and kind = 'file' and stored_name <> ''`,
		attachmentID,
	).Scan(&storedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		insert into student_downloaded_attachments (user_id, attachment_id)
		values ($1, $2)
		on conflict (user_id, attachment_id) do nothing`,
		userID, storedID,
	); err != nil {
		return err
	}

	var downloadCount int
	if err := tx.QueryRow(ctx,
		`select count(*)::int from student_downloaded_attachments where user_id = $1`,
		userID,
	).Scan(&downloadCount); err != nil {
		return err
	}
	if downloadCount >= collectorAchievementDownloads {
		if err := awardAchievement(ctx, tx, userID, "collector", achievementBonusPoints["collector"]); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) RecordModuleView(ctx context.Context, userID, moduleID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 and role = 'student' for update`,
		userID,
	).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	var published, firstPublished bool
	if err := tx.QueryRow(ctx, `
		select exists (
		         select 1 from lecture_modules
		         where id::text = $1 and published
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
	).Scan(&published, &firstPublished); err != nil {
		return err
	}
	if !published {
		return ErrNotFound
	}

	if _, err := tx.Exec(ctx, `
		insert into student_module_views (user_id, module_id)
		values ($1, $2)
		on conflict (user_id, module_id) do nothing`,
		userID, moduleID,
	); err != nil {
		return err
	}
	if firstPublished {
		if err := awardAchievement(ctx, tx, userID, "first-lecture", 50); err != nil {
			return err
		}
	}

	var publishedCount, viewedCount int
	if err := tx.QueryRow(ctx, `
		select count(*)::int, count(v.module_id)::int
		from lecture_modules m
		left join student_module_views v
		  on v.module_id = m.id and v.user_id = $1
		where m.published`,
		userID,
	).Scan(&publishedCount, &viewedCount); err != nil {
		return err
	}
	if publishedCount > 0 && viewedCount == publishedCount {
		if err := awardAchievement(ctx, tx, userID, "all-lectures", 200); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) RecordVideoCompletion(
	ctx context.Context,
	userID, moduleID, attachmentID string,
) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 and role = 'student' for update`,
		userID,
	).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	var validVideo bool
	if err := tx.QueryRow(ctx, `
		select exists (
		  select 1
		  from module_attachments a
		  join lecture_modules m on m.id = a.module_id
		  where a.id::text = $1 and a.module_id::text = $2
		    and a.kind = 'video_file' and m.published
		)`,
		attachmentID, moduleID,
	).Scan(&validVideo); err != nil {
		return err
	}
	if !validVideo {
		return ErrNotFound
	}
	if err := awardAchievement(ctx, tx, userID, "cinema", 75); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) RecordTaskStart(ctx context.Context, userID, taskID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 and role = 'student' for update`,
		userID,
	).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	var moduleID string
	if err := tx.QueryRow(ctx, `
		select t.module_id::text
		from module_tasks t
		join lecture_modules m on m.id = t.module_id
		where t.id::text = $1 and t.published and m.published`,
		taskID,
	).Scan(&moduleID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	var startedAt time.Time
	err = tx.QueryRow(ctx, `
		select started_at from student_task_starts
		where user_id = $1 and task_id::text = $2`,
		userID, taskID,
	).Scan(&startedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			insert into student_task_starts (user_id, task_id)
			values ($1, $2)
			returning started_at`,
			userID, taskID,
		).Scan(&startedAt)
	}
	if err != nil {
		return err
	}

	var studiedBeforeStart bool
	if err := tx.QueryRow(ctx, `
		select exists (
		  select 1 from student_module_views
		  where user_id = $1 and module_id::text = $2 and viewed_at <= $3
		)`,
		userID, moduleID, startedAt,
	).Scan(&studiedBeforeStart); err != nil {
		return err
	}
	if studiedBeforeStart {
		if err := awardAchievement(ctx, tx, userID, "theory-practice", 100); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
