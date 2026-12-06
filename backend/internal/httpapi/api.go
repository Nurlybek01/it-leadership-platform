// Package httpapi — HTTP-слой: маршруты, middleware и обработчики запросов.
package httpapi

import (
	"net/http"

	"backend/internal/config"
	"backend/internal/store"
)

type API struct {
	cfg   config.Config
	store *store.Store
}

// New собирает готовый http.Handler со всеми маршрутами и CORS.
func New(cfg config.Config, st *store.Store) http.Handler {
	a := &API{cfg: cfg, store: st}
	return a.cors(a.routes())
}
