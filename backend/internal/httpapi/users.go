package httpapi

import (
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

const maxBioLen = 500

func (a *API) listStudents(w http.ResponseWriter, r *http.Request) {
	students, err := a.store.ListStudents(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, students)
}

// Допустимые IT-направления (роли); пустая строка — «не выбрано».
var directions = map[string]bool{
	"frontend": true, "backend": true, "fullstack": true, "mobile": true,
	"devops": true, "qa": true, "data": true, "ml": true,
	"design": true, "pm": true, "security": true, "gamedev": true,
}

var nicknameRe = regexp.MustCompile(`^[\p{L}\p{N}_.-]{2,30}$`)

type profileRequest struct {
	Name      string `json:"name"`
	Nickname  string `json:"nickname"`
	Bio       string `json:"bio"`
	Direction string `json:"direction"`
}

func (a *API) updateProfile(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req profileRequest
	if !decode(w, r, &req) {
		return
	}
	p := store.Profile{
		Name:      strings.TrimSpace(req.Name),
		Nickname:  strings.TrimSpace(req.Nickname),
		Bio:       strings.TrimSpace(req.Bio),
		Direction: strings.TrimSpace(req.Direction),
	}
	switch {
	case p.Name == "" || utf8.RuneCountInString(p.Name) > 100:
		writeError(w, http.StatusBadRequest, "ФИО должно содержать от 1 до 100 символов")
		return
	case p.Nickname != "" && !nicknameRe.MatchString(p.Nickname):
		writeError(w, http.StatusBadRequest, "ник: 2–30 символов, только буквы, цифры, «_», «.» и «-»")
		return
	case utf8.RuneCountInString(p.Bio) > maxBioLen:
		writeError(w, http.StatusBadRequest, "описание не должно быть длиннее 500 символов")
		return
	case p.Direction != "" && !directions[p.Direction]:
		writeError(w, http.StatusBadRequest, "неизвестное направление")
		return
	}

	u, err := a.store.UpdateProfile(r.Context(), me.ID, p)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

const (
	maxPositionLen = 100
	maxContactsLen = 300
)

type teacherProfileRequest struct {
	Name       string `json:"name"`
	Nickname   string `json:"nickname"`
	Position   string `json:"position"`
	Department string `json:"department"`
	Contacts   string `json:"contacts"`
	Bio        string `json:"bio"`
}

// updateTeacherProfile сохраняет профиль преподавателя: кроме общих полей — должность,
// кафедру/дисциплину и контакты для связи.
func (a *API) updateTeacherProfile(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req teacherProfileRequest
	if !decode(w, r, &req) {
		return
	}
	p := store.TeacherProfile{
		Name:       strings.TrimSpace(req.Name),
		Nickname:   strings.TrimSpace(req.Nickname),
		Position:   strings.TrimSpace(req.Position),
		Department: strings.TrimSpace(req.Department),
		Contacts:   strings.TrimSpace(req.Contacts),
		Bio:        strings.TrimSpace(req.Bio),
	}
	switch {
	case p.Name == "" || utf8.RuneCountInString(p.Name) > 100:
		writeError(w, http.StatusBadRequest, "ФИО должно содержать от 1 до 100 символов")
		return
	case p.Nickname != "" && !nicknameRe.MatchString(p.Nickname):
		writeError(w, http.StatusBadRequest, "ник: 2–30 символов, только буквы, цифры, «_», «.» и «-»")
		return
	case utf8.RuneCountInString(p.Position) > maxPositionLen:
		writeError(w, http.StatusBadRequest, "должность не должна быть длиннее 100 символов")
		return
	case utf8.RuneCountInString(p.Department) > maxPositionLen:
		writeError(w, http.StatusBadRequest, "кафедра / дисциплина не должны быть длиннее 100 символов")
		return
	case utf8.RuneCountInString(p.Contacts) > maxContactsLen:
		writeError(w, http.StatusBadRequest, "контакты не должны быть длиннее 300 символов")
		return
	case utf8.RuneCountInString(p.Bio) > maxBioLen:
		writeError(w, http.StatusBadRequest, "описание не должно быть длиннее 500 символов")
		return
	}

	u, err := a.store.UpdateTeacherProfile(r.Context(), me.ID, p)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}
