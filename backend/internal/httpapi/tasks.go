package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/store"
)

const (
	maxTaskDescriptionLen = 20_000
	maxWeek               = 52
)

func (a *API) listTasks(w http.ResponseWriter, r *http.Request) {
	onlyPublished := userFromContext(r.Context()).Role != store.RoleTeacher
	list, err := a.store.ListTasks(r.Context(), onlyPublished)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type taskRequest struct {
	ModuleID    string `json:"moduleId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Week        int    `json:"week"`
	DueDate     string `json:"dueDate"`
	Published   bool   `json:"published"`
}

func parseTaskRequest(w http.ResponseWriter, r *http.Request) (store.TaskInput, bool) {
	var req taskRequest
	if !decode(w, r, &req) {
		return store.TaskInput{}, false
	}
	in := store.TaskInput{
		ModuleID:    strings.TrimSpace(req.ModuleID),
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Week:        req.Week,
		DueDate:     strings.TrimSpace(req.DueDate),
		Published:   req.Published,
	}
	switch {
	case in.ModuleID == "":
		writeError(w, http.StatusBadRequest, "выберите модуль")
	case in.Title == "" || utf8.RuneCountInString(in.Title) > maxTitleLen:
		writeError(w, http.StatusBadRequest, "название должно содержать от 1 до 150 символов")
	case utf8.RuneCountInString(in.Description) > maxTaskDescriptionLen:
		writeError(w, http.StatusBadRequest, "описание задания слишком длинное")
	case in.Week < 1 || in.Week > maxWeek:
		writeError(w, http.StatusBadRequest, "неделя должна быть от 1 до 52")
	case in.DueDate != "" && !validDate(in.DueDate):
		writeError(w, http.StatusBadRequest, "срок сдачи должен быть датой в формате ГГГГ-ММ-ДД")
	default:
		return in, true
	}
	return store.TaskInput{}, false
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func (a *API) createTask(w http.ResponseWriter, r *http.Request) {
	in, ok := parseTaskRequest(w, r)
	if !ok {
		return
	}
	t, err := a.store.CreateTask(r.Context(), in, userFromContext(r.Context()).ID)
	if errors.Is(err, store.ErrBadModule) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) updateTask(w http.ResponseWriter, r *http.Request) {
	in, ok := parseTaskRequest(w, r)
	if !ok {
		return
	}
	t, err := a.store.UpdateTask(r.Context(), r.PathValue("id"), in)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "задание не найдено")
	case errors.Is(err, store.ErrBadModule):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, t)
	}
}

func (a *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteTask(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "задание не найдено")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
