package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// SemesterWeeks — число учебных недель; каникулы и сессия не считаются.
	SemesterWeeks = 15

	semesterStartKey = "semester_start"
	DateLayout       = "2006-01-02"
)

// SemesterStart возвращает дату начала семестра; ok=false, если она не задана.
func (s *Store) SemesterStart(ctx context.Context) (start time.Time, ok bool, err error) {
	var raw string
	err = s.pool.QueryRow(ctx, `select value from app_settings where key = $1`, semesterStartKey).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	start, err = time.ParseInLocation(DateLayout, raw, time.Local)
	if err != nil {
		return time.Time{}, false, err
	}
	return start, true, nil
}

// SetSemesterStart сохраняет дату начала семестра (нулевая дата — сбросить).
func (s *Store) SetSemesterStart(ctx context.Context, start time.Time) error {
	if start.IsZero() {
		_, err := s.pool.Exec(ctx, `delete from app_settings where key = $1`, semesterStartKey)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		insert into app_settings (key, value) values ($1, $2)
		on conflict (key) do update set value = excluded.value`,
		semesterStartKey, start.Format(DateLayout))
	return err
}
