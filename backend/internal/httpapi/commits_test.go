package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"backend/internal/store"
)

func TestValidSignature(t *testing.T) {
	secret, body := []byte("s3cret"), []byte(`{"ref":"refs/heads/main"}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	good := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !validSignature(secret, body, good) {
		t.Error("верная подпись отклонена")
	}
	for name, header := range map[string]string{
		"пустая":         "",
		"без префикса":   hex.EncodeToString(mac.Sum(nil)),
		"не hex":         "sha256=zz",
		"чужая":          "sha256=" + hex.EncodeToString(make([]byte, 32)),
		"другое тело ok": good,
	} {
		ok := validSignature(secret, append(body, ' '), header)
		if name == "другое тело ok" {
			if ok {
				t.Error("подпись другого тела принята")
			}
			continue
		}
		if ok || validSignature(secret, body, header) {
			t.Errorf("подпись %q принята", name)
		}
	}
}

func TestBuildContributions(t *testing.T) {
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)
	teams := []store.Group{{
		ID:      "t1",
		Members: []store.GroupMember{{ID: "a"}, {ID: "b"}, {ID: "c"}},
	}}
	rows := []store.ContributionRow{
		{TeamID: "t1", StudentID: "a", Commits: 3, Additions: 30, Deletions: 3, LastCommitAt: t1},
		{TeamID: "t1", StudentID: "b", Commits: 1, Additions: 5, Deletions: 1, LastCommitAt: t2},
		{TeamID: "t1", StudentID: "", Commits: 1, Additions: 2, LastCommitAt: t2},
	}
	got := buildContributions(teams, rows)[0]

	if got.Total != 5 {
		t.Fatalf("всего коммитов %d, ожидалось 5", got.Total)
	}
	if got.Members[0].Percent != 60 || got.Members[1].Percent != 20 {
		t.Errorf("доли: %v / %v", got.Members[0].Percent, got.Members[1].Percent)
	}
	if got.Members[2].Commits != 0 || got.Members[2].LastCommitAt != nil {
		t.Errorf("участник без коммитов: %+v", got.Members[2])
	}
	if got.Unlinked == nil || got.Unlinked.Commits != 1 || got.Unlinked.Percent != 20 {
		t.Errorf("непривязанные: %+v", got.Unlinked)
	}
	if empty := buildContributions(teams, nil)[0]; empty.Unlinked != nil || empty.Members[0].Percent != 0 {
		t.Errorf("команда без коммитов: %+v", empty)
	}
}
