// Package config загружает настройки сервера из переменных окружения.
package config

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   []byte
	CORSOrigins []string
	UploadDir   string
	AppURL      string // адрес фронтенда: сюда возвращаем пользователя после входа через GitHub
	GitHub      GitHub

	// ИИ-помощник преподавателя (Google Gemini). Пустой ключ — модуль выключен.
	GeminiAPIKey string
	GeminiModel  string
	// Запасная модель при перегрузке основной; пусто — gemini-2.5-flash.
	GeminiFallback string

	// Секрет webhook GitHub App (GITHUB_WEBHOOK_SECRET). Пуст — приём webhook выключен,
	// коммиты синхронизируются только вручную.
	GitHubWebhookSecret []byte
}

// GitHub — настройки интеграции. Если ничего не задано, интеграция выключена.
type GitHub struct {
	AppID        string
	PrivateKey   []byte
	Org          string
	TemplateRepo string
	ClientID     string
	ClientSecret string
	RedirectURL  string // адрес /api/github/callback, как он указан в настройках приложения
	APIURL       string // только для тестов и GitHub Enterprise
	WebURL       string
}

func (g GitHub) Enabled() bool { return g.AppID != "" }

func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		UploadDir:   getenv("UPLOAD_DIR", "./uploads"),
		AppURL:      strings.TrimRight(getenv("APP_URL", "http://localhost:3000"), "/"),
	}
	for _, o := range strings.Split(getenv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, o)
		}
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL не задан")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, fmt.Errorf("JWT_SECRET должен быть не короче 32 символов")
	}
	cfg.GitHubWebhookSecret = []byte(os.Getenv("GITHUB_WEBHOOK_SECRET"))
	cfg.GeminiAPIKey = strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	cfg.GeminiModel = strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	cfg.GeminiFallback = getenv("GEMINI_FALLBACK_MODEL", "gemini-2.5-flash")
	gh, err := loadGitHub(cfg.Port)
	if err != nil {
		return cfg, err
	}
	cfg.GitHub = gh
	return cfg, nil
}

// loadGitHub читает GITHUB_*. Либо задано всё необходимое, либо ничего:
// наполовину настроенная интеграция — это ошибка, а не молчаливое отключение.
func loadGitHub(port string) (GitHub, error) {
	g := GitHub{
		AppID:        os.Getenv("GITHUB_APP_ID"),
		Org:          os.Getenv("GITHUB_ORG"),
		TemplateRepo: os.Getenv("GITHUB_TEMPLATE_REPO"),
		ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		RedirectURL:  getenv("GITHUB_REDIRECT_URL", "http://localhost:"+port+"/api/github/callback"),
		APIURL:       os.Getenv("GITHUB_API_URL"),
		WebURL:       os.Getenv("GITHUB_WEB_URL"),
	}
	// Ключ: либо PEM в переменной (в Docker; переводы строк можно писать как \n),
	// либо путь к файлу.
	if pem := os.Getenv("GITHUB_APP_PRIVATE_KEY"); pem != "" {
		g.PrivateKey = []byte(strings.ReplaceAll(pem, `\n`, "\n"))
	} else if path := os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH"); path != "" {
		key, err := os.ReadFile(path)
		if err != nil {
			return g, fmt.Errorf("GITHUB_APP_PRIVATE_KEY_PATH: %w", err)
		}
		g.PrivateKey = key
	}

	required := map[string]bool{
		"GITHUB_APP_ID":                 g.AppID != "",
		"GITHUB_APP_PRIVATE_KEY[_PATH]": len(g.PrivateKey) > 0,
		"GITHUB_ORG":                    g.Org != "",
		"GITHUB_TEMPLATE_REPO":          g.TemplateRepo != "",
		"GITHUB_CLIENT_ID":              g.ClientID != "",
		"GITHUB_CLIENT_SECRET":          g.ClientSecret != "",
	}
	var missing []string
	set := 0
	for name, ok := range required {
		if ok {
			set++
		} else {
			missing = append(missing, name)
		}
	}
	if set == 0 {
		return GitHub{}, nil
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return g, fmt.Errorf("интеграция GitHub настроена не полностью, не хватает: %s", strings.Join(missing, ", "))
	}
	return g, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
