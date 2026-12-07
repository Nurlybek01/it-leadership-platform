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
