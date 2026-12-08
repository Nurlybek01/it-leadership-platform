// Package httpapi — HTTP-слой: маршруты, middleware и обработчики запросов.
package httpapi

import (
	"net/http"
	"sync"
	"time"

	"backend/internal/ai"
	"backend/internal/config"
	"backend/internal/github"
	"backend/internal/store"
)

type API struct {
	cfg   config.Config
	store *store.Store
	gh    *github.Client // nil, если интеграция с GitHub не настроена
	ai    *ai.Client     // nil, если не задан GEMINI_API_KEY

	aiMu   sync.Mutex
	aiLast map[string]time.Time // преподаватель → время последнего запроса к ИИ
}

// New собирает готовый http.Handler со всеми маршрутами и CORS.
func New(cfg config.Config, st *store.Store) (http.Handler, error) {
	a := &API{cfg: cfg, store: st, aiLast: map[string]time.Time{}}
	if cfg.GeminiAPIKey != "" {
		client, err := ai.New(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.GeminiFallback)
		if err != nil {
			return nil, err
		}
		a.ai = client
	}
	if cfg.GitHub.Enabled() {
		gh, err := github.New(github.Config(cfg.GitHub))
		if err != nil {
			return nil, err
		}
		a.gh = gh
	}
	return a.cors(a.routes()), nil
}
