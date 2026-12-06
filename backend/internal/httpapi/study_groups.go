package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

var (
	errDuplicateStudentIDs = errors.New("список студентов содержит пустые или повторяющиеся идентификаторы")
	errInvalidStudentIDs   = errors.New("один или несколько выбранных аккаунтов не являются студентами")
)

func (a *API) listTeacherStudyGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.StudyGroupsForTeacher(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type studyGroupRequest struct {
	Name       string   `json:"name"`
	StudentIDs []string `json:"studentIds"`
}

func (a *API) createStudyGroup(w http.ResponseWriter, r *http.Request) {
	var req studyGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название учебной группы должно содержать от 1 до 80 символов")
		return
	}

	studentIDs, err := a.resolveStudyGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeStudyGroupStudentError(w, err)
		return
	}

	id, err := a.store.CreateStudyGroup(
		r.Context(), name, userFromContext(r.Context()).ID, studentIDs,
	)
	if errors.Is(err, store.ErrStudentAlreadyGrouped) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) updateStudyGroup(w http.ResponseWriter, r *http.Request) {
	var req studyGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название учебной группы должно содержать от 1 до 80 символов")
		return
	}
	studentIDs, err := a.resolveStudyGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeStudyGroupStudentError(w, err)
		return
	}
	err = a.store.UpdateStudyGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
		name,
		studentIDs,
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "учебная группа не найдена")
		return
	}
	if errors.Is(err, store.ErrStudentAlreadyGrouped) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": r.PathValue("id")})
}

func (a *API) deleteStudyGroup(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteStudyGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "учебная группа не найдена")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) resolveStudyGroupStudents(r *http.Request, input []string) ([]string, error) {
	seen := make(map[string]bool, len(input))
	ids := make([]string, 0, len(input))
	for _, id := range input {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			return nil, errDuplicateStudentIDs
		}
		seen[id] = true
		ids = append(ids, id)
	}
	students, err := a.store.StudentsByIDs(r.Context(), ids)
	if err != nil {
		return nil, err
	}
	if len(students) != len(ids) {
		return nil, errInvalidStudentIDs
	}
	resolvedIDs := make([]string, 0, len(students))
	for _, student := range students {
		resolvedIDs = append(resolvedIDs, student.ID)
	}
	return resolvedIDs, nil
}

func writeStudyGroupStudentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errDuplicateStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errInvalidStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		serverError(w, err)
	}
}
