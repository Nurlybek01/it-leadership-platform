package store

import (
	"context"
	"errors"
	"os"
	"testing"
)

// Интеграционный тест: нужна пустая база PostgreSQL в TEST_DATABASE_URL.
func TestSubmissions(t *testing.T) {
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

	alice, _ := s.CreateUser(ctx, "Alice", "sub-alice@example.com", "h", RoleStudent)
	carol, _ := s.CreateUser(ctx, "Carol", "sub-carol@example.com", "h", RoleStudent)
	teacher, _ := s.CreateUser(ctx, "Teach", "sub-t@teachers.tou.edu.kz", "h", RoleTeacher)
	teamID, err := s.CreateTeam(ctx, "Team", alice.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := s.ListTasks(ctx, false)
	if err != nil || len(tasks) == 0 {
		t.Fatalf("нет заданий для теста: %v", err)
	}
	taskID := tasks[0].ID
	if _, err := s.pool.Exec(ctx, `update module_tasks set published = true where id::text = $1`, taskID); err != nil {
		t.Fatal(err)
	}

	// чужая команда
	if err := s.SubmitWork(ctx, taskID, teamID, carol.ID, "https://x.y", ""); !errors.Is(err, ErrNotTeamMember) {
		t.Fatalf("ожидали ErrNotTeamMember, получили %v", err)
	}
	if err := s.SubmitWork(ctx, taskID, teamID, alice.ID, "https://github.com/a/b", "готово"); err != nil {
		t.Fatal(err)
	}
	list, err := s.SubmissionsForUser(ctx, alice.ID)
	if err != nil || len(list) != 1 || list[0].Status != SubmissionSubmitted || list[0].TeamName != "Team" {
		t.Fatalf("сдачи студента: %+v, %v", list, err)
	}
	if other, _ := s.SubmissionsForUser(ctx, carol.ID); len(other) != 0 {
		t.Fatal("чужая команда видит сдачу")
	}
	if n, _ := s.PendingSubmissionCount(ctx); n != 1 {
		t.Fatalf("pending = %d", n)
	}

	// вернули → пересдача сбрасывает статус и комментарий проверки
	if err := s.ReviewSubmission(ctx, list[0].ID, SubmissionReturned, "добавьте тесты"); err != nil {
		t.Fatal(err)
	}
	if err := s.SubmitWork(ctx, taskID, teamID, alice.ID, "https://github.com/a/b2", "доработали"); err != nil {
		t.Fatal(err)
	}
	all, _ := s.AllSubmissions(ctx)
	if len(all) != 1 || all[0].Status != SubmissionSubmitted || all[0].ReviewComment != "" || all[0].URL != "https://github.com/a/b2" {
		t.Fatalf("после пересдачи: %+v", all)
	}

	// принято → менять нельзя
	if err := s.ReviewSubmission(ctx, all[0].ID, SubmissionAccepted, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.SubmitWork(ctx, taskID, teamID, alice.ID, "https://z.z", ""); !errors.Is(err, ErrSubmissionAccepted) {
		t.Fatalf("ожидали ErrSubmissionAccepted, получили %v", err)
	}
	if err := s.ReviewSubmission(ctx, "00000000-0000-0000-0000-000000000000", SubmissionAccepted, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидали ErrNotFound, получили %v", err)
	}

	// пароль и роль
	if err := s.SetPassword(ctx, alice.ID, "newhash"); err != nil {
		t.Fatal(err)
	}
	if u, _ := s.UserByID(ctx, alice.ID); u.PasswordHash != "newhash" {
		t.Fatal("пароль не обновился")
	}
	if ok, _ := s.IsStudent(ctx, teacher.ID); ok {
		t.Fatal("преподаватель определился как студент")
	}
	if ok, _ := s.IsStudent(ctx, alice.ID); !ok {
		t.Fatal("студент не определился")
	}
}

func TestSubmissionsSince(t *testing.T) {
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

	u, _ := s.CreateUser(ctx, "Dan", "since-dan@example.com", "h", RoleStudent)
	teamID, err := s.CreateTeam(ctx, "SinceTeam", u.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	tasks, _ := s.ListTasks(ctx, false)
	taskID := tasks[len(tasks)-1].ID
	if _, err := s.pool.Exec(ctx, `update module_tasks set published = true where id::text = $1`, taskID); err != nil {
		t.Fatal(err)
	}

	before, err := s.Now(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SubmitWork(ctx, taskID, teamID, u.ID, "https://a.b", ""); err != nil {
		t.Fatal(err)
	}
	list, now, err := s.SubmissionsSince(ctx, before)
	if err != nil || len(list) != 1 || list[0].TeamName != "SinceTeam" {
		t.Fatalf("после сдачи: %+v, %v", list, err)
	}
	if again, _, _ := s.SubmissionsSince(ctx, now); len(again) != 0 {
		t.Fatalf("старая сдача пришла повторно: %+v", again)
	}
	// принятая работа уведомлений не создаёт
	if err := s.ReviewSubmission(ctx, list[0].ID, SubmissionAccepted, ""); err != nil {
		t.Fatal(err)
	}
	if done, _, _ := s.SubmissionsSince(ctx, before); len(done) != 0 {
		t.Fatalf("проверенная работа в уведомлениях: %+v", done)
	}
}
