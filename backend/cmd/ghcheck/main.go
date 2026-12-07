// ghcheck проверяет настройку GitHub App: ключ, установку в организацию и права.
//
// Настройки читаются из окружения или из корневого .env проекта (файл в .gitignore):
//
//	GITHUB_APP_ID               числовой App ID
//	GITHUB_APP_PRIVATE_KEY_PATH путь к .pem (храните вне репозитория)
//	GITHUB_ORG                  организация, куда установлено приложение
//	GITHUB_TEMPLATE_REPO        (необязательно) репозиторий-шаблон в организации
//
// Запуск из каталога backend:
//
//	go run ./cmd/ghcheck                        только чтение
//	go run ./cmd/ghcheck -create                + создать репозиторий из шаблона и удалить
//	go run ./cmd/ghcheck -create -invite LOGIN  + пригласить LOGIN (реальное приглашение!)
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

const apiBase = "https://api.github.com"

// Права, которые нужны платформе (ключ — имя права в API GitHub).
var wantPermissions = map[string]string{
	"metadata":       "read",
	"administration": "write",
	"contents":       "read",
	"pull_requests":  "read",
	"checks":         "read",
	"actions":        "read",
}

var wantEvents = []string{"push", "pull_request", "pull_request_review", "check_run"}

var failed bool

func ok(format string, a ...any)   { fmt.Printf("  [ OK ] "+format+"\n", a...) }
func warn(format string, a ...any) { fmt.Printf("  [WARN] "+format+"\n", a...) }
func fail(format string, a ...any) { failed = true; fmt.Printf("  [FAIL] "+format+"\n", a...) }
func step(title string)            { fmt.Printf("\n%s\n", title) }

func main() {
	create := flag.Bool("create", false, "создать репозиторий из шаблона и удалить его (проверка прав записи)")
	invite := flag.String("invite", "", "GitHub-логин для приглашения в тестовый репозиторий (нужен -create)")
	flag.Parse()
	_ = godotenv.Load("../.env")

	appID := os.Getenv("GITHUB_APP_ID")
	keyPath := os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH")
	org := os.Getenv("GITHUB_ORG")
	template := os.Getenv("GITHUB_TEMPLATE_REPO")
	if appID == "" || keyPath == "" || org == "" {
		fmt.Fprintln(os.Stderr, "нужны GITHUB_APP_ID, GITHUB_APP_PRIVATE_KEY_PATH и GITHUB_ORG (см. комментарий в начале файла)")
		os.Exit(2)
	}

	step("1. Ключ приложения")
	appJWT, err := makeAppJWT(appID, keyPath)
	if err != nil {
		fail("%v", err)
		os.Exit(1)
	}
	ok("приватный ключ прочитан, JWT подписан")

	var app struct {
		Name        string            `json:"name"`
		Slug        string            `json:"slug"`
		Permissions map[string]string `json:"permissions"`
		Events      []string          `json:"events"`
	}
	if code, body, err := call("GET", "/app", appJWT, nil, &app); err != nil || code != 200 {
		fail("GET /app: %s (проверьте App ID и что ключ именно от этого приложения)", describe(code, body, err))
		os.Exit(1)
	}
	ok("приложение «%s» (%s) найдено", app.Name, app.Slug)

	step("2. Права приложения")
	for _, name := range sortedKeys(wantPermissions) {
		want, have := wantPermissions[name], app.Permissions[name]
		switch {
		case have == "":
			fail("нет права %s (нужно %s) — добавьте в настройках приложения", name, want)
		case want == "write" && have != "write":
			fail("право %s = %s, а нужно write", name, have)
		default:
			ok("%s: %s", name, have)
		}
	}
	for _, event := range wantEvents {
		if !contains(app.Events, event) {
			warn("не подписано событие %s (понадобится для вебхуков, сейчас не критично)", event)
		}
	}

	step("3. Установка в организацию " + org)
	var inst struct {
		ID                  int64             `json:"id"`
		RepositorySelection string            `json:"repository_selection"`
		Permissions         map[string]string `json:"permissions"`
		SuspendedAt         *string           `json:"suspended_at"`
	}
	if code, body, err := call("GET", "/orgs/"+org+"/installation", appJWT, nil, &inst); err != nil || code != 200 {
		fail("приложение не установлено в %s: %s (нажмите Install App и выберите организацию)", org, describe(code, body, err))
		os.Exit(1)
	}
	ok("установка найдена, installation_id = %d", inst.ID)
	if inst.SuspendedAt != nil {
		fail("установка приостановлена")
	}
	if inst.RepositorySelection != "all" {
		warn("доступ только к выбранным репозиториям: новые репозитории команд не будут видны. Выберите All repositories")
	} else {
		ok("доступ ко всем репозиториям организации")
	}
	for _, name := range sortedKeys(wantPermissions) {
		if inst.Permissions[name] == "" {
			fail("установка не получила право %s: подтвердите новые права в настройках организации (Installed GitHub Apps)", name)
		}
	}

	step("4. Токен установки")
	var tok struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	if code, body, err := call("POST", fmt.Sprintf("/app/installations/%d/access_tokens", inst.ID), appJWT, nil, &tok); err != nil || code != 201 {
		fail("не удалось получить токен: %s", describe(code, body, err))
		os.Exit(1)
	}
	ok("токен выпущен (действует до %s), в логах не показывается", tok.ExpiresAt)

	step("5. Репозитории организации")
	var repos struct {
		Total int `json:"total_count"`
		Items []struct {
			Name       string `json:"name"`
			Private    bool   `json:"private"`
			IsTemplate bool   `json:"is_template"`
		} `json:"repositories"`
	}
	if code, body, err := call("GET", "/installation/repositories?per_page=100", tok.Token, nil, &repos); err != nil || code != 200 {
		fail("не удалось получить список: %s", describe(code, body, err))
	} else {
		ok("видно репозиториев: %d", repos.Total)
		templateFound := false
		for _, r := range repos.Items {
			mark := ""
			if r.IsTemplate {
				mark = "  ← шаблон"
			}
			if r.Name == template {
				templateFound = true
				if !r.IsTemplate {
					fail("%s найден, но не помечен как Template repository (Settings → Template repository)", template)
				}
			}
			fmt.Printf("         - %s%s\n", r.Name, mark)
		}
		if template != "" && !templateFound {
			fail("шаблон %s не найден среди репозиториев", template)
		}
	}

	if *create {
		step("6. Запись: репозиторий из шаблона")
		if template == "" {
			fail("для -create задайте GITHUB_TEMPLATE_REPO")
		} else {
			writeChecks(tok.Token, org, template, *invite)
		}
	} else {
		fmt.Println("\n(проверки записи пропущены; добавьте -create, чтобы создать и удалить тестовый репозиторий)")
	}

	fmt.Println()
	if failed {
		fmt.Println("ИТОГ: есть проблемы, см. [FAIL] выше")
		os.Exit(1)
	}
	fmt.Println("ИТОГ: всё в порядке")
}

