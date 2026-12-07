package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"backend/internal/config"
	"backend/internal/httpapi"
	"backend/internal/store"
)

func main() {
	// Локальный запуск из каталога backend: настройки лежат в едином корневом .env
	// проекта. В Docker переменные приходят из окружения (docker-compose читает тот же файл).
	_ = godotenv.Load("../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatal("каталог загрузок: ", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("база данных: ", err)
	}
	defer st.Close()

	handler, err := httpapi.New(cfg, st)
	if err != nil {
		log.Fatal("api: ", err)
	}
	if cfg.GeminiAPIKey != "" {
		log.Println("ИИ-помощник включён (Gemini)")
	}
	if cfg.GitHub.Enabled() {
		log.Println("интеграция GitHub включена, организация:", cfg.GitHub.Org)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Println("сервер запущен на :" + cfg.Port)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
