package store

import (
	"context"
	"os"
	"testing"
	"time"
)

// Интеграционный тест: нужна пустая база PostgreSQL в TEST_DATABASE_URL.
func TestTeamCommits(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	alice, err := s.CreateUser(ctx, "Alice", "alice@example.com", "h", RoleStudent)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.CreateUser(ctx, "Bob", "bob@example.com", "h", RoleStudent)
	if err != nil {
		t.Fatal(err)
	}
	teamID, err := s.CreateTeam(ctx, "Team", alice.ID, []string{bob.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.LinkGitHub(ctx, alice.ID, 1, "AliceGH"); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	add := func(sha, login, email string, ago time.Duration) {
		t.Helper()
		err := s.AddCommit(ctx, Commit{TeamID: teamID, RepoName: "repo", SHA: sha, Message: sha,
			AuthorLogin: login, AuthorEmail: email, Branch: "main", CommittedAt: now.Add(-ago)})
		if err != nil {
			t.Fatal(err)
		}
	}
	add("c1", "aliceGH", "x@y", 3*time.Hour) // по логину, регистр не важен
	add("c2", "", "BOB@example.com", 2*time.Hour)
	add("c3", "stranger", "s@s", time.Hour)
	add("c3", "stranger", "s@s", time.Hour) // дубль не создаёт строку
	if err := s.RematchTeamCommits(ctx, teamID); err != nil {
		t.Fatal(err)
	}

	all, total, err := s.TeamCommits(ctx, teamID, "", 10, 0)
	if err != nil || total != 3 || len(all) != 3 || all[0].SHA != "c3" {
		t.Fatalf("все коммиты: total=%d len=%d err=%v", total, len(all), err)
	}
	for filter, want := range map[string]string{alice.ID: "c1", bob.ID: "c2", CommitFilterUnlinked: "c3"} {
		got, n, err := s.TeamCommits(ctx, teamID, filter, 10, 0)
		if err != nil || n != 1 || got[0].SHA != want {
			t.Errorf("фильтр %q: %+v n=%d err=%v", filter, got, n, err)
		}
	}
	if page, n, _ := s.TeamCommits(ctx, teamID, "", 1, 1); n != 3 || len(page) != 1 || page[0].SHA != "c2" {
		t.Errorf("пагинация: %+v n=%d", page, n)
	}

	files := []CommitFile{{Path: "a.go", Status: "added"}}
	if err := s.SetCommitDetails(ctx, "repo", "c1", 10, 2, files); err != nil {
		t.Fatal(err)
	}
	pending, err := s.CommitsWithoutDetails(ctx, teamID, 10)
	if err != nil || len(pending) != 2 {
		t.Errorf("без статистики: %v err=%v", pending, err)
	}
	rows, err := s.Contributions(ctx)
	if err != nil || len(rows) != 3 {
		t.Fatalf("сводка: %+v err=%v", rows, err)
	}
	for _, r := range rows {
		if r.StudentID == alice.ID && (r.Additions != 10 || r.Deletions != 2) {
			t.Errorf("статистика Alice: %+v", r)
		}
	}
	got, _, _ := s.TeamCommits(ctx, teamID, alice.ID, 10, 0)
	if len(got[0].Files) != 1 || got[0].Files[0].Path != "a.go" {
		t.Errorf("файлы: %+v", got[0].Files)
	}
}

func TestBoardVersioning(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.CreateUser(ctx, "Board", "board@example.com", "h", RoleStudent)
	if err != nil {
		t.Fatal(err)
	}
	teamID, err := s.CreateTeam(ctx, "BoardTeam", u.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if b, err := s.BoardByTeam(ctx, teamID); err != nil || b.Version != 0 || string(b.Columns) != "[]" {
		t.Fatalf("пустая доска: %+v %v", b, err)
	}
	v, err := s.SaveBoard(ctx, teamID, u.ID, []byte(`[{"id":"a"}]`), 0)
	if err != nil || v != 1 {
		t.Fatalf("первое сохранение: %d %v", v, err)
	}
	if _, err := s.SaveBoard(ctx, teamID, u.ID, []byte(`[]`), 0); err != ErrBoardConflict {
		t.Errorf("повторное создание: %v", err)
	}
	if v, err = s.SaveBoard(ctx, teamID, u.ID, []byte(`[{"id":"b"}]`), 1); err != nil || v != 2 {
		t.Fatalf("обновление: %d %v", v, err)
	}
	if _, err := s.SaveBoard(ctx, teamID, u.ID, []byte(`[]`), 1); err != ErrBoardConflict {
		t.Errorf("устаревшая версия: %v", err)
	}
	if b, _ := s.BoardByTeam(ctx, teamID); b.Version != 2 || string(b.Columns) != `[{"id": "b"}]` {
		t.Errorf("итог: %+v %s", b, b.Columns)
	}
}
