package github

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestCommitsAPI(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orgs/acme/installation", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":77}`))
	})
	mux.HandleFunc("POST /app/installations/77/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"token":"t","expires_at":"` + time.Now().Add(time.Hour).Format(time.RFC3339) + `"}`))
	})
	mux.HandleFunc("GET /repos/acme/team-x", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"default_branch":"develop"}`))
	})
	mux.HandleFunc("GET /repos/acme/team-x/commits", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("sha") != "develop" || r.URL.Query().Get("per_page") != "100" {
			t.Errorf("запрос коммитов: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`[
		 {"sha":"aaa","html_url":"u1","commit":{"message":"first\n\nbody","author":{"name":"A","email":"a@x","date":"2026-01-02T03:04:05Z"}},"author":{"login":"alice"}},
		 {"sha":"bbb","html_url":"u2","commit":{"message":"second","author":{"name":"B","email":"b@x","date":"2026-01-01T00:00:00Z"}},"author":null}]`))
	})
	mux.HandleFunc("GET /repos/acme/team-x/commits/aaa", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"stats":{"additions":5,"deletions":2},"files":[
		 {"filename":"a.go","status":"added"},{"filename":"b.go","status":"renamed"},{"filename":"c.go","status":"removed"}]}`))
	})
	c, _ := newTestClient(t, mux)
	ctx := context.Background()

	branch, err := c.DefaultBranch(ctx, "team-x")
	if err != nil || branch != "develop" {
		t.Fatalf("ветка: %q, %v", branch, err)
	}
	commits, err := c.ListCommits(ctx, "team-x", branch, 3)
	if err != nil || len(commits) != 2 {
		t.Fatalf("коммиты: %+v, %v", commits, err)
	}
	if commits[0].AuthorLogin != "alice" || commits[1].AuthorLogin != "" || commits[0].AuthorEmail != "a@x" ||
		commits[0].CommittedAt.Year() != 2026 {
		t.Errorf("поля коммитов: %+v", commits)
	}
	d, err := c.CommitDetails(ctx, "team-x", "aaa")
	if err != nil || !d.HasDetails || d.Additions != 5 || d.Deletions != 2 || len(d.Files) != 3 {
		t.Fatalf("детали: %+v, %v", d, err)
	}
	if d.Files[1].Status != "modified" || d.Files[2].Status != "removed" {
		t.Errorf("статусы файлов: %+v", d.Files)
	}
}
