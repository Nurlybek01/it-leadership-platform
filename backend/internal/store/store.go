// Package store — слой доступа к PostgreSQL: модели, схема и все SQL-запросы.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrEmailTaken            = errors.New("email уже зарегистрирован")
	ErrNotFound              = errors.New("не найдено")
	ErrStudentAlreadyGrouped = errors.New("один или несколько студентов уже состоят в другой группе")
)

type Store struct{ pool *pgxpool.Pool }

// Open подключается к БД, применяет схему и стартовые данные.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	s := &Store{pool: pool}
	if err := s.init(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) init(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, schema); err != nil {
		return err
	}
	if err := ensureSingleMembership(ctx, s.pool, "student_group_members", "multiple groups"); err != nil {
		return err
	}
	if err := ensureSingleMembership(ctx, s.pool, "study_group_members", "multiple study groups"); err != nil {
		return err
	}
	return s.seed(ctx)
}

func (s *Store) Close() { s.pool.Close() }
