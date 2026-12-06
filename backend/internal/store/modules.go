package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Виды вложений модуля.
const (
	KindVideoFile = "video_file"
	KindVideoLink = "video_link"
	KindFile      = "file"
)

type Module struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Content     string       `json:"content"`
	Position    int          `json:"position"`
	Published   bool         `json:"published"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Attachments []Attachment `json:"attachments"`
}

type ModuleSummary struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	Published   bool      `json:"published"`
	VideoCount  int       `json:"videoCount"`
	FileCount   int       `json:"fileCount"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ModuleInput struct {
	Title       string
	Description string
	Content     string
	Published   bool
}

func (s *Store) ListModules(ctx context.Context, onlyPublished bool) ([]ModuleSummary, error) {
	rows, err := s.pool.Query(ctx, `
		select m.id, m.title, m.description, m.position, m.published, m.updated_at,
		  count(a.id) filter (where a.kind in ('video_file', 'video_link')),
		  count(a.id) filter (where a.kind = 'file')
		from lecture_modules m
		left join module_attachments a on a.module_id = m.id
		where (not $1 or m.published)
		group by m.id
		order by m.position, m.created_at, m.id`, onlyPublished)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ModuleSummary{}
	for rows.Next() {
		var m ModuleSummary
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.Position, &m.Published, &m.UpdatedAt, &m.VideoCount, &m.FileCount); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) ModuleByID(ctx context.Context, id string, onlyPublished bool) (Module, error) {
	var m Module
	err := s.pool.QueryRow(ctx,
		`select id, title, description, content, position, published, updated_at
		 from lecture_modules where id::text = $1 and (not $2 or published)`, id, onlyPublished).
		Scan(&m.ID, &m.Title, &m.Description, &m.Content, &m.Position, &m.Published, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Module{}, ErrNotFound
	} else if err != nil {
		return Module{}, err
	}
	m.Attachments, err = s.attachmentsFor(ctx, m.ID)
	return m, err
}

func (s *Store) CreateModule(ctx context.Context, in ModuleInput, userID string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx,
		`insert into lecture_modules (title, description, content, published, created_by, position)
		 values ($1, $2, $3, $4, $5, (select coalesce(max(position), 0) + 1 from lecture_modules))
		 returning id`,
		in.Title, in.Description, in.Content, in.Published, userID).Scan(&id)
	return id, err
}

func (s *Store) UpdateModule(ctx context.Context, id string, in ModuleInput) error {
	tag, err := s.pool.Exec(ctx,
		`update lecture_modules set title = $2, description = $3, content = $4, published = $5, updated_at = now()
		 where id::text = $1`, id, in.Title, in.Description, in.Content, in.Published)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// DeleteModule удаляет модуль и возвращает имена файлов, которые нужно убрать с диска.
func (s *Store) DeleteModule(ctx context.Context, id string) ([]string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	rows, err := tx.Query(ctx,
		`select stored_name from module_attachments where module_id::text = $1 and stored_name <> ''`, id)
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, err
		}
		names = append(names, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tag, err := tx.Exec(ctx, `delete from lecture_modules where id::text = $1`, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return names, tx.Commit(ctx)
}

func (s *Store) MoveModule(ctx context.Context, id string, dir int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	rows, err := tx.Query(ctx, `select id::text from lecture_modules order by position, created_at, id for update`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	idx := -1
	for i, v := range ids {
		if v == id {
			idx = i
		}
	}
	if idx < 0 {
		return ErrNotFound
	}
	if t := idx + dir; t >= 0 && t < len(ids) {
		ids[idx], ids[t] = ids[t], ids[idx]
	}
	for i, v := range ids {
		if _, err := tx.Exec(ctx, `update lecture_modules set position = $2 where id::text = $1`, v, i+1); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
