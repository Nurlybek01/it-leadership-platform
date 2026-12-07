package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type ChatMessage struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"senderId"`
	SenderName string    `json:"senderName"`
	SenderRole Role      `json:"senderRole"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ChatUnreadCount struct {
	TeamID *string `json:"teamId"`
	Count  int     `json:"count"`
}

func (s *Store) CanAccessTeamChat(ctx context.Context, teamID string, user User) (bool, error) {
	var allowed bool
	var query string
	switch user.Role {
	case RoleTeacher:
		query = `
			select exists (
				select 1 from student_teams
				where id::text = $1
			)`
	case RoleStudent:
		query = `
			select exists (
				select 1 from student_team_members
				where team_id::text = $1 and user_id = $2
			)`
	default:
		return false, nil
	}
	var err error
	if user.Role == RoleTeacher {
		err = s.pool.QueryRow(ctx, query, teamID).Scan(&allowed)
	} else {
		err = s.pool.QueryRow(ctx, query, teamID, user.ID).Scan(&allowed)
	}
	return allowed, err
}

func (s *Store) ChatMessages(ctx context.Context, teamID string) ([]ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `
		with recent as (
			select id, sender_id, content, created_at
			from chat_messages
			where ($1 <> '' and team_id::text = $1)
			   or ($1 = '' and group_id is null and team_id is null)
			order by created_at desc, id desc
			limit 100
		)
		select recent.id::text, recent.sender_id::text, u.name, u.role,
		       recent.content, recent.created_at
		from recent
		join users u on u.id = recent.sender_id
		order by recent.created_at, recent.id`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := []ChatMessage{}
	for rows.Next() {
		var message ChatMessage
		if err := rows.Scan(
			&message.ID, &message.SenderID, &message.SenderName, &message.SenderRole,
			&message.Content, &message.CreatedAt,
		); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (s *Store) MarkChatRead(
	ctx context.Context,
	userID string,
	teamID string,
	message ChatMessage,
) error {
	if message.ID == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		insert into chat_reads (user_id, room_id, last_read_at, last_read_message_id)
		values ($1, $2, $3, $4)
		on conflict (user_id, room_id) do update
		set last_read_at = excluded.last_read_at,
		    last_read_message_id = excluded.last_read_message_id
		where (excluded.last_read_at, excluded.last_read_message_id) >
		      (chat_reads.last_read_at, chat_reads.last_read_message_id)`,
		userID, teamID, message.CreatedAt, message.ID,
	)
	return err
}

func (s *Store) UnreadChatMessages(
	ctx context.Context,
	user User,
) ([]ChatUnreadCount, error) {
	rows, err := s.pool.Query(ctx, `
		select cm.team_id::text, count(*)::int
		from chat_messages cm
		left join chat_reads cr
		  on cr.user_id = $1 and cr.room_id = coalesce(cm.team_id::text, '')
		where cm.sender_id <> $1
		  and (cm.team_id is not null or cm.group_id is null)
		  and (
		    cr.last_read_message_id is null
		    or (cm.created_at, cm.id) > (cr.last_read_at, cr.last_read_message_id)
		  )
		  and (
		    $2 = 'teacher'
		    or cm.team_id is null
		    or exists (
		      select 1 from student_team_members stm
		      where stm.team_id = cm.team_id and stm.user_id = $1
		    )
		  )
		group by cm.team_id
		order by cm.team_id nulls first`, user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := []ChatUnreadCount{}
	for rows.Next() {
		var count ChatUnreadCount
		if err := rows.Scan(&count.TeamID, &count.Count); err != nil {
			return nil, err
		}
		counts = append(counts, count)
	}
	return counts, rows.Err()
}

func (s *Store) CreateChatMessage(
	ctx context.Context,
	teamID string,
	sender User,
	content string,
) (ChatMessage, error) {
	message := ChatMessage{
		SenderID:   sender.ID,
		SenderName: sender.Name,
		SenderRole: sender.Role,
		Content:    content,
	}
	err := s.pool.QueryRow(ctx, `
		insert into chat_messages (team_id, sender_id, content)
		values (nullif($1, '')::uuid, $2, $3)
		returning id::text, created_at`, teamID, sender.ID, content,
	).Scan(&message.ID, &message.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23503" &&
		pgErr.ConstraintName == "chat_messages_team_id_fkey" {
		return ChatMessage{}, ErrNotFound
	}
	return message, err
}
