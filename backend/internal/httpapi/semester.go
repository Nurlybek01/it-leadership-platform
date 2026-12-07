package httpapi

import (
	"net/http"
	"strings"
	"time"

	"backend/internal/store"
)

// semesterResponse описывает текущую учебную неделю.
// Status: "unset" — дата не задана, "upcoming" — семестр не начался,
// "active" — идёт неделя Week (1…15), "finished" — все 15 недель прошли.
type semesterResponse struct {
	Status     string `json:"status"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate,omitempty"` // последний день 15-й недели
	Week       int    `json:"week"`
	TotalWeeks int    `json:"totalWeeks"`
	WeekStart  string `json:"weekStart,omitempty"`
	WeekEnd    string `json:"weekEnd,omitempty"`
	StartsIn   int    `json:"startsInDays,omitempty"`
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// semesterEnd — последний день последней (15-й) учебной недели.
func semesterEnd(start time.Time) time.Time {
	return start.AddDate(0, 0, store.SemesterWeeks*7-1)
}

func buildSemester(start time.Time, ok bool, now time.Time) semesterResponse {
	res := semesterResponse{Status: "unset", TotalWeeks: store.SemesterWeeks}
	if !ok {
		return res
	}
	res.StartDate = start.Format(store.DateLayout)
	res.EndDate = semesterEnd(start).Format(store.DateLayout)
	// Разница в календарных днях, а не в часах: переход на летнее время не сдвигает неделю.
	today := midnight(now)
	days := int(today.Sub(start).Hours()/24 + 0.5)
	if today.Before(start) {
		res.Status = "upcoming"
		res.StartsIn = -days
		return res
	}
	week := days/7 + 1
	if week > store.SemesterWeeks {
		res.Status = "finished"
		return res
	}
	weekStart := start.AddDate(0, 0, (week-1)*7)
	res.Status = "active"
	res.Week = week
	res.WeekStart = weekStart.Format(store.DateLayout)
	res.WeekEnd = weekStart.AddDate(0, 0, 6).Format(store.DateLayout)
	return res
}

func (a *API) getSemester(w http.ResponseWriter, r *http.Request) {
	start, ok, err := a.store.SemesterStart(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, buildSemester(start, ok, time.Now()))
}

type semesterRequest struct {
	StartDate string `json:"startDate"` // YYYY-MM-DD; пусто — сбросить
}

func (a *API) setSemester(w http.ResponseWriter, r *http.Request) {
	var req semesterRequest
	if !decode(w, r, &req) {
		return
	}
	var start time.Time
	if raw := strings.TrimSpace(req.StartDate); raw != "" {
		parsed, err := time.ParseInLocation(store.DateLayout, raw, time.Local)
		if err != nil {
			writeError(w, http.StatusBadRequest, "дата начала должна быть в формате ГГГГ-ММ-ДД")
			return
		}
		start = parsed
	}
	if err := a.store.SetSemesterStart(r.Context(), start); err != nil {
		serverError(w, err)
		return
	}
	a.getSemester(w, r)
}
