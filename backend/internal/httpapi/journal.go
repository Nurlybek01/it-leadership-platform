package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"backend/internal/store"
)

// listJournalGroups отдаёт преподавателю все учебные группы.
func (a *API) listJournalGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.JournalGroups(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type journalGroupResponse struct {
	Group    store.JournalGroup   `json:"group"`
	Students []store.GroupMember  `json:"students"`
	Scores   []store.JournalScore `json:"scores"`
}

// getJournalGroup отдаёт журнал одной группы: студентов и их оценки.
func (a *API) getJournalGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	group, err := a.store.JournalGroupByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "учебная группа не найдена")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	students, err := a.store.JournalGroupStudents(r.Context(), id)
	if err != nil {
		serverError(w, err)
		return
	}
	scores, err := a.store.JournalScoresForGroup(r.Context(), id)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, journalGroupResponse{Group: group, Students: students, Scores: scores})
}

// myJournal отдаёт студенту только его собственные оценки.
func (a *API) myJournal(w http.ResponseWriter, r *http.Request) {
	scores, err := a.store.MyScores(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, scores)
}

type setScoreRequest struct {
	StudentID string `json:"studentId"`
	Slot      string `json:"slot"`
	Score     *int   `json:"score"` // null — снять оценку
}

func (a *API) setJournalScore(w http.ResponseWriter, r *http.Request) {
	var req setScoreRequest
	if !decode(w, r, &req) {
		return
	}
	studentID := strings.TrimSpace(req.StudentID)
	switch {
	case studentID == "":
		writeError(w, http.StatusBadRequest, "укажите студента")
		return
	case !store.ValidJournalSlot(req.Slot):
		writeError(w, http.StatusBadRequest, "неизвестная ячейка журнала")
		return
	case req.Score != nil && (*req.Score < store.MinScore || *req.Score > store.MaxScore):
		writeError(w, http.StatusBadRequest, "оценка должна быть целым числом от 0 до 100")
		return
	}
	err := a.store.SetScore(r.Context(), studentID, req.Slot, req.Score)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "студент не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
