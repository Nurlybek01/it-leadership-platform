package httpapi

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"

	"backend/internal/auth"
	"backend/internal/store"
)

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func validPasswordLen(p string) bool { return len(p) >= 6 && len(p) <= auth.MaxPasswordLen }

// changePassword — смена пароля самим пользователем с подтверждением текущего.
func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req changePasswordRequest
	if !decode(w, r, &req) {
		return
	}
	switch {
	case !auth.CheckPassword(me.PasswordHash, req.CurrentPassword):
		writeError(w, http.StatusBadRequest, "текущий пароль указан неверно")
		return
	case !validPasswordLen(req.NewPassword):
		writeError(w, http.StatusBadRequest, "новый пароль должен быть от 6 до 72 символов")
		return
	case req.NewPassword == req.CurrentPassword:
		writeError(w, http.StatusBadRequest, "новый пароль совпадает с текущим")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := a.store.SetPassword(r.Context(), me.ID, hash); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Без похожих символов (0/O, 1/l/I), чтобы временный пароль легко продиктовать.
const tempPasswordAlphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randomPassword(n int) (string, error) {
	out := make([]byte, n)
	max := big.NewInt(int64(len(tempPasswordAlphabet)))
	for i := range out {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = tempPasswordAlphabet[idx.Int64()]
	}
	return string(out), nil
}

// resetStudentPassword — преподаватель задаёт студенту временный пароль (почты для
// восстановления нет). Пароль показывается один раз; студент меняет его в профиле.
func (a *API) resetStudentPassword(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ok, err := a.store.IsStudent(r.Context(), id)
	if err != nil {
		serverError(w, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "студент не найден")
		return
	}
	pass, err := randomPassword(10)
	if err != nil {
		serverError(w, err)
		return
	}
	hash, err := auth.HashPassword(pass)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := a.store.SetPassword(r.Context(), id, hash); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "студент не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"password": pass})
}
