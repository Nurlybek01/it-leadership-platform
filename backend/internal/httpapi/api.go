// Package httpapi — HTTP-слой: маршруты, middleware и обработчики запросов.
package httpapi

import (
	"net/http"

	"backend/internal/config"
	"backend/internal/github"
	"backend/internal/store"
)

type API struct {
	cfg   config.Config
	store *store.Store
	gh    *github.Client // nil, если интеграция с GitHub не настроена
}

// New собирает готовый http.Handler со всеми маршрутами и CORS.
func New(cfg config.Config, st *store.Store) (http.Handler, error) {
	a := &API{cfg: cfg, store: st}
	if cfg.GitHub.Enabled() {
		gh, err := github.New(github.Config(cfg.GitHub))
		if err != nil {
			return nil, err
		}
		a.gh = gh
	}
	return a.cors(a.routes()), nil
}
