package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

const maxJournalTitleLen = 80

type journalResponse struct {
	Columns []store.JournalColumn `json:"columns"`
	Grades  []store.JournalGrade  `json:"grades"`
}

// listJournal отдаёт преподавателю весь журнал: колонки и оценки всех студентов.
func (a *API) listJournal(w http.ResponseWriter, r *http.Request) {
	columns, err := a.store.JournalColumns(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	grades, err := a.store.JournalGrades(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, journalResponse{Columns: columns, Grades: grades})
}

// myJournal отдаёт студенту только его собственные оценки.
func (a *API) myJournal(w http.ResponseWriter, r *http.Request) {
	grades, err := a.store.MyGrades(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, grades)
}

type journalColumnRequest struct {
	Title string `json:"title"`
}

func parseJournalTitle(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req journalColumnRequest
	if !decode(w, r, &req) {
		return "", false
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || utf8.RuneCountInString(title) > maxJournalTitleLen {
		writeError(w, http.StatusBadRequest, "название колонки должно содержать от 1 до 80 символов")
		return "", false
	}
	return title, true
}

func (a *API) createJournalColumn(w http.ResponseWriter, r *http.Request) {
	title, ok := parseJournalTitle(w, r)
	if !ok {
		return
	}
	c, err := a.store.CreateJournalColumn(r.Context(), title, userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) updateJournalColumn(w http.ResponseWriter, r *http.Request) {
	title, ok := parseJournalTitle(w, r)
	if !ok {
		return
	}
	c, err := a.store.RenameJournalColumn(r.Context(), r.PathValue("id"), title)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "колонка не найдена")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *API) deleteJournalColumn(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteJournalColumn(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "колонка не найдена")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type setGradeRequest struct {
	ColumnID  string `json:"columnId"`
	StudentID string `json:"studentId"`
	Score     *int   `json:"score"` // null — снять оценку
}

func (a *API) setJournalGrade(w http.ResponseWriter, r *http.Request) {
	var req setGradeRequest
	if !decode(w, r, &req) {
		return
	}
	columnID, studentID := strings.TrimSpace(req.ColumnID), strings.TrimSpace(req.StudentID)
	switch {
	case columnID == "" || studentID == "":
		writeError(w, http.StatusBadRequest, "укажите колонку и студента")
		return
	case req.Score != nil && (*req.Score < store.MinScore || *req.Score > store.MaxScore):
		writeError(w, http.StatusBadRequest, "оценка должна быть целым числом от 0 до 100")
		return
	}
	err := a.store.SetGrade(r.Context(), columnID, studentID, req.Score)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "колонка или студент не найдены")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
