package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

//go:embed seed_tasks.json
var seedTasksJSON []byte

const (
	maxTaskDescriptionLen = 20_000
	maxWeek               = 52
)

const tasksSchema = `
create table if not exists module_tasks (
  id          uuid primary key default gen_random_uuid(),
  module_id   uuid not null references lecture_modules(id) on delete cascade,
  title       text not null check (char_length(btrim(title)) between 1 and 150),
  description text not null default '',
  week        int  not null default 1 check (week between 1 and 52),
  due_date    date,
  published   boolean not null default false,
  created_by  uuid references users(id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create index if not exists module_tasks_module_idx on module_tasks (module_id);
`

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

var errBadModule = errors.New("модуль не найден")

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

// seedTasksAfterModules: задания ссылаются на модули, поэтому сначала сидируются лекции.
func (s *Store) seedTasksAfterModules(ctx context.Context) error {
	if err := s.seedModules(ctx); err != nil {
		return err
	}
	return s.seedTasks(ctx)
}

// seedTasks один раз переносит стартовые командные задания в БД.
func (s *Store) seedTasks(ctx context.Context) error {
	tag, err := s.pool.Exec(ctx, `insert into app_meta (key) values ('tasks_seeded') on conflict do nothing`)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	var items []struct {
		ModuleTitle string `json:"moduleTitle"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Week        int    `json:"week"`
	}
	if err := json.Unmarshal(seedTasksJSON, &items); err != nil {
		return err
	}
	for _, it := range items {
		// модуль мог быть переименован или удалён — тогда задание просто пропускаем
		if _, err := s.pool.Exec(ctx, `
			insert into module_tasks (module_id, title, description, week, published)
			select id, $2, $3, $4, true from lecture_modules where title = $1 order by position limit 1`,
			it.ModuleTitle, it.Title, it.Description, it.Week); err != nil {
			return err
		}
	}
	return nil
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
		return Task{}, errBadModule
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
		return Task{}, errBadModule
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

// ---------- HTTP ----------

func (a *API) registerTaskRoutes(mux *http.ServeMux) {
	teacher := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(RoleTeacher, h)) }
	mux.Handle("GET /api/tasks", a.requireAuth(http.HandlerFunc(a.listTasks)))
	mux.Handle("POST /api/tasks", teacher(a.createTask))
	mux.Handle("PUT /api/tasks/{id}", teacher(a.updateTask))
	mux.Handle("DELETE /api/tasks/{id}", teacher(a.deleteTask))
}

func (a *API) listTasks(w http.ResponseWriter, r *http.Request) {
	onlyPublished := userFromContext(r.Context()).Role != RoleTeacher
	list, err := a.store.ListTasks(r.Context(), onlyPublished)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type taskRequest struct {
	ModuleID    string `json:"moduleId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Week        int    `json:"week"`
	DueDate     string `json:"dueDate"`
	Published   bool   `json:"published"`
}

func parseTaskRequest(w http.ResponseWriter, r *http.Request) (TaskInput, bool) {
	var req taskRequest
	if !decode(w, r, &req) {
		return TaskInput{}, false
	}
	in := TaskInput{
		ModuleID:    strings.TrimSpace(req.ModuleID),
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Week:        req.Week,
		DueDate:     strings.TrimSpace(req.DueDate),
		Published:   req.Published,
	}
	switch {
	case in.ModuleID == "":
		writeError(w, http.StatusBadRequest, "выберите модуль")
	case in.Title == "" || utf8.RuneCountInString(in.Title) > maxTitleLen:
		writeError(w, http.StatusBadRequest, "название должно содержать от 1 до 150 символов")
	case utf8.RuneCountInString(in.Description) > maxTaskDescriptionLen:
		writeError(w, http.StatusBadRequest, "описание задания слишком длинное")
	case in.Week < 1 || in.Week > maxWeek:
		writeError(w, http.StatusBadRequest, "неделя должна быть от 1 до 52")
	case in.DueDate != "" && !validDate(in.DueDate):
		writeError(w, http.StatusBadRequest, "срок сдачи должен быть датой в формате ГГГГ-ММ-ДД")
	default:
		return in, true
	}
	return TaskInput{}, false
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func (a *API) createTask(w http.ResponseWriter, r *http.Request) {
	in, ok := parseTaskRequest(w, r)
	if !ok {
		return
	}
	t, err := a.store.CreateTask(r.Context(), in, userFromContext(r.Context()).ID)
	if errors.Is(err, errBadModule) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) updateTask(w http.ResponseWriter, r *http.Request) {
	in, ok := parseTaskRequest(w, r)
	if !ok {
		return
	}
	t, err := a.store.UpdateTask(r.Context(), r.PathValue("id"), in)
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "задание не найдено")
	case errors.Is(err, errBadModule):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, t)
	}
}

func (a *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteTask(r.Context(), r.PathValue("id")); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "задание не найдено")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
