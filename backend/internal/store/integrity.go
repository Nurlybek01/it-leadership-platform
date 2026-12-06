package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ensureSingleMembership гарантирует, что студент состоит не более чем в одной
// группе таблицы table, и создаёт уникальный индекс <table>_user_unique_idx.
// Если в данных уже есть нарушения, старт прерывается со списком конфликтов.
// table подставляется только из констант этого пакета.
func ensureSingleMembership(ctx context.Context, pool *pgxpool.Pool, table, what string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `lock table `+table+` in share row exclusive mode`); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
		select user_id::text, string_agg(group_id::text, ', ' order by group_id)
		from `+table+`
		group by user_id
		having count(*) > 1
		order by user_id`)
	if err != nil {
		return err
	}
	conflicts := []string{}
	for rows.Next() {
		var userID, groupIDs string
		if err := rows.Scan(&userID, &groupIDs); err != nil {
			rows.Close()
			return err
		}
		conflicts = append(conflicts, fmt.Sprintf("user %s: groups %s", userID, groupIDs))
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return fmt.Errorf(
			"students already belong to %s; resolve these memberships before startup: %s",
			what, strings.Join(conflicts, "; "),
		)
	}
	if _, err := tx.Exec(ctx, `
		create unique index if not exists `+table+`_user_unique_idx
		on `+table+` (user_id)`); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
