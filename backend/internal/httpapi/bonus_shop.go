package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"backend/internal/store"
)

type createBonusRequest struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Amount int    `json:"amount"`
}

func (a *API) myBonusShop(w http.ResponseWriter, r *http.Request) {
	shop, err := a.store.BonusShopForUser(
		r.Context(),
		userFromContext(r.Context()).ID,
	)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, shop)
}

func (a *API) createMyBonusRequest(w http.ResponseWriter, r *http.Request) {
	var req createBonusRequest
	if !decode(w, r, &req) {
		return
	}
	req.Target = strings.TrimSpace(req.Target)
	if utf8.RuneCountInString(req.Target) > 250 {
		writeError(w, http.StatusBadRequest, "описание не должно быть длиннее 250 символов")
		return
	}

	created, err := a.store.CreateBonusRequest(
		r.Context(),
		userFromContext(r.Context()).ID,
		req.Kind,
		req.Target,
		req.Amount,
	)
	switch {
	case errors.Is(err, store.ErrInvalidBonusRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrInsufficientBonusPoints):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrScoreBonusLimit):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "студент не найден")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusCreated, created)
	}
}

func (a *API) teacherBonusRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := a.store.BonusRequestsForTeacher(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, requests)
}

type reviewBonusRequest struct {
	Decision   string `json:"decision"`
	ReviewNote string `json:"reviewNote"`
}

func (a *API) reviewTeacherBonusRequest(w http.ResponseWriter, r *http.Request) {
	var req reviewBonusRequest
	if !decode(w, r, &req) {
		return
	}
	if utf8.RuneCountInString(req.ReviewNote) > 500 {
		writeError(w, http.StatusBadRequest, "комментарий не должен быть длиннее 500 символов")
		return
	}

	err := a.store.ReviewBonusRequest(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
		req.Decision,
		req.ReviewNote,
	)
	switch {
	case errors.Is(err, store.ErrInvalidBonusRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "заявка не найдена")
	case errors.Is(err, store.ErrBonusRequestReviewed):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrScoreBonusLimit):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		serverError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
