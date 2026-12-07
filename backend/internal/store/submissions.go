package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrNotTeamMember — сдавать работу может только участник команды.
	ErrNotTeamMember = errors.New("вы не состоите в этой команде")
	// ErrSubmissionAccepted — принятую работу изменить нельзя.
	ErrSubmissionAccepted = errors.New("работа уже принята преподавателем")
)

const (
	SubmissionSubmitted = "submitted"
	SubmissionAccepted  = "accepted"
	SubmissionReturned  = "returned"
)

// Submission — сдача проекта командой.
type Submission struct {
	ID            string     `json:"id"`
	TaskID        string     `json:"taskId"`
	TaskTitle     string     `json:"taskTitle"`
	TaskWeek      int        `json:"taskWeek"`
	TeamID        string     `json:"teamId"`
	TeamName      string     `json:"teamName"`
	SubmittedBy   string     `json:"submittedBy"`
	URL           string     `json:"url"`
	Comment       string     `json:"comment"`
	Status        string     `json:"status"`
	ReviewComment string     `json:"reviewComment"`
	ReviewedAt    *time.Time `json:"reviewedAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

const submissionCols = `s.id::text, s.task_id::text, t.title, t.week, s.team_id::text, tm.name,
	coalesce(u.name, ''), s.url, s.comment, s.status, s.review_comment, s.reviewed_at, s.updated_at`

const submissionFrom = `
	from task_submissions s
	join module_tasks t on t.id = s.task_id
	join student_teams tm on tm.id = s.team_id
	left join users u on u.id = s.submitted_by`

func scanSubmissions(rows pgx.Rows) ([]Submission, error) {
	defer rows.Close()
	list := []Submission{}
	for rows.Next() {
		var x Submission
		if err := rows.Scan(&x.ID, &x.TaskID, &x.TaskTitle, &x.TaskWeek, &x.TeamID, &x.TeamName,
			&x.SubmittedBy, &x.URL, &x.Comment, &x.Status, &x.ReviewComment, &x.ReviewedAt, &x.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// SubmissionsForUser возвращает сдачи всех команд, в которых состоит студент.
func (s *Store) SubmissionsForUser(ctx context.Context, userID string) ([]Submission, error) {
	rows, err := s.pool.Query(ctx, `select `+submissionCols+submissionFrom+`
		where exists (select 1 from student_team_members m where m.team_id = s.team_id and m.user_id::text = $1)
		order by s.updated_at desc`, userID)
	if err != nil {
		return nil, err
	}
	return scanSubmissions(rows)
}

// AllSubmissions — для преподавателя: сначала ожидающие проверки, затем остальные.
func (s *Store) AllSubmissions(ctx context.Context) ([]Submission, error) {
	rows, err := s.pool.Query(ctx, `select `+submissionCols+submissionFrom+`
		order by (s.status = 'submitted') desc, s.updated_at desc`)
	if err != nil {
		return nil, err
	}
	return scanSubmissions(rows)
}

// PendingSubmissionCount — сколько работ ждут проверки.
func (s *Store) PendingSubmissionCount(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `select count(*)::int from task_submissions where status = 'submitted'`).Scan(&n)
	return n, err
}

// SubmitWork создаёт или обновляет сдачу команды по проекту. Проект должен быть опубликован,
// а студент — состоять в команде. Принятую работу менять нельзя.
func (s *Store) SubmitWork(ctx context.Context, taskID, teamID, userID, url, comment string) error {
	var member, published bool
	err := s.pool.QueryRow(ctx, `
		select exists (select 1 from student_team_members where team_id::text = $1 and user_id::text = $2),
		       exists (select 1 from module_tasks where id::text = $3 and published)`,
		teamID, userID, taskID).Scan(&member, &published)
	if err != nil {
		return err
	}
	if !published {
		return ErrNotFound
	}
	if !member {
		return ErrNotTeamMember
	}
	tag, err := s.pool.Exec(ctx, `
		insert into task_submissions (task_id, team_id, submitted_by, url, comment)
		select t.id, tm.id, $3::uuid, $4, $5
		from module_tasks t, student_teams tm
		where t.id::text = $1 and tm.id::text = $2
		on conflict (task_id, team_id) do update
		  set submitted_by = excluded.submitted_by, url = excluded.url, comment = excluded.comment,
		      status = 'submitted', review_comment = '', reviewed_at = null, updated_at = now()
		  where task_submissions.status <> 'accepted'`,
		taskID, teamID, userID, url, comment)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSubmissionAccepted
	}
	return nil
}

// ReviewSubmission фиксирует решение преподавателя: accepted или returned.
func (s *Store) ReviewSubmission(ctx context.Context, id, status, comment string) error {
	tag, err := s.pool.Exec(ctx, `
		update task_submissions
		set status = $2, review_comment = $3, reviewed_at = now(), updated_at = now()
		where id::text = $1`, id, status, comment)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SubmissionsSince возвращает работы, поступившие на проверку (новые и пересданные) после since,
// и текущее время БД — им клиент отмечает, до какого момента он уже всё видел.
func (s *Store) SubmissionsSince(ctx context.Context, since time.Time) ([]Submission, time.Time, error) {
	now, err := s.Now(ctx)
	if err != nil {
		return nil, now, err
	}
	rows, err := s.pool.Query(ctx, `select `+submissionCols+submissionFrom+`
		where s.status = 'submitted' and s.updated_at > $1
		order by s.updated_at limit 20`, since)
	if err != nil {
		return nil, now, err
	}
	list, err := scanSubmissions(rows)
	return list, now, err
}

// Now возвращает текущее время БД: единый источник времени для курсоров уведомлений.
func (s *Store) Now(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := s.pool.QueryRow(ctx, `select now()`).Scan(&now)
	return now, err
}
