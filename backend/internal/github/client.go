// Package github — клиент GitHub для платформы: вход студентов через GitHub (OAuth)
// и работа с организацией от имени GitHub App (репозитории команд, приглашения).
// Пакет не знает про HTTP-обработчики и базу данных.
package github

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultAPIURL = "https://api.github.com"
	defaultWebURL = "https://github.com"

	// Права участника репозитория команды.
	PermLeader = "maintain"
	PermMember = "push"
)

// Состояние приглашения студента в репозиторий.
const (
	StateAccepted = "accepted"
	StatePending  = "pending"
)

var ErrRepoExists = errors.New("репозиторий с таким именем уже существует")

// APIError — ответ GitHub с кодом ошибки.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("GitHub: HTTP %d: %s", e.Status, e.Message)
}

type Config struct {
	AppID        string
	PrivateKey   []byte
	Org          string
	TemplateRepo string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	APIURL       string // по умолчанию https://api.github.com
	WebURL       string // по умолчанию https://github.com
}

type Client struct {
	cfg  Config
	key  *rsa.PrivateKey
	http *http.Client

	mu        sync.Mutex
	installID int64
	token     string
	tokenExp  time.Time
}

// User — аккаунт GitHub, прошедший вход.
type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

func New(cfg Config) (*Client, error) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM(cfg.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("приватный ключ GitHub App: %w", err)
	}
	if cfg.APIURL == "" {
		cfg.APIURL = defaultAPIURL
	}
	if cfg.WebURL == "" {
		cfg.WebURL = defaultWebURL
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	cfg.WebURL = strings.TrimRight(cfg.WebURL, "/")
	return &Client{cfg: cfg, key: key, http: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *Client) Org() string          { return c.cfg.Org }
func (c *Client) TemplateRepo() string { return c.cfg.TemplateRepo }

func (c *Client) RepoURL(repo string) string {
	return c.cfg.WebURL + "/" + c.cfg.Org + "/" + repo
}

// ---------- запросы ----------

func (c *Client) do(ctx context.Context, method, rawURL, bearer string, body, out any) (int, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return 0, err
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "leadcraft-platform")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode >= 400 {
		var msg struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &msg)
		return resp.StatusCode, &APIError{Status: resp.StatusCode, Message: msg.Message}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, fmt.Errorf("разбор ответа GitHub: %w", err)
		}
	}
	return resp.StatusCode, nil
}

// app выполняет запрос к API организации с токеном установки приложения.
func (c *Client) app(ctx context.Context, method, path string, body, out any) (int, error) {
	token, err := c.installationToken(ctx)
	if err != nil {
		return 0, err
	}
	return c.do(ctx, method, c.cfg.APIURL+path, token, body, out)
}

// ---------- аутентификация приложения ----------

func (c *Client) appJWT() (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    c.cfg.AppID,
		IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)), // запас на расхождение часов
		ExpiresAt: jwt.NewNumericDate(now.Add(9 * time.Minute)),
	}).SignedString(c.key)
}

// installationToken возвращает токен установки; он живёт час и кешируется в памяти.
func (c *Client) installationToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Until(c.tokenExp) > 2*time.Minute {
		return c.token, nil
	}
	appToken, err := c.appJWT()
	if err != nil {
		return "", err
	}
	if c.installID == 0 {
		var inst struct {
			ID int64 `json:"id"`
		}
		if _, err := c.do(ctx, http.MethodGet, c.cfg.APIURL+"/orgs/"+url.PathEscape(c.cfg.Org)+"/installation", appToken, nil, &inst); err != nil {
			return "", fmt.Errorf("установка приложения в организацию %s: %w", c.cfg.Org, err)
		}
		c.installID = inst.ID
	}
	var tok struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if _, err := c.do(ctx, http.MethodPost, fmt.Sprintf("%s/app/installations/%d/access_tokens", c.cfg.APIURL, c.installID), appToken, nil, &tok); err != nil {
		c.installID = 0 // установку могли переустановить: найдём заново при следующей попытке
		return "", err
	}
	c.token, c.tokenExp = tok.Token, tok.ExpiresAt
	return c.token, nil
}

// ---------- вход через GitHub (OAuth) ----------

func (c *Client) AuthorizeURL(state string) string {
	q := url.Values{
		"client_id":    {c.cfg.ClientID},
		"redirect_uri": {c.cfg.RedirectURL},
		"state":        {state},
	}
	return c.cfg.WebURL + "/login/oauth/authorize?" + q.Encode()
}