func writeChecks(token, org, template, invite string) {
	name := fmt.Sprintf("ghcheck-%d", time.Now().Unix())
	body := map[string]any{"owner": org, "name": name, "private": true, "description": "временный репозиторий проверки ghcheck"}
	if code, resp, err := call("POST", "/repos/"+org+"/"+template+"/generate", token, body, nil); err != nil || code != 201 {
		fail("не удалось создать репозиторий из шаблона: %s", describe(code, resp, err))
		return
	}
	ok("репозиторий %s создан из шаблона", name)
	// Что бы ни случилось дальше, тестовый репозиторий удаляем.
	defer func() {
		if code, resp, err := call("DELETE", "/repos/"+org+"/"+name, token, nil, nil); err != nil || code != 204 {
			fail("не удалось удалить %s: %s — удалите вручную", name, describe(code, resp, err))
			return
		}
		ok("тестовый репозиторий %s удалён", name)
	}()

	if invite != "" {
		code, resp, err := call("PUT", "/repos/"+org+"/"+name+"/collaborators/"+invite, token, map[string]string{"permission": "push"}, nil)
		if err != nil || (code != 201 && code != 204) {
			fail("не удалось пригласить %s: %s", invite, describe(code, resp, err))
		} else {
			ok("приглашение для %s отправлено (приглашение исчезнет вместе с репозиторием)", invite)
		}
	}

	// Защита main: для приватных репозиториев бесплатный тариф её не поддерживает.
	prot := map[string]any{
		"required_status_checks":        nil,
		"enforce_admins":                false,
		"required_pull_request_reviews": map[string]any{"required_approving_review_count": 1},
		"restrictions":                  nil,
	}
	switch code, resp, err := call("PUT", "/repos/"+org+"/"+name+"/branches/main/protection", token, prot, nil); {
	case err == nil && code == 200:
		ok("защита ветки main включается")
	case code == 403 && strings.Contains(string(resp), "Upgrade to GitHub Pro"):
		warn("защита main в приватных репозиториях недоступна на бесплатном тарифе (нужен Team/Education). В публичных будет работать")
	default:
		warn("защита ветки main не включилась: %s", describe(code, resp, err))
	}
}

func makeAppJWT(appID, keyPath string) (string, error) {
	pem, err := os.ReadFile(keyPath)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать ключ %s: %w", keyPath, err)
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		return "", fmt.Errorf("файл %s не похож на приватный ключ GitHub App: %w", keyPath, err)
	}
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    appID,
		IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)), // запас на расхождение часов
		ExpiresAt: jwt.NewNumericDate(now.Add(9 * time.Minute)),
	}).SignedString(key)
}

func call(method, path, bearer string, body any, out any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, apiBase+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ghcheck")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, data, err
		}
	}
	return resp.StatusCode, data, nil
}

func describe(code int, body []byte, err error) string {
	if err != nil {
		return err.Error()
	}
	var msg struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &msg)
	if msg.Message == "" {
		return fmt.Sprintf("HTTP %d", code)
	}
	return fmt.Sprintf("HTTP %d: %s", code, msg.Message)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
