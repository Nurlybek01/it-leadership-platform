package github

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRepoName(t *testing.T) {
	const id = "3f9a1c22-0000-4000-8000-000000000000"
	cases := map[string]string{
		"Вектор":                "vektor-3f9a1c",
		"Команда Проекта №1":    "komanda-proekta-1-3f9a1c",
		"  Hello,   World!  ":   "hello-world-3f9a1c",
		"Щука/Ёж":               "schuka-ezh-3f9a1c",
		"Қазақ ұлт":             "kazak-ult-3f9a1c",
		"!!!":                   "team-3f9a1c",
		"":                      "team-3f9a1c",
		"a_b.c":                 "a-b-c-3f9a1c",
		strings.Repeat("я", 60): strings.Repeat("ya", 20) + "-3f9a1c",
	}
	for in, want := range cases {
		if got := RepoName(in, id); got != want {
			t.Errorf("RepoName(%q) = %q, ожидалось %q", in, got, want)
		}
	}
	if a, b := RepoName("Вектор", "aaaaaa11-0000"), RepoName("Вектор", "bbbbbb22-0000"); a == b {
		t.Errorf("одинаковые названия с разными id дали одно имя: %q", a)
	}
}

func newTestClient(t *testing.T, handler http.Handler) (*Client, *rsa.PublicKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := New(Config{
		AppID:        "12345",
		PrivateKey:   pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		Org:          "acme",
		TemplateRepo: "course-template",
		ClientID:     "cid",
		ClientSecret: "secret",
		RedirectURL:  "http://localhost:8080/api/github/callback",
		APIURL:       srv.URL,
		WebURL:       srv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, &key.PublicKey
}

func TestInstallationTokenAndRepoCalls(t *testing.T) {
	var tokenCalls atomic.Int32
	var pub *rsa.PublicKey
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orgs/acme/installation", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		claims := jwt.RegisteredClaims{}
		_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return pub, nil },
			jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer("12345"))
		if err != nil {
			http.Error(w, `{"message":"bad jwt"}`, http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 77})
	})
	mux.HandleFunc("POST /app/installations/77/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		tokenCalls.Add(1)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "inst-token", "expires_at": time.Now().Add(time.Hour)})
	})
	requireToken := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "Bearer inst-token" {
			http.Error(w, `{"message":"no token"}`, http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("POST /repos/acme/course-template/generate", func(w http.ResponseWriter, r *http.Request) {
		if !requireToken(w, r) {
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["private"] != false || body["owner"] != "acme" {
			t.Errorf("тело generate: %v", body)
		}
		if body["name"] == "dup" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Could not clone: Name already exists on this account"}`))
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("PUT /repos/acme/team-1/collaborators/{login}", func(w http.ResponseWriter, r *http.Request) {
		if !requireToken(w, r) {
			return
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.PathValue("login") != "ann" || body["permission"] != "maintain" {
			t.Errorf("приглашение: %s %v", r.PathValue("login"), body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("GET /repos/acme/team-1/collaborators", func(w http.ResponseWriter, r *http.Request) {
		if !requireToken(w, r) || r.URL.Query().Get("affiliation") != "direct" {
			t.Errorf("collaborators: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`[{"login":"Ann"}]`))
	})
	mux.HandleFunc("GET /repos/acme/team-1/invitations", func(w http.ResponseWriter, r *http.Request) {
		if !requireToken(w, r) {
			return
		}
		_, _ = w.Write([]byte(`[{"invitee":{"login":"Bob"}},{"invitee":{"login":"ann"}}]`))
	})

	var c *Client
	c, pub = newTestClient(t, mux)
	ctx := context.Background()

	if err := c.CreateRepoFromTemplate(ctx, "team-1", "описание"); err != nil {
		t.Fatalf("создание репозитория: %v", err)
	}
	if err := c.CreateRepoFromTemplate(ctx, "dup", ""); !errors.Is(err, ErrRepoExists) {
		t.Errorf("повторное имя: %v, ожидалось ErrRepoExists", err)
	}
	if err := c.Invite(ctx, "team-1", "ann", PermLeader); err != nil {
		t.Fatalf("приглашение: %v", err)
	}
	states, err := c.CollaboratorStates(ctx, "team-1")
	if err != nil {
		t.Fatal(err)
	}
	// ann есть и в принявших, и в приглашённых: принятие важнее; логины в нижнем регистре
	if states["ann"] != StateAccepted || states["bob"] != StatePending || len(states) != 2 {
		t.Errorf("статусы: %v", states)
	}
	if n := tokenCalls.Load(); n != 1 {
		t.Errorf("токен установки запрошен %d раз, ожидался 1 (кеш)", n)
	}
}

func TestOAuth(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["client_id"] != "cid" || body["client_secret"] != "secret" || body["redirect_uri"] == "" {
			t.Errorf("обмен кода: %v", body)
		}
		if body["code"] == "bad" {
			_, _ = w.Write([]byte(`{"error":"bad_verification_code","error_description":"код устарел"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"user-token"}`))
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer user-token" {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":4242,"login":"ann"}`))
	})
	c, _ := newTestClient(t, mux)
	ctx := context.Background()

	u, err := url.Parse(c.AuthorizeURL("st ate"))
	if err != nil || u.Path != "/login/oauth/authorize" || u.Query().Get("state") != "st ate" ||
		u.Query().Get("client_id") != "cid" || u.Query().Get("redirect_uri") != "http://localhost:8080/api/github/callback" {
		t.Errorf("адрес входа: %v %v", u, err)
	}
	token, err := c.ExchangeCode(ctx, "good")
	if err != nil || token != "user-token" {
		t.Fatalf("обмен кода: %q %v", token, err)
	}
	if _, err := c.ExchangeCode(ctx, "bad"); err == nil {
		t.Error("плохой код должен дать ошибку")
	}
	user, err := c.UserFromToken(ctx, token)
	if err != nil || user.ID != 4242 || user.Login != "ann" {
		t.Errorf("пользователь: %+v %v", user, err)
	}
	if _, err := c.UserFromToken(ctx, "nope"); err == nil {
		t.Error("чужой токен должен дать ошибку")
	}
}

func TestNewRejectsBadKey(t *testing.T) {
	if _, err := New(Config{AppID: "1", PrivateKey: []byte("not a key")}); err == nil {
		t.Error("мусор вместо ключа должен дать ошибку")
	}
}
