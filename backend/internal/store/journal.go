package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	MinScore = 0
	MaxScore = 100

	// Недели курса: 1–8 входят в первый рейтинг, 9–15 — во второй.
	journalWeeks = 15
)

// ValidJournalSlot сообщает, существует ли такая ячейка журнала:
// w1…w15 (недели), rk1, rk2 (рубежные контроли) или exam (экзамен).
func ValidJournalSlot(slot string) bool {
	switch slot {
	case "rk1", "rk2", "exam":
		return true
	}
	for week := 1; week <= journalWeeks; week++ {
		if slot == fmt.Sprintf("w%d", week) {
			return true
		}
	}
	return false
}

// JournalGroup — учебная группа в списке журнала.
type JournalGroup struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	StudentCount int    `json:"studentCount"`
}

// JournalScore — оценка студента в ячейке журнала.
type JournalScore struct {
	StudentID string `json:"studentId"`
	Slot      string `json:"slot"`
	Score     int    `json:"score"`
}

// MyScore — оценка в личном журнале студента.
type MyScore struct {
	Slot  string `json:"slot"`
	Score int    `json:"score"`
}

// JournalGroups возвращает все сформированные учебные группы.
func (s *Store) JournalGroups(ctx context.Context) ([]JournalGroup, error) {
	rows, err := s.pool.Query(ctx, `
		select g.id::text, g.name, count(m.user_id)::int
		from study_groups g
		left join study_group_members m on m.group_id = g.id
		group by g.id
		order by lower(g.name), g.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []JournalGroup{}
	for rows.Next() {
		var g JournalGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.StudentCount); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

func (s *Store) JournalGroupByID(ctx context.Context, id string) (JournalGroup, error) {
	var g JournalGroup
	err := s.pool.QueryRow(ctx, `
		select g.id::text, g.name, (select count(*)::int from study_group_members m where m.group_id = g.id)
		from study_groups g where g.id::text = $1`, id).Scan(&g.ID, &g.Name, &g.StudentCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return JournalGroup{}, ErrNotFound
	}
	return g, err
}

// JournalGroupStudents возвращает студентов группы по алфавиту.
func (s *Store) JournalGroupStudents(ctx context.Context, groupID string) ([]GroupMember, error) {
	rows, err := s.pool.Query(ctx, `
		select u.id::text, u.name, lower(u.email)
		from study_group_members m
		join users u on u.id = m.user_id
		where m.group_id::text = $1
		order by lower(u.name), u.id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []GroupMember{}
	for rows.Next() {
		var m GroupMember
		if err := rows.Scan(&m.ID, &m.Name, &m.Email); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// JournalScoresForGroup возвращает все оценки студентов группы.
func (s *Store) JournalScoresForGroup(ctx context.Context, groupID string) ([]JournalScore, error) {
	rows, err := s.pool.Query(ctx, `
		select sc.student_id::text, sc.slot, sc.score
		from journal_scores sc
		join study_group_members m on m.user_id = sc.student_id
		where m.group_id::text = $1`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []JournalScore{}
	for rows.Next() {
		var sc JournalScore
		if err := rows.Scan(&sc.StudentID, &sc.Slot, &sc.Score); err != nil {
			return nil, err
		}
		list = append(list, sc)
	}
	return list, rows.Err()
}

// SetScore выставляет оценку; score == nil снимает её. Оценить можно только
// студента (иначе ErrNotFound). Допустимость slot проверяет вызывающий код.
func (s *Store) SetScore(ctx context.Context, studentID, slot string, score *int) error {
	if score == nil {
		_, err := s.pool.Exec(ctx,
			`delete from journal_scores where student_id::text = $1 and slot = $2`, studentID, slot)
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		insert into journal_scores (student_id, slot, score)
		select u.id, $2, $3 from users u where u.id::text = $1 and u.role = 'student'
		on conflict (student_id, slot)
		do update set score = excluded.score, updated_at = now()`,
		studentID, slot, *score)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// MyScores — все оценки одного студента.
func (s *Store) MyScores(ctx context.Context, studentID string) ([]MyScore, error) {
	rows, err := s.pool.Query(ctx,
		`select slot, score from journal_scores where student_id::text = $1`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []MyScore{}
	for rows.Next() {
		var sc MyScore
		if err := rows.Scan(&sc.Slot, &sc.Score); err != nil {
			return nil, err
		}
		list = append(list, sc)
	}
	return list, rows.Err()
}
