package httpapi

import (
	"errors"
	"net/http"

	"backend/internal/store"
)

func (a *API) myAchievements(w http.ResponseWriter, r *http.Request) {
	userID := userFromContext(r.Context()).ID
	if err := a.store.SyncProfileAchievement(r.Context(), userID); err != nil {
		serverError(w, err)
		return
	}
	ids, err := a.store.AchievementsForUser(r.Context(), userID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"earnedIds": ids})
}

func (a *API) recordModuleView(w http.ResponseWriter, r *http.Request) {
	err := a.store.RecordModuleView(
		r.Context(),
		userFromContext(r.Context()).ID,
		r.PathValue("id"),
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "лекция не найдена")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) recordVideoCompletion(w http.ResponseWriter, r *http.Request) {
	err := a.store.RecordVideoCompletion(
		r.Context(),
		userFromContext(r.Context()).ID,
		r.PathValue("id"),
		r.PathValue("aid"),
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "видео не найдено")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) recordTaskStart(w http.ResponseWriter, r *http.Request) {
	err := a.store.RecordTaskStart(
		r.Context(),
		userFromContext(r.Context()).ID,
		r.PathValue("id"),
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "задание не найдено")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
