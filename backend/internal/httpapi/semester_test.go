package httpapi

import (
	"testing"
	"time"
)

func TestBuildSemester(t *testing.T) {
	d := func(s string) time.Time {
		v, _ := time.ParseInLocation("2006-01-02", s, time.Local)
		return v
	}
	start := d("2026-09-01")
	cases := []struct {
		now    string
		status string
		week   int
	}{
		{"2026-08-25", "upcoming", 0},
		{"2026-09-01", "active", 1},
		{"2026-09-07", "active", 1},
		{"2026-09-08", "active", 2},
		{"2026-12-07", "active", 14},
		{"2026-12-08", "active", 15},
		{"2026-12-14", "active", 15},
		{"2026-12-15", "finished", 0},
	}
	for _, c := range cases {
		got := buildSemester(start, true, d(c.now).Add(15*time.Hour))
		if got.Status != c.status || got.Week != c.week {
			t.Errorf("%s: got %s/%d, want %s/%d", c.now, got.Status, got.Week, c.status, c.week)
		}
	}
	if buildSemester(time.Time{}, false, time.Now()).Status != "unset" {
		t.Error("expected unset")
	}
}

func TestCheckDueDate(t *testing.T) {
	d := func(s string) time.Time {
		v, _ := time.ParseInLocation("2006-01-02", s, time.Local)
		return v
	}
	start := d("2026-09-01") // последний день семестра: 2026-12-14
	today := d("2026-10-10").Add(13 * time.Hour)
	cases := []struct {
		due, msg string
		hasStart bool
		wantErr  bool
	}{
		{"2026-10-10", "", true, false},  // сегодня — можно
		{"2026-10-09", "", true, true},   // вчера — нельзя
		{"2026-12-14", "", true, false},  // последний день 15-й недели — можно
		{"2026-12-15", "", true, true},   // следующий день — нельзя
		{"2027-05-01", "", false, false}, // семестр не задан: верхней границы нет
		{"2026-10-09", "", false, true},  // но «в прошлом» нельзя всегда
		{"31.12.2026", "", true, true},   // неверный формат
	}
	for _, c := range cases {
		got := checkDueDate(c.due, start, c.hasStart, today)
		if (got != "") != c.wantErr {
			t.Errorf("%s (semester=%v): ошибка %q, ожидали ошибку=%v", c.due, c.hasStart, got, c.wantErr)
		}
	}
}
