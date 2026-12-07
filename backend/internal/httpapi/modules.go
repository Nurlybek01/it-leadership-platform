package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

const (
	maxTitleLen   = 150
	maxDescLen    = 500
	maxContentLen = 100_000
)

func (a *API) listModules(w http.ResponseWriter, r *http.Request) {
	onlyPublished := userFromContext(r.Context()).Role != store.RoleTeacher
	list, err := a.store.ListModules(r.Context(), onlyPublished)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *API) getModule(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	onlyPublished := user.Role != store.RoleTeacher
	m, err := a.store.ModuleByID(r.Context(), r.PathValue("id"), onlyPublished)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	m.Attachments = a.withURLs(m.Attachments, user)
	writeJSON(w, http.StatusOK, m)
}

type moduleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Published   bool   `json:"published"`
}

func parseModuleRequest(w http.ResponseWriter, r *http.Request) (store.ModuleInput, bool) {
	var req moduleRequest
	if !decode(w, r, &req) {
		return store.ModuleInput{}, false
	}
	in := store.ModuleInput{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Content:     req.Content,
		Published:   req.Published,
	}
	switch {
	case in.Title == "" || utf8.RuneCountInString(in.Title) > maxTitleLen:
		writeError(w, http.StatusBadRequest, "название должно содержать от 1 до 150 символов")
	case utf8.RuneCountInString(in.Description) > maxDescLen:
		writeError(w, http.StatusBadRequest, "описание не должно быть длиннее 500 символов")
	case utf8.RuneCountInString(in.Content) > maxContentLen:
		writeError(w, http.StatusBadRequest, "текст лекции слишком длинный")
	default:
		return in, true
	}
	return store.ModuleInput{}, false
}

func (a *API) createModule(w http.ResponseWriter, r *http.Request) {
	in, ok := parseModuleRequest(w, r)
	if !ok {
		return
	}
	id, err := a.store.CreateModule(r.Context(), in, userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	m, err := a.store.ModuleByID(r.Context(), id, false)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (a *API) updateModule(w http.ResponseWriter, r *http.Request) {
	in, ok := parseModuleRequest(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := a.store.UpdateModule(r.Context(), id, in); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	m, err := a.store.ModuleByID(r.Context(), id, false)
	if err != nil {
		serverError(w, err)
		return
	}
	m.Attachments = a.withURLs(m.Attachments, userFromContext(r.Context()))
	writeJSON(w, http.StatusOK, m)
}

func (a *API) deleteModule(w http.ResponseWriter, r *http.Request) {
	names, err := a.store.DeleteModule(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	for _, n := range names {
		a.removeFile(n)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) moveModule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Direction int `json:"direction"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Direction != -1 && req.Direction != 1 {
		writeError(w, http.StatusBadRequest, "direction должен быть -1 или 1")
		return
	}
	if err := a.store.MoveModule(r.Context(), r.PathValue("id"), req.Direction); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
