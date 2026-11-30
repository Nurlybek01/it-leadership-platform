package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

const maxChatMessageLength = 4000

type ChatMessage struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"senderId"`
	SenderName string    `json:"senderName"`
	SenderRole Role      `json:"senderRole"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (s *Store) CanAccessTeamChat(ctx context.Context, groupID string, user User) (bool, error) {
	var allowed bool
	var query string
	switch user.Role {
	case RoleTeacher:
		query = `
			select exists (
				select 1 from student_groups
				where id::text = $1 and created_by = $2
			)`
	case RoleStudent:
		query = `
			select exists (
				select 1 from student_group_members
				where group_id::text = $1 and user_id = $2
			)`
	default:
		return false, nil
	}
	err := s.pool.QueryRow(ctx, query, groupID, user.ID).Scan(&allowed)
	return allowed, err
}

func (s *Store) ChatMessages(ctx context.Context, groupID string) ([]ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `
		with recent as (
			select id, sender_id, content, created_at
			from chat_messages
			where group_id::text is not distinct from nullif($1, '')
			order by created_at desc, id desc
			limit 100
		)
		select recent.id::text, recent.sender_id::text, u.name, u.role,
		       recent.content, recent.created_at
		from recent
		join users u on u.id = recent.sender_id
		order by recent.created_at, recent.id`, groupID)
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

func (s *Store) CreateChatMessage(
	ctx context.Context,
	groupID string,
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
		insert into chat_messages (group_id, sender_id, content)
		values (nullif($1, '')::uuid, $2, $3)
		returning id::text, created_at`, groupID, sender.ID, content,
	).Scan(&message.ID, &message.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23503" &&
		pgErr.ConstraintName == "chat_messages_group_id_fkey" {
		return ChatMessage{}, ErrNotFound
	}
	return message, err
}

func (a *API) listChatMessages(w http.ResponseWriter, r *http.Request) {
	groupID := strings.TrimSpace(r.URL.Query().Get("groupId"))
	if groupID != "" {
		allowed, err := a.store.CanAccessTeamChat(
			r.Context(),
			groupID,
			userFromContext(r.Context()),
		)
		if err != nil {
			serverError(w, err)
			return
		}
		if !allowed {
			writeError(w, http.StatusNotFound, "чат группы не найден")
			return
		}
	}

	messages, err := a.store.ChatMessages(r.Context(), groupID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

type createChatMessageRequest struct {
	GroupID string `json:"groupId"`
	Content string `json:"content"`
}

func (a *API) createChatMessage(w http.ResponseWriter, r *http.Request) {
	var req createChatMessageRequest
	if !decode(w, r, &req) {
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" || utf8.RuneCountInString(content) > maxChatMessageLength {
		writeError(w, http.StatusBadRequest, "сообщение должно содержать от 1 до 4000 символов")
		return
	}

	sender := userFromContext(r.Context())
	groupID := strings.TrimSpace(req.GroupID)
	if groupID == "" {
		if sender.Role != RoleTeacher {
			writeError(w, http.StatusForbidden, "публиковать сообщения в общем чате может только преподаватель")
			return
		}
	} else {
		allowed, err := a.store.CanAccessTeamChat(r.Context(), groupID, sender)
		if err != nil {
			serverError(w, err)
			return
		}
		if !allowed {
			writeError(w, http.StatusNotFound, "чат группы не найден")
			return
		}
	}

	message, err := a.store.CreateChatMessage(r.Context(), groupID, sender, content)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "чат группы не найден")
			return
		}
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}
