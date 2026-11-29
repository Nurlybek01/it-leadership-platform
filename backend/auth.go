package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	tokenTTL      = 24 * time.Hour
	teacherDomain = "@teachers.tou.edu.kz"
)

// roleForEmail: роль определяется только по домену почты, чтобы
// нельзя было самостоятельно зарегистрироваться преподавателем.
func roleForEmail(email string) Role {
	if strings.HasSuffix(strings.ToLower(email), teacherDomain) {
		return RoleTeacher
	}
	return RoleStudent
}

func hashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}

// Хеш для выравнивания времени ответа, когда пользователь не найден.
var dummyHash, _ = hashPassword("dummy-password")

func checkPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

type claims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

func issueToken(secret []byte, u User) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
	}).SignedString(secret)
}

func parseToken(secret []byte, raw string) (*claims, error) {
	c := &claims{}
	t, err := jwt.ParseWithClaims(raw, c, func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !t.Valid || c.Subject == "" {
		return nil, errors.New("невалидный токен")
	}
	return c, nil
}

type ctxKey struct{}

func userFromContext(ctx context.Context) User { u, _ := ctx.Value(ctxKey{}).(User); return u }

// requireAuth проверяет Bearer-токен и кладёт актуального пользователя из БД в контекст.
func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, http.StatusUnauthorized, "требуется авторизация")
			return
		}
		c, err := parseToken(a.cfg.JWTSecret, raw)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "невалидный или просроченный токен")
			return
		}
		u, err := a.store.UserByID(r.Context(), c.Subject)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "пользователь не найден")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

// requireRole должен идти после requireAuth.
func requireRole(role Role, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userFromContext(r.Context()).Role != role {
			writeError(w, http.StatusForbidden, "недостаточно прав")
			return
		}
		next.ServeHTTP(w, r)
	})
}
