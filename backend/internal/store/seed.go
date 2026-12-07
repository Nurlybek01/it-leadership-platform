package store

import (
	"context"
	_ "embed"
	"encoding/json"
)

//go:embed seed/modules.json
var seedModulesJSON []byte

//go:embed seed/tasks.json
var seedTasksJSON []byte

// seed заполняет пустую БД стартовыми данными. Задания ссылаются на модули,
// поэтому сначала сидируются лекции. Каждый набор вставляется один раз
// (маркер в app_meta), так что удалённый преподавателем контент не воскресает.
func (s *Store) seed(ctx context.Context) error {
	if err := s.seedModules(ctx); err != nil {
		return err
	}
	return s.seedTasks(ctx)
}

// seedModules один раз переносит стартовые лекции в БД (пустой каталог не пересоздаётся).
func (s *Store) seedModules(ctx context.Context) error {
	tag, err := s.pool.Exec(ctx, `insert into app_meta (key) values ('modules_seeded') on conflict do nothing`)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	var items []struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Content     string `json:"content"`
	}
	if err := json.Unmarshal(seedModulesJSON, &items); err != nil {
		return err
	}
	for i, it := range items {
		if _, err := s.pool.Exec(ctx,
			`insert into lecture_modules (title, description, content, position, published) values ($1, $2, $3, $4, true)`,
			it.Title, it.Description, it.Content, i+1); err != nil {
			return err
		}
	}
	return nil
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
