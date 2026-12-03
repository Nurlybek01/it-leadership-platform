package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type API struct {
	cfg   Config
	store *Store
}

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.Handle("GET /api/me", a.requireAuth(http.HandlerFunc(a.me)))
	mux.Handle("GET /api/students", a.requireAuth(requireRole(RoleTeacher, http.HandlerFunc(a.listStudents))))
	teacher := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(RoleTeacher, h)) }
	mux.Handle("GET /api/teacher/study-groups", teacher(a.listTeacherStudyGroups))
	mux.Handle("POST /api/teacher/study-groups", teacher(a.createStudyGroup))
	mux.Handle("PUT /api/teacher/study-groups/{id}", teacher(a.updateStudyGroup))
	mux.Handle("DELETE /api/teacher/study-groups/{id}", teacher(a.deleteStudyGroup))
	mux.Handle("GET /api/teacher/teams", teacher(a.listTeacherTeams))
	mux.Handle("GET /api/teacher/groups", teacher(a.listTeacherStudyGroups))
	mux.Handle("POST /api/teacher/groups", teacher(a.createStudyGroup))
	mux.Handle("PUT /api/teacher/groups/{id}", teacher(a.updateStudyGroup))
	mux.Handle("DELETE /api/teacher/groups/{id}", teacher(a.deleteStudyGroup))
	mux.Handle("GET /api/chat/messages", a.requireAuth(http.HandlerFunc(a.listChatMessages)))
	mux.Handle("POST /api/chat/messages", a.requireAuth(http.HandlerFunc(a.createChatMessage)))
	mux.Handle("GET /api/chat/unread", a.requireAuth(http.HandlerFunc(a.listUnreadChatMessages)))
	student := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(RoleStudent, h)) }
	mux.Handle("PUT /api/me/profile", student(a.updateProfile))
	mux.Handle("GET /api/students/lookup", student(a.lookupStudent))
	mux.Handle("GET /api/teams", student(a.listTeams))
	mux.Handle("POST /api/teams", student(a.createTeam))
	mux.Handle("PUT /api/teams/{id}/leader", student(a.setTeamLeader))
	mux.Handle("GET /api/groups", student(a.listTeams))
	mux.Handle("POST /api/groups", student(a.createTeam))
	a.registerModuleRoutes(mux)
	a.registerTaskRoutes(mux)
	return a.cors(mux)
}

type authRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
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
	case len(req.Password) < 6 || len(req.Password) > 72: // 72 — предел bcrypt
		writeError(w, http.StatusBadRequest, "пароль должен быть от 6 до 72 символов")
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		serverError(w, err)
		return
	}
	u, err := a.store.CreateUser(r.Context(), req.Name, email, hash, roleForEmail(email))
	if errors.Is(err, ErrEmailTaken) {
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
	if err != nil && !errors.Is(err, ErrNotFound) {
		serverError(w, err)
		return
	}
	hash := dummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	// bcrypt выполняется всегда, чтобы нельзя было определить существование email по времени ответа
	if !checkPassword(hash, req.Password) || err != nil {
		writeError(w, http.StatusUnauthorized, "неверный email или пароль")
		return
	}
	a.respondWithToken(w, http.StatusOK, u)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userFromContext(r.Context()))
}

func (a *API) listStudents(w http.ResponseWriter, r *http.Request) {
	students, err := a.store.ListStudents(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, students)
}

func (a *API) respondWithToken(w http.ResponseWriter, status int, u User) {
	token, err := issueToken(a.cfg.JWTSecret, u)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, status, authResponse{Token: token, User: u})
}

func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		for _, o := range a.cfg.CORSOrigins {
			if o == origin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				break
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func normalizeEmail(s string) (string, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(s))
	if err != nil || addr.Name != "" {
		return "", errors.New("bad email")
	}
	return strings.ToLower(addr.Address), nil
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Println("internal error:", err)
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}
