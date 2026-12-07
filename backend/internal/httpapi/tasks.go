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

// checkDueDate проверяет срок сдачи: не раньше сегодняшнего дня и не позже последнего дня
// семестра. Если дата начала семестра не задана, верхняя граница не проверяется.
// Возвращает текст ошибки или пустую строку.
func checkDueDate(due string, semesterStart time.Time, hasSemester bool, today time.Time) string {
	d, err := time.ParseInLocation(store.DateLayout, due, time.Local)
	if err != nil {
		return "срок сдачи должен быть датой в формате ГГГГ-ММ-ДД"
	}
	if d.Before(midnight(today)) {
		return "срок сдачи не может быть раньше сегодняшнего дня"
	}
	if hasSemester {
		if end := semesterEnd(semesterStart); d.After(end) {
			return "срок сдачи не может быть позже последнего дня семестра (" + end.Format("02.01.2006") + ")"
		}
	}
	return ""
}

// validateDue применяет checkDueDate; неизменённый срок существующего задания не проверяется,
// иначе нельзя было бы опубликовать или снять с публикации задание с уже прошедшим сроком.
func (a *API) validateDue(w http.ResponseWriter, r *http.Request, due, unchanged string) bool {
	if due == "" || due == unchanged {
		return true
	}
	start, ok, err := a.store.SemesterStart(r.Context())
	if err != nil {
		serverError(w, err)
		return false
	}
	if msg := checkDueDate(due, start, ok, time.Now()); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return false
	}
	return true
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
	if !a.validateDue(w, r, in.DueDate, "") {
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
	id := r.PathValue("id")
	current, err := a.store.TaskByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "задание не найдено")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	if !a.validateDue(w, r, in.DueDate, current.DueDate) {
		return
	}
	t, err := a.store.UpdateTask(r.Context(), id, in)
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
