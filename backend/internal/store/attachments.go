package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Attachment struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	URL        string `json:"url"`
	StoredName string `json:"-"` // имя файла на диске, клиенту не отдаётся
	External   string `json:"-"` // embed-адрес видео-ссылки; клиенту уходит через URL
}

func (s *Store) attachmentsFor(ctx context.Context, moduleID string) ([]Attachment, error) {
	rows, err := s.pool.Query(ctx,
		`select id, kind, title, original_name, stored_name, external_url, size
		 from module_attachments where module_id = $1 order by position, created_at, id`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Attachment{}
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.Kind, &a.Title, &a.Name, &a.StoredName, &a.External, &a.Size); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *Store) NewAttachmentID(ctx context.Context) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `select gen_random_uuid()::text`).Scan(&id)
	return id, err
}

func (s *Store) AddAttachment(ctx context.Context, moduleID string, a Attachment) error {
	tag, err := s.pool.Exec(ctx,
		`insert into module_attachments (id, module_id, kind, title, original_name, stored_name, external_url, size, position)
		 select $1::uuid, m.id, $3, $4, $5, $6, $7, $8,
		        (select coalesce(max(position), 0) + 1 from module_attachments where module_id = m.id)
		 from lecture_modules m where m.id::text = $2`,
		a.ID, moduleID, a.Kind, a.Title, a.Name, a.StoredName, a.External, a.Size)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// DeleteAttachment возвращает имя файла на диске (пустое для ссылок).
func (s *Store) DeleteAttachment(ctx context.Context, moduleID, id string) (string, error) {
	var stored string
	err := s.pool.QueryRow(ctx,
		`delete from module_attachments where id::text = $1 and module_id::text = $2 returning stored_name`,
		id, moduleID).Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return stored, err
}

func (s *Store) AttachmentByID(ctx context.Context, id string) (Attachment, error) {
	var a Attachment
	err := s.pool.QueryRow(ctx,
		`select id, kind, title, original_name, stored_name, external_url, size
		 from module_attachments where id::text = $1 and stored_name <> ''`, id).
		Scan(&a.ID, &a.Kind, &a.Title, &a.Name, &a.StoredName, &a.External, &a.Size)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attachment{}, ErrNotFound
	}
	return a, err
}
