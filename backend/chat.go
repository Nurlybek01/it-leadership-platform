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

func (a *API) listChatMessages(w http.ResponseWriter, r *http.Request) {
	teamID := strings.TrimSpace(r.URL.Query().Get("teamId"))
	if teamID == "" {
		teamID = strings.TrimSpace(r.URL.Query().Get("groupId"))
	}
	if teamID != "" {
		allowed, err := a.store.CanAccessTeamChat(
			r.Context(),
			teamID,
			userFromContext(r.Context()),
		)
		if err != nil {
			serverError(w, err)
			return
		}
		if !allowed {
			writeError(w, http.StatusNotFound, "чат команды не найден")
			return
		}
	}

	messages, err := a.store.ChatMessages(r.Context(), teamID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

type createChatMessageRequest struct {
	TeamID  string `json:"teamId"`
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
	teamID := strings.TrimSpace(req.TeamID)
	if teamID == "" {
		teamID = strings.TrimSpace(req.GroupID)
	}
	if teamID == "" {
		if sender.Role != RoleTeacher {
			writeError(w, http.StatusForbidden, "публиковать сообщения в общем чате может только преподаватель")
			return
		}
	} else {
		allowed, err := a.store.CanAccessTeamChat(r.Context(), teamID, sender)
		if err != nil {
			serverError(w, err)
			return
		}
		if !allowed {
			writeError(w, http.StatusNotFound, "чат команды не найден")
			return
		}
	}

	message, err := a.store.CreateChatMessage(r.Context(), teamID, sender, content)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "чат команды не найден")
			return
		}
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}
