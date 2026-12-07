package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	AbsenceClosureCost = 150
	ScorePointCost     = 75
	RetakeCost         = 300
	MaxScoreBonus      = 15
)

var (
	ErrInsufficientBonusPoints = errors.New("недостаточно бонусных баллов")
	ErrScoreBonusLimit         = errors.New("превышен лимит дополнительных баллов")
	ErrBonusRequestReviewed    = errors.New("заявка уже рассмотрена")
	ErrInvalidBonusRequest     = errors.New("некорректная заявка на бонус")
)

type BonusRequest struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"studentId,omitempty"`
	StudentName  string    `json:"studentName,omitempty"`
	StudentEmail string    `json:"studentEmail,omitempty"`
	Kind         string    `json:"kind"`
	Target       string    `json:"target"`
	Amount       int       `json:"amount"`
	Cost         int       `json:"cost"`
	Status       string    `json:"status"`
	ReviewNote   string    `json:"reviewNote"`
	CreatedAt    time.Time `json:"createdAt"`
}

type BonusShop struct {
	EarnedPoints    int            `json:"earnedPoints"`
	AvailablePoints int            `json:"availablePoints"`
	ReservedPoints  int            `json:"reservedPoints"`
	Requests        []BonusRequest `json:"requests"`
}

func (s *Store) BonusShopForUser(ctx context.Context, userID string) (BonusShop, error) {
	var shop BonusShop
	var chargedPoints int
	err := s.pool.QueryRow(ctx, `
		select coalesce((
		         select sum(points) from student_achievements where user_id = $1
		       ), 0)::int,
		       coalesce((
		         select sum(cost) from student_bonus_requests
		         where student_id = $1 and status in ('pending', 'approved')
		       ), 0)::int,
		       coalesce((
		         select sum(cost) from student_bonus_requests
		         where student_id = $1 and status = 'pending'
		       ), 0)::int`,
		userID,
	).Scan(&shop.EarnedPoints, &chargedPoints, &shop.ReservedPoints)
	if err != nil {
		return BonusShop{}, err
	}
	shop.AvailablePoints = shop.EarnedPoints - chargedPoints
	shop.Requests, err = s.poolRequestsForUser(ctx, userID)
	if err != nil {
		return BonusShop{}, err
	}
	return shop, nil
}

func (s *Store) poolRequestsForUser(ctx context.Context, userID string) ([]BonusRequest, error) {
	rows, err := s.pool.Query(ctx, `
		select id::text, kind, target, amount, cost, status, review_note, created_at
		from student_bonus_requests
		where student_id = $1
		order by created_at desc, id desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := []BonusRequest{}
	for rows.Next() {
		var request BonusRequest
		if err := rows.Scan(
			&request.ID, &request.Kind, &request.Target, &request.Amount,
			&request.Cost, &request.Status, &request.ReviewNote, &request.CreatedAt,
		); err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (s *Store) CreateBonusRequest(
	ctx context.Context,
	userID, kind, target string,
	amount int,
) (BonusRequest, error) {
	target = strings.TrimSpace(target)
	cost := 0
	switch kind {
	case "absence":
		if target == "" || amount != 1 {
			return BonusRequest{}, ErrInvalidBonusRequest
		}
		cost = AbsenceClosureCost
	case "score_bonus":
		if !ValidControlSlot(target) || amount < 1 || amount > MaxScoreBonus {
			return BonusRequest{}, ErrInvalidBonusRequest
		}
		cost = amount * ScorePointCost
	case "retake":
		if target == "" || amount != 1 {
			return BonusRequest{}, ErrInvalidBonusRequest
		}
		cost = RetakeCost
	default:
		return BonusRequest{}, ErrInvalidBonusRequest
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return BonusRequest{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 and role = 'student' for update`,
		userID,
	).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return BonusRequest{}, ErrNotFound
	} else if err != nil {
		return BonusRequest{}, err
	}

	var earnedPoints, reservedPoints int
	err = tx.QueryRow(ctx, `
		select coalesce((
		         select sum(points) from student_achievements where user_id = $1
		       ), 0)::int,
		       coalesce((
		         select sum(cost) from student_bonus_requests
		         where student_id = $1 and status in ('pending', 'approved')
		       ), 0)::int`,
		userID,
	).Scan(&earnedPoints, &reservedPoints)
	if err != nil {
		return BonusRequest{}, err
	}
	if earnedPoints-reservedPoints < cost {
		return BonusRequest{}, ErrInsufficientBonusPoints
	}

	if kind == "score_bonus" {
		var reservedAmount int
		if err := tx.QueryRow(ctx, `
			select coalesce(sum(amount), 0)::int
			from student_bonus_requests
			where student_id::text = $1 and kind = 'score_bonus' and target = $2
			  and status in ('pending', 'approved')`,
			userID, target,
		).Scan(&reservedAmount); err != nil {
			return BonusRequest{}, err
		}
		if reservedAmount+amount > MaxScoreBonus {
			return BonusRequest{}, ErrScoreBonusLimit
		}
	}

	var request BonusRequest
	request.StudentID = userID
	request.Kind = kind
	request.Target = target
	request.Amount = amount
	request.Cost = cost
	request.Status = "pending"
	err = tx.QueryRow(ctx, `
		insert into student_bonus_requests (student_id, kind, target, amount, cost)
		values ($1, $2, $3, $4, $5)
		returning id::text, created_at`,
		userID, kind, target, amount, cost,
	).Scan(&request.ID, &request.CreatedAt)
	if err != nil {
		return BonusRequest{}, err
	}
	return request, tx.Commit(ctx)
}

func ValidControlSlot(slot string) bool {
	return slot == "rk1" || slot == "rk2" || slot == "exam"
}

func (s *Store) BonusRequestsForTeacher(ctx context.Context) ([]BonusRequest, error) {
	rows, err := s.pool.Query(ctx, `
		select br.id::text, br.student_id::text, u.name, lower(u.email),
		       br.kind, br.target, br.amount, br.cost, br.status, br.review_note, br.created_at
		from student_bonus_requests br
		join users u on u.id = br.student_id
		order by (br.status = 'pending') desc, br.created_at desc, br.id desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := []BonusRequest{}
	for rows.Next() {
		var request BonusRequest
		if err := rows.Scan(
			&request.ID, &request.StudentID, &request.StudentName, &request.StudentEmail,
			&request.Kind, &request.Target, &request.Amount, &request.Cost,
			&request.Status, &request.ReviewNote, &request.CreatedAt,
		); err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (s *Store) ReviewBonusRequest(
	ctx context.Context,
	requestID, reviewerID, decision, reviewNote string,
) error {
	if decision != "approved" && decision != "rejected" {
		return ErrInvalidBonusRequest
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var request BonusRequest
	err = tx.QueryRow(ctx, `
		select id::text, student_id::text, kind, target, amount, cost, status
		from student_bonus_requests
		where id::text = $1
		for update`,
		requestID,
	).Scan(
		&request.ID, &request.StudentID, &request.Kind, &request.Target,
		&request.Amount, &request.Cost, &request.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if request.Status != "pending" {
		return ErrBonusRequestReviewed
	}

	var lockedID string
	if err := tx.QueryRow(ctx,
		`select id::text from users where id::text = $1 for update`,
		request.StudentID,
	).Scan(&lockedID); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
		update student_bonus_requests
		set status = $2, reviewed_by = $3, review_note = $4, reviewed_at = now()
		where id::text = $1 and status = 'pending'`,
		requestID, decision, reviewerID, strings.TrimSpace(reviewNote),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrBonusRequestReviewed
	}
	return tx.Commit(ctx)
}
