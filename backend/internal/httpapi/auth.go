package httpapi

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"backend/internal/auth"
	"backend/internal/store"
)

const teacherDomain = "@teachers.tou.edu.kz"

// roleForEmail: роль определяется только по домену почты, чтобы
// нельзя было самостоятельно зарегистрироваться преподавателем.
func roleForEmail(email string) store.Role {
	if strings.HasSuffix(strings.ToLower(email), teacherDomain) {
		return store.RoleTeacher
	}
	return store.RoleStudent
}

type authRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string     `json:"token"`
	User  store.User `json:"user"`
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if !decode(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	email, err := normalizeEmail(req.Email)
	switch {
	case err != nil:
		writeError(w, http.StatusBadRequest, "некорректный email")
		return
	case req.Name == "" || utf8.RuneCountInString(req.Name) > 100:
		writeError(w, http.StatusBadRequest, "имя должно быть от 1 до 100 символов")
		return
	case len(req.Password) < 6 || len(req.Password) > auth.MaxPasswordLen:
		writeError(w, http.StatusBadRequest, "пароль должен быть от 6 до 72 символов")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		serverError(w, err)
		return
	}
	u, err := a.store.CreateUser(r.Context(), req.Name, email, hash, roleForEmail(email))
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	a.respondWithToken(w, http.StatusCreated, u)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if !decode(w, r, &req) {
		return
	}
	u, err := a.store.UserByEmail(r.Context(), strings.TrimSpace(req.Email))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		serverError(w, err)
		return
	}
	hash := auth.DummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	// bcrypt выполняется всегда, чтобы нельзя было определить существование email по времени ответа
	if !auth.CheckPassword(hash, req.Password) || err != nil {
		writeError(w, http.StatusUnauthorized, "неверный email или пароль")
		return
	}
	a.respondWithToken(w, http.StatusOK, u)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userFromContext(r.Context()))
}

func (a *API) respondWithToken(w http.ResponseWriter, status int, u store.User) {
	token, err := auth.IssueToken(a.cfg.JWTSecret, u.ID, string(u.Role))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, status, authResponse{Token: token, User: u})
}

func normalizeEmail(s string) (string, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(s))
	if err != nil || addr.Name != "" {
		return "", errors.New("bad email")
	}
	return strings.ToLower(addr.Address), nil
}
