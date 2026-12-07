// Package ai — клиент Google Gemini API (REST). Ключ передаётся заголовком и нигде не логируется.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultModel   = "gemini-2.5-flash"
	defaultBaseURL = "https://generativelanguage.googleapis.com"
	maxResponse    = 4 << 20
)

var (
	// ErrRateLimited — исчерпана квота бесплатного тарифа или слишком частые запросы.
	ErrRateLimited = errors.New("лимит запросов к ИИ исчерпан, попробуйте позже")
	// ErrOverloaded — модель Google перегружена (HTTP 500/502/503/504), обычно временно.
	ErrOverloaded = errors.New("модель ИИ сейчас перегружена, попробуйте через минуту")
	// ErrBlocked — модель отказалась отвечать (фильтры безопасности).
	ErrBlocked = errors.New("ИИ отказался отвечать на этот запрос, переформулируйте тему")
	// ErrBadResponse — ответ модели пуст, оборван или не соответствует схеме.
	ErrBadResponse = errors.New("ИИ вернул некорректный ответ, попробуйте ещё раз")
)

type Client struct {
	apiKey   string
	model    string
	fallback string // запасная модель на случай перегрузки основной; пусто — без запасной
	baseURL  string
	http     *http.Client
	backoff  time.Duration
}

// New создаёт клиента. Пустой ключ — ошибка: вызывающий сам решает, включать ли ИИ-модуль.
func New(apiKey, model, fallback string) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("пустой ключ Gemini")
	}
	if model == "" {
		model = DefaultModel
	}
	return &Client{
		apiKey:   strings.TrimSpace(apiKey),
		model:    model,
		fallback: fallback,
		baseURL:  defaultBaseURL,
		http:     &http.Client{Timeout: 90 * time.Second},
		backoff:  2 * time.Second,
	}, nil
}

// SetBaseURL подменяет адрес API (тесты).
func (c *Client) SetBaseURL(u string) { c.baseURL = strings.TrimRight(u, "/") }

type part struct {
	Text string `json:"text"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type request struct {
	SystemInstruction content          `json:"systemInstruction"`
	Contents          []content        `json:"contents"`
	GenerationConfig  generationConfig `json:"generationConfig"`
}

type generationConfig struct {
	ResponseMimeType string         `json:"responseMimeType"`
	ResponseSchema   map[string]any `json:"responseSchema"`
	Temperature      float64        `json:"temperature"`
	MaxOutputTokens  int            `json:"maxOutputTokens"`
}

type response struct {
	Candidates []struct {
		Content      content `json:"content"`
		FinishReason string  `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

const attemptsPerModel = 2

// GenerateJSON отправляет системный промпт и запрос, требуя ответ в JSON по схеме,
// и раскладывает ответ в out. При перегрузке модели повторяет запрос, затем пробует запасную.
func (c *Client) GenerateJSON(ctx context.Context, system, user string, schema map[string]any, out any) error {
	models := []string{c.model}
	if c.fallback != "" && c.fallback != c.model {
		models = append(models, c.fallback)
	}
	var err error
	for _, model := range models {
		for attempt := 0; attempt < attemptsPerModel; attempt++ {
			if attempt > 0 {
				select {
				case <-time.After(c.backoff):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			err = c.generate(ctx, model, system, user, schema, out)
			if !errors.Is(err, ErrOverloaded) {
				return err
			}
		}
	}
	return err
}

func (c *Client) generate(ctx context.Context, model, system, user string, schema map[string]any, out any) error {
	body, err := json.Marshal(request{
		SystemInstruction: content{Parts: []part{{Text: system}}},
		Contents:          []content{{Role: "user", Parts: []part{{Text: user}}}},
		GenerationConfig: generationConfig{
			ResponseMimeType: "application/json",
			ResponseSchema:   schema,
			Temperature:      0.7,
			MaxOutputTokens:  8192,
		},
	})
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("gemini: запрос не выполнен: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	if err != nil {
		return fmt.Errorf("gemini: чтение ответа: %w", err)
	}

	var parsed response
	_ = json.Unmarshal(raw, &parsed)
	if res.StatusCode == http.StatusTooManyRequests {
		return ErrRateLimited
	}
	switch res.StatusCode {
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return fmt.Errorf("%w (%s, HTTP %d)", ErrOverloaded, model, res.StatusCode)
	}
	if res.StatusCode != http.StatusOK {
		msg := ""
		if parsed.Error != nil {
			msg = parsed.Error.Status + ": " + parsed.Error.Message
		}
		return fmt.Errorf("gemini: HTTP %d %s", res.StatusCode, msg)
	}
	if parsed.PromptFeedback.BlockReason != "" {
		return ErrBlocked
	}
	if len(parsed.Candidates) == 0 {
		return ErrBadResponse
	}
	cand := parsed.Candidates[0]
	switch cand.FinishReason {
	case "SAFETY", "PROHIBITED_CONTENT", "BLOCKLIST", "SPII", "RECITATION":
		return ErrBlocked
	case "MAX_TOKENS":
		return ErrBadResponse // текст оборван, JSON невалиден
	}
	var text strings.Builder
	for _, p := range cand.Content.Parts {
		text.WriteString(p.Text)
	}
	if err := json.Unmarshal([]byte(text.String()), out); err != nil {
		return ErrBadResponse
	}
	return nil
}
