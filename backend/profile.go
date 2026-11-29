package main

import (
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxBioLen        = 500
	maxStudyGroupLen = 30
)

// Допустимые IT-направления (роли); пустая строка — «не выбрано».
var directions = map[string]bool{
	"frontend": true, "backend": true, "fullstack": true, "mobile": true,
	"devops": true, "qa": true, "data": true, "ml": true,
	"design": true, "pm": true, "security": true, "gamedev": true,
}

var nicknameRe = regexp.MustCompile(`^[\p{L}\p{N}_.-]{2,30}$`)

type profileRequest struct {
	Name       string `json:"name"`
	Nickname   string `json:"nickname"`
	Bio        string `json:"bio"`
	StudyGroup string `json:"studyGroup"`
	Direction  string `json:"direction"`
}

func (a *API) updateProfile(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req profileRequest
	if !decode(w, r, &req) {
		return
	}
	p := Profile{
		Name:       strings.TrimSpace(req.Name),
		Nickname:   strings.TrimSpace(req.Nickname),
		Bio:        strings.TrimSpace(req.Bio),
		StudyGroup: strings.TrimSpace(req.StudyGroup),
		Direction:  strings.TrimSpace(req.Direction),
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
	case utf8.RuneCountInString(p.StudyGroup) > maxStudyGroupLen:
		writeError(w, http.StatusBadRequest, "название группы не должно быть длиннее 30 символов")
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
