package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const (
	MinScore = 0
	MaxScore = 100
)

// JournalColumn — колонка журнала (работа, занятие, контрольная и т.п.).
type JournalColumn struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Position int    `json:"position"`
}

// JournalGrade — оценка студента в колонке.
type JournalGrade struct {
	ColumnID  string `json:"columnId"`
	StudentID string `json:"studentId"`
	Score     int    `json:"score"`
}

// MyGrade — строка личного журнала студента; Score == nil, если оценки ещё нет.
type MyGrade struct {
	ColumnID string `json:"columnId"`
	Title    string `json:"title"`
	Score    *int   `json:"score"`
}

func (s *Store) JournalColumns(ctx context.Context) ([]JournalColumn, error) {
	rows, err := s.pool.Query(ctx, `
		select id::text, title, position
		from journal_columns
		order by position, created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []JournalColumn{}
	for rows.Next() {
		var c JournalColumn
		if err := rows.Scan(&c.ID, &c.Title, &c.Position); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) JournalGrades(ctx context.Context) ([]JournalGrade, error) {
	rows, err := s.pool.Query(ctx, `select column_id::text, student_id::text, score from journal_grades`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []JournalGrade{}
	for rows.Next() {
		var g JournalGrade
		if err := rows.Scan(&g.ColumnID, &g.StudentID, &g.Score); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

func (s *Store) CreateJournalColumn(ctx context.Context, title, userID string) (JournalColumn, error) {
	c := JournalColumn{Title: title}
	err := s.pool.QueryRow(ctx, `
		insert into journal_columns (title, created_by, position)
		values ($1, $2, (select coalesce(max(position), 0) + 1 from journal_columns))
		returning id::text, position`, title, userID).Scan(&c.ID, &c.Position)
	return c, err
}

func (s *Store) RenameJournalColumn(ctx context.Context, id, title string) (JournalColumn, error) {
	var c JournalColumn
	err := s.pool.QueryRow(ctx, `
		update journal_columns set title = $2 where id::text = $1
		returning id::text, title, position`, id, title).Scan(&c.ID, &c.Title, &c.Position)
	if errors.Is(err, pgx.ErrNoRows) {
		return JournalColumn{}, ErrNotFound
	}
	return c, err
}

func (s *Store) DeleteJournalColumn(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `delete from journal_columns where id::text = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetGrade выставляет оценку; score == nil снимает её. Оценить можно только студента
// в существующей колонке, иначе ErrNotFound.
func (s *Store) SetGrade(ctx context.Context, columnID, studentID string, score *int) error {
	if score == nil {
		_, err := s.pool.Exec(ctx,
			`delete from journal_grades where column_id::text = $1 and student_id::text = $2`,
			columnID, studentID)
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		insert into journal_grades (column_id, student_id, score)
		select c.id, u.id, $3
		from journal_columns c, users u
		where c.id::text = $1 and u.id::text = $2 and u.role = 'student'
		on conflict (column_id, student_id)
		do update set score = excluded.score, updated_at = now()`,
		columnID, studentID, *score)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// MyGrades — журнал одного студента: все колонки и его оценки (если есть).
func (s *Store) MyGrades(ctx context.Context, studentID string) ([]MyGrade, error) {
	rows, err := s.pool.Query(ctx, `
		select c.id::text, c.title, g.score
		from journal_columns c
		left join journal_grades g on g.column_id = c.id and g.student_id::text = $1
		order by c.position, c.created_at, c.id`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []MyGrade{}
	for rows.Next() {
		var g MyGrade
		if err := rows.Scan(&g.ColumnID, &g.Title, &g.Score); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}
