package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

const maxTeamSize = 5 // включая создателя

func (a *API) lookupStudent(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	u, err := a.store.StudentByEmail(r.Context(), email, me.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "студент с таким email не найден")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, store.GroupMember{ID: u.ID, Name: u.Name, Email: strings.ToLower(u.Email)})
}

func (a *API) listTeams(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.TeamsForUser(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type createTeamRequest struct {
	Name         string   `json:"name"`
	MemberEmails []string `json:"memberEmails"`
}

func (a *API) createTeam(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req createTeamRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название команды должно содержать от 1 до 80 символов")
		return
	}
	if len(req.MemberEmails) > maxTeamSize-1 {
		writeError(w, http.StatusBadRequest, "в команде может быть не больше 5 человек, включая создателя")
		return
	}

	seen := map[string]bool{strings.ToLower(me.Email): true}
	emails := make([]string, 0, len(req.MemberEmails))
	for _, email := range req.MemberEmails {
		email = strings.ToLower(strings.TrimSpace(email))
		switch {
		case email == "":
			writeError(w, http.StatusBadRequest, "email участника не может быть пустым")
			return
		case seen[email]:
			writeError(w, http.StatusBadRequest, "email участников не должны повторяться и совпадать с вашим")
			return
		}
		seen[email] = true
		emails = append(emails, email)
	}

	var ids []string
	if len(emails) > 0 {
		found, err := a.store.StudentsByEmails(r.Context(), emails)
		if err != nil {
			serverError(w, err)
			return
		}
		if len(found) != len(emails) {
			writeError(w, http.StatusBadRequest, "один или несколько адресов не принадлежат аккаунтам студентов")
			return
		}
		for _, student := range found {
			ids = append(ids, student.ID)
		}
	}

	id, err := a.store.CreateTeam(r.Context(), name, me.ID, ids)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) listTeacherTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := a.store.TeamsForTeacher(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teams)
}

func (a *API) setTeamLeader(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"userId"`
	}
	if !decode(w, r, &req) {
		return
	}
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		writeError(w, http.StatusBadRequest, "укажите участника")
		return
	}
	err := a.store.SetTeamLeader(r.Context(), r.PathValue("id"), userID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "команда не найдена")
	case errors.Is(err, store.ErrLeaderNotMember):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		// Права на репозиторий следуют за лидером: прежнего понижаем, нового повышаем.
		if team, err := a.store.TeamByID(r.Context(), r.PathValue("id")); err == nil {
			a.syncTeam(r.Context(), team)
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
