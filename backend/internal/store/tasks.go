package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Task — недельное задание для команды в рамках модуля.
type Task struct {
	ID          string    `json:"id"`
	ModuleID    string    `json:"moduleId"`
	ModuleTitle string    `json:"moduleTitle"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Week        int       `json:"week"`
	DueDate     string    `json:"dueDate"` // YYYY-MM-DD или пусто
	Published   bool      `json:"published"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type TaskInput struct {
	ModuleID    string
	Title       string
	Description string
	Week        int
	DueDate     string
	Published   bool
}

// ErrBadModule — задание ссылается на несуществующий модуль.
var ErrBadModule = errors.New("модуль не найден")

const taskCols = `t.id::text, t.module_id::text, m.title, t.title, t.description, t.week,
	coalesce(to_char(t.due_date, 'YYYY-MM-DD'), ''), t.published, t.updated_at`

func scanTask(row pgx.Row) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.ModuleID, &t.ModuleTitle, &t.Title, &t.Description,
		&t.Week, &t.DueDate, &t.Published, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (s *Store) ListTasks(ctx context.Context, onlyPublished bool) ([]Task, error) {
	rows, err := s.pool.Query(ctx, `
		select `+taskCols+`
		from module_tasks t
		join lecture_modules m on m.id = t.module_id
		where (not $1 or (t.published and m.published))
		order by m.position, t.week, t.created_at, t.id`, onlyPublished)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// TaskByID возвращает задание или ErrNotFound.
func (s *Store) TaskByID(ctx context.Context, id string) (Task, error) { return s.taskByID(ctx, id) }

func (s *Store) taskByID(ctx context.Context, id string) (Task, error) {
	return scanTask(s.pool.QueryRow(ctx, `
		select `+taskCols+`
		from module_tasks t join lecture_modules m on m.id = t.module_id
		where t.id::text = $1`, id))
}

func (s *Store) CreateTask(ctx context.Context, in TaskInput, userID string) (Task, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		insert into module_tasks (module_id, title, description, week, due_date, published, created_by)
		select m.id, $2, $3, $4, nullif($5, '')::date, $6, $7
		from lecture_modules m where m.id::text = $1
		returning id::text`,
		in.ModuleID, in.Title, in.Description, in.Week, in.DueDate, in.Published, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrBadModule
	} else if err != nil {
		return Task{}, err
	}
	return s.taskByID(ctx, id)
}

func (s *Store) UpdateTask(ctx context.Context, id string, in TaskInput) (Task, error) {
	tag, err := s.pool.Exec(ctx, `
		update module_tasks t set module_id = m.id, title = $3, description = $4, week = $5,
		       due_date = nullif($6, '')::date, published = $7, updated_at = now()
		from lecture_modules m
		where t.id::text = $1 and m.id::text = $2`,
		id, in.ModuleID, in.Title, in.Description, in.Week, in.DueDate, in.Published)
	if err != nil {
		return Task{}, err
	}
	if tag.RowsAffected() == 0 {
		// различаем «нет задания» и «нет модуля»
		if _, err := s.taskByID(ctx, id); errors.Is(err, ErrNotFound) {
			return Task{}, ErrNotFound
		}
		return Task{}, ErrBadModule
	}
	return s.taskByID(ctx, id)
}

func (s *Store) DeleteTask(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `delete from module_tasks where id::text = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
