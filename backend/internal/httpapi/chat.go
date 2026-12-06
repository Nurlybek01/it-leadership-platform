package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

const maxChatMessageLength = 4000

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
	user := userFromContext(r.Context())
	if len(messages) > 0 {
		if err := a.store.MarkChatRead(
			r.Context(),
			user.ID,
			teamID,
			messages[len(messages)-1],
		); err != nil {
			serverError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, messages)
}

func (a *API) listUnreadChatMessages(w http.ResponseWriter, r *http.Request) {
	counts, err := a.store.UnreadChatMessages(r.Context(), userFromContext(r.Context()))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, counts)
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
		if sender.Role != store.RoleTeacher {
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
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "чат команды не найден")
			return
		}
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}
