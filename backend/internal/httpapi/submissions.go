package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/store"
)

const (
	maxSubmissionURLLen     = 500
	maxSubmissionCommentLen = 2000
)

// mySubmissions — сдачи команд студента.
func (a *API) mySubmissions(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.SubmissionsForUser(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type submitRequest struct {
	TeamID  string `json:"teamId"`
	URL     string `json:"url"`
	Comment string `json:"comment"`
}

func validHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// submitWork — команда сдаёт (или пересдаёт) проект.
func (a *API) submitWork(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if !decode(w, r, &req) {
		return
	}
	req.TeamID = strings.TrimSpace(req.TeamID)
	req.URL = strings.TrimSpace(req.URL)
	req.Comment = strings.TrimSpace(req.Comment)
	switch {
	case req.TeamID == "":
		writeError(w, http.StatusBadRequest, "выберите команду")
		return
	case req.URL == "" && req.Comment == "":
		writeError(w, http.StatusBadRequest, "добавьте ссылку на работу или комментарий")
		return
	case req.URL != "" && (!validHTTPURL(req.URL) || utf8.RuneCountInString(req.URL) > maxSubmissionURLLen):
		writeError(w, http.StatusBadRequest, "ссылка должна начинаться с http:// или https://")
		return
	case utf8.RuneCountInString(req.Comment) > maxSubmissionCommentLen:
		writeError(w, http.StatusBadRequest, "комментарий не должен быть длиннее 2000 символов")
		return
	}
	err := a.store.SubmitWork(r.Context(), r.PathValue("id"), req.TeamID, userFromContext(r.Context()).ID, req.URL, req.Comment)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "проект не найден или не опубликован")
	case errors.Is(err, store.ErrNotTeamMember):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, store.ErrSubmissionAccepted):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

type teacherSubmissionsResponse struct {
	Pending     int                `json:"pending"`
	Submissions []store.Submission `json:"submissions"`
}

// listTeacherSubmissions — все сдачи для проверки.
func (a *API) listTeacherSubmissions(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.AllSubmissions(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	pending := 0
	for _, s := range list {
		if s.Status == store.SubmissionSubmitted {
			pending++
		}
	}
	writeJSON(w, http.StatusOK, teacherSubmissionsResponse{Pending: pending, Submissions: list})
}

// pendingSubmissions — число работ, ожидающих проверки (для обзора преподавателя).
func (a *API) pendingSubmissions(w http.ResponseWriter, r *http.Request) {
	n, err := a.store.PendingSubmissionCount(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"pending": n})
}

type reviewRequest struct {
	Status  string `json:"status"` // accepted | returned
	Comment string `json:"comment"`
}

func (a *API) reviewSubmission(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if !decode(w, r, &req) {
		return
	}
	req.Comment = strings.TrimSpace(req.Comment)
	switch {
	case req.Status != store.SubmissionAccepted && req.Status != store.SubmissionReturned:
		writeError(w, http.StatusBadRequest, "статус: accepted или returned")
		return
	case req.Status == store.SubmissionReturned && req.Comment == "":
		writeError(w, http.StatusBadRequest, "укажите, что нужно доработать")
		return
	case utf8.RuneCountInString(req.Comment) > maxSubmissionCommentLen:
		writeError(w, http.StatusBadRequest, "комментарий не должен быть длиннее 2000 символов")
		return
	}
	err := a.store.ReviewSubmission(r.Context(), r.PathValue("id"), req.Status, req.Comment)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "сдача не найдена")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type notificationsResponse struct {
	Now         time.Time          `json:"now"`
	Pending     int                `json:"pending"`
	Submissions []store.Submission `json:"submissions"`
}

// teacherNotifications — для всплывающих уведомлений: сдачи, пришедшие после ?after=.
// Без after отдаёт только метку времени и число работ на проверке (первый запрос после входа).
func (a *API) teacherNotifications(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pending, err := a.store.PendingSubmissionCount(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	res := notificationsResponse{Pending: pending, Submissions: []store.Submission{}}
	if raw := r.URL.Query().Get("after"); raw != "" {
		after, perr := time.Parse(time.RFC3339Nano, raw)
		if perr != nil {
			writeError(w, http.StatusBadRequest, "after: время в формате RFC 3339")
			return
		}
		list, now, err := a.store.SubmissionsSince(ctx, after)
		if err != nil {
			serverError(w, err)
			return
		}
		res.Submissions, res.Now = list, now
	} else {
		now, err := a.store.Now(ctx)
		if err != nil {
			serverError(w, err)
			return
		}
		res.Now = now
	}
	writeJSON(w, http.StatusOK, res)
}