// ExchangeCode обменивает одноразовый код на токен пользователя. Токен нужен
// только чтобы узнать, кто это; хранить его не нужно.
func (c *Client) ExchangeCode(ctx context.Context, code string) (string, error) {
	var out struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	_, err := c.do(ctx, http.MethodPost, c.cfg.WebURL+"/login/oauth/access_token", "", map[string]string{
		"client_id":     c.cfg.ClientID,
		"client_secret": c.cfg.ClientSecret,
		"code":          code,
		"redirect_uri":  c.cfg.RedirectURL,
	}, &out)
	if err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("GitHub не выдал токен: %s %s", out.Error, out.Description)
	}
	return out.AccessToken, nil
}

func (c *Client) UserFromToken(ctx context.Context, userToken string) (User, error) {
	var u User
	if _, err := c.do(ctx, http.MethodGet, c.cfg.APIURL+"/user", userToken, nil, &u); err != nil {
		return User{}, err
	}
	if u.ID == 0 || u.Login == "" {
		return User{}, errors.New("GitHub вернул пустого пользователя")
	}
	return u, nil
}

// ---------- репозитории команд ----------

// CreateRepoFromTemplate создаёт публичный репозиторий в организации из шаблона курса.
func (c *Client) CreateRepoFromTemplate(ctx context.Context, name, description string) error {
	_, err := c.app(ctx, http.MethodPost,
		"/repos/"+url.PathEscape(c.cfg.Org)+"/"+url.PathEscape(c.cfg.TemplateRepo)+"/generate",
		map[string]any{
			"owner":       c.cfg.Org,
			"name":        name,
			"description": description,
			"private":     false,
		}, nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnprocessableEntity &&
		strings.Contains(strings.ToLower(apiErr.Message), "already exists") {
		return ErrRepoExists
	}
	return err
}

// Invite выдаёт студенту доступ к репозиторию (внешний участник). Если студент ещё
// не принял приглашение, права в приглашении обновляются. Вызов идемпотентен.
func (c *Client) Invite(ctx context.Context, repo, login, permission string) error {
	_, err := c.app(ctx, http.MethodPut,
		"/repos/"+url.PathEscape(c.cfg.Org)+"/"+url.PathEscape(repo)+"/collaborators/"+url.PathEscape(login),
		map[string]string{"permission": permission}, nil)
	return err
}

// ErrNoReadme — в корне репозитория нет README.
var ErrNoReadme = errors.New("в корне репозитория нет README")

// Readme возвращает текст README из корня репозитория (README, README.md и т.п.).
// README из подпапок (docs/, .github/) не считается.
func (c *Client) Readme(ctx context.Context, repo string) (name, content string, err error) {
	var out struct {
		Name     string `json:"name"`
		Path     string `json:"path"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	_, err = c.app(ctx, http.MethodGet,
		"/repos/"+url.PathEscape(c.cfg.Org)+"/"+url.PathEscape(repo)+"/readme", nil, &out)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		return "", "", ErrNoReadme
	}
	if err != nil {
		return "", "", err
	}
	if strings.Contains(out.Path, "/") {
		return "", "", ErrNoReadme
	}
	if out.Encoding != "base64" {
		return "", "", fmt.Errorf("неожиданная кодировка README: %q", out.Encoding)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(out.Content, "\n", ""))
	if err != nil {
		return "", "", fmt.Errorf("разбор README: %w", err)
	}
	return out.Name, string(raw), nil
}

// CollaboratorStates возвращает логин (в нижнем регистре) → accepted | pending.
func (c *Client) CollaboratorStates(ctx context.Context, repo string) (map[string]string, error) {
	base := "/repos/" + url.PathEscape(c.cfg.Org) + "/" + url.PathEscape(repo)
	var accepted []struct {
		Login string `json:"login"`
	}
	if _, err := c.app(ctx, http.MethodGet, base+"/collaborators?affiliation=direct&per_page=100", nil, &accepted); err != nil {
		return nil, err
	}
	var pending []struct {
		Invitee struct {
			Login string `json:"login"`
		} `json:"invitee"`
	}
	if _, err := c.app(ctx, http.MethodGet, base+"/invitations?per_page=100", nil, &pending); err != nil {
		return nil, err
	}
	states := make(map[string]string, len(accepted)+len(pending))
	for _, p := range pending {
		states[strings.ToLower(p.Invitee.Login)] = StatePending
	}
	for _, a := range accepted {
		states[strings.ToLower(a.Login)] = StateAccepted
	}
	return states, nil
}
