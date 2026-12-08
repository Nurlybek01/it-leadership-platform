package ai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := New("secret-key", "", "")
	if err != nil {
		t.Fatal(err)
	}
	c.baseURL = srv.URL
	c.backoff = time.Millisecond
	return c
}

func TestGenerateJSON(t *testing.T) {
	var gotKey, gotPath, gotBody string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotPath = r.Header.Get("x-goog-api-key"), r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = io.WriteString(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"title\":\"T\",\"description\":\"D\"}"}]}}]}`)
	})
	var out struct{ Title, Description string }
	err := c.GenerateJSON(context.Background(), "sys", "usr", map[string]any{"type": "OBJECT"}, &out)
	if err != nil || out.Title != "T" || out.Description != "D" {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if gotKey != "secret-key" || gotPath != "/v1beta/models/"+DefaultModel+":generateContent" {
		t.Fatalf("key=%q path=%q", gotKey, gotPath)
	}
	if !strings.Contains(gotBody, `"systemInstruction"`) || !strings.Contains(gotBody, "sys") || strings.Contains(gotBody, "secret-key") {
		t.Fatalf("тело запроса: %s", gotBody)
	}
}

func TestGenerateJSONErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"лимит", 429, `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`, ErrRateLimited},
		{"блок запроса", 200, `{"promptFeedback":{"blockReason":"SAFETY"}}`, ErrBlocked},
		{"блок ответа", 200, `{"candidates":[{"finishReason":"SAFETY"}]}`, ErrBlocked},
		{"оборван", 200, `{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"text":"{\"ti"}]}}]}`, ErrBadResponse},
		{"пусто", 200, `{"candidates":[]}`, ErrBadResponse},
		{"не json", 200, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"привет"}]}}]}`, ErrBadResponse},
	}
	for _, tc := range cases {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		var out map[string]any
		if err := c.GenerateJSON(context.Background(), "s", "u", nil, &out); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
	// прочие ошибки сервера не должны совпадать с «известными» и не содержать ключ
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		_, _ = io.WriteString(w, `{"error":{"code":403,"status":"PERMISSION_DENIED","message":"API key not valid"}}`)
	})
	err := c.GenerateJSON(context.Background(), "s", "u", nil, new(map[string]any))
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("err=%v", err)
	}
}

func TestOverloadedRetryAndFallback(t *testing.T) {
	ok := `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"title\":\"T\"}"}]}}]}`
	var out struct{ Title string }

	// одна перегрузка, затем успех на той же модели
	var calls atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		_, _ = io.WriteString(w, ok)
	})
	if err := c.GenerateJSON(context.Background(), "s", "u", nil, &out); err != nil || out.Title != "T" || calls.Load() != 2 {
		t.Fatalf("повтор: err=%v calls=%d", err, calls.Load())
	}

	// основная модель перегружена полностью — отвечает запасная
	var paths []string
	c = testClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if strings.Contains(r.URL.Path, "primary") {
			w.WriteHeader(503)
			return
		}
		_, _ = io.WriteString(w, ok)
	})
	c.model, c.fallback = "primary", "backup"
	out.Title = ""
	if err := c.GenerateJSON(context.Background(), "s", "u", nil, &out); err != nil || out.Title != "T" {
		t.Fatalf("запасная модель: err=%v paths=%v", err, paths)
	}
	if len(paths) != 3 || !strings.Contains(paths[2], "backup") {
		t.Fatalf("порядок вызовов: %v", paths)
	}

	// перегружены обе — понятная ошибка
	c = testClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) })
	c.fallback = "backup"
	if err := c.GenerateJSON(context.Background(), "s", "u", nil, &out); !errors.Is(err, ErrOverloaded) {
		t.Fatalf("ожидали ErrOverloaded, получили %v", err)
	}
}
