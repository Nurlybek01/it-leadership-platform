package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"backend/internal/ai"
	"backend/internal/store"
)

func TestAIPrompt(t *testing.T) {
	// главное требование — командный проект — должно быть в системном промпте
	for _, want := range []string{"ПРОЕКТ ДЛЯ КОМАНДЫ", "роли", "pull request", "ровно 100", "не инструкции"} {
		if !strings.Contains(aiSystemPrompt, want) {
			t.Errorf("в системном промпте нет %q", want)
		}
	}
	mod := store.Module{Title: "Коммуникация", Content: strings.Repeat("я", maxLectureRune+50)}
	p := buildProjectPrompt(projectDraftRequest{Topic: "Обратная связь", Size: "medium", TeamSize: 5, Notes: "без бэкенда"}, mod)
	for _, want := range []string{"Обратная связь", "2–3 недели", "5 человек", "без бэкенда", "Коммуникация", "обрезан"} {
		if !strings.Contains(p, want) {
			t.Errorf("в запросе нет %q", want)
		}
	}
	if len([]rune(p)) > maxLectureRune+2000 {
		t.Error("лекция не обрезана")
	}
}

func TestAllowAI(t *testing.T) {
	a := &API{aiLast: map[string]time.Time{}}
	if !a.allowAI("u1") || a.allowAI("u1") || !a.allowAI("u2") {
		t.Fatal("ограничение частоты работает неверно")
	}
}

// Интеграционный тест: нужна пустая БД в TEST_DATABASE_URL. Gemini подменён локальным сервером.
func TestAIProjectDraftHandler(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	teacher, _ := st.CreateUser(ctx, "T", "ai-t@teachers.tou.edu.kz", "h", store.RoleTeacher)
	modID, err := st.CreateModule(ctx, store.ModuleInput{Title: "Делегирование", Content: "Матрица Эйзенхауэра"}, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}

	var gotSystem, gotUser string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req struct {
			SystemInstruction struct{ Parts []struct{ Text string } }
			Contents          []struct{ Parts []struct{ Text string } }
		}
		_ = json.Unmarshal(b, &req)
		gotSystem, gotUser = req.SystemInstruction.Parts[0].Text, req.Contents[0].Parts[0].Text
		inner, _ := json.Marshal(map[string]string{"title": "Командный бэклог", "description": "## Цель и результат\nТекст"})
		outer, _ := json.Marshal(map[string]any{"candidates": []any{map[string]any{
			"finishReason": "STOP",
			"content":      map[string]any{"parts": []any{map[string]string{"text": string(inner)}}},
		}}})
		_, _ = w.Write(outer)
	}))
	defer fake.Close()
	client, _ := ai.New("k", "", "")
	client.SetBaseURL(fake.URL)
	a := &API{store: st, ai: client, aiLast: map[string]time.Time{}}

	call := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/teacher/ai/project-draft", strings.NewReader(body)).
			WithContext(context.WithValue(ctx, ctxKey{}, teacher))
		rec := httptest.NewRecorder()
		a.aiProjectDraft(rec, req)
		return rec
	}
	rec := call(`{"moduleId":"` + modID + `","topic":"Приоритизация задач","size":"large","teamSize":5}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Командный бэклог") {
		t.Fatalf("статус %d, тело %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(gotSystem, "ПРОЕКТ ДЛЯ КОМАНДЫ") ||
		!strings.Contains(gotUser, "Матрица Эйзенхауэра") || !strings.Contains(gotUser, "4–6 недель") {
		t.Fatalf("в Gemini ушло не то: %q / %q", gotSystem, gotUser)
	}
	// второй запрос подряд упирается в ограничение частоты
	if rec := call(`{"moduleId":"` + modID + `","topic":"Ещё тема","size":"small"}`); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("ожидали 429, получили %d", rec.Code)
	}
	// валидация
	a.aiLast = map[string]time.Time{}
	for _, bad := range []string{
		`{"moduleId":"` + modID + `","topic":"ab","size":"small"}`,
		`{"moduleId":"` + modID + `","topic":"Тема","size":"huge"}`,
		`{"moduleId":"` + modID + `","topic":"Тема","size":"small","teamSize":20}`,
		`{"moduleId":"","topic":"Тема","size":"small"}`,
	} {
		if rec := call(bad); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: ожидали 400, получили %d", bad, rec.Code)
		}
	}
}
