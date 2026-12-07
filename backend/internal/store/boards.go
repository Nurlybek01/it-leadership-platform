package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrBoardConflict = errors.New("доска уже изменена другим участником")

// Board — Kanban-доска команды. Version 0 — доска ещё ни разу не сохранялась.
type Board struct {
	Columns   json.RawMessage
	Version   int
	UpdatedAt time.Time
}

func (s *Store) BoardByTeam(ctx context.Context, teamID string) (Board, error) {
	var b Board
	err := s.pool.QueryRow(ctx,
		`select columns, version, updated_at from team_boards where team_id::text = $1`, teamID).
		Scan(&b.Columns, &b.Version, &b.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Board{Columns: json.RawMessage("[]")}, nil
	}
	return b, err
}

// SaveBoard записывает доску, только если у клиента актуальная версия (иначе
// ErrBoardConflict). Возвращает новую версию.
func (s *Store) SaveBoard(ctx context.Context, teamID, userID string, columns json.RawMessage, version int) (int, error) {
	var tag int64
	if version == 0 {
		t, err := s.pool.Exec(ctx, `
			insert into team_boards (team_id, columns, updated_by) values ($1, $2, $3)
			on conflict (team_id) do nothing`, teamID, columns, userID)
		if err != nil {
			return 0, err
		}
		tag = t.RowsAffected()
	} else {
		t, err := s.pool.Exec(ctx, `
			update team_boards
			set columns = $3, version = version + 1, updated_at = now(), updated_by = $4
			where team_id::text = $1 and version = $2`, teamID, version, columns, userID)
		if err != nil {
			return 0, err
		}
		tag = t.RowsAffected()
	}
	if tag == 0 {
		return 0, ErrBoardConflict
	}
	return version + 1, nil
}
