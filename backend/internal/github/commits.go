package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// File — изменённый в коммите файл (status: added | modified | removed).
type File struct {
	Path   string
	Status string
}

// Commit — коммит репозитория. Additions, Deletions и Files заполнены только
// у результата CommitDetails (HasDetails).
type Commit struct {
	SHA         string
	Message     string
	URL         string
	AuthorLogin string // пусто, если автор коммита не сопоставлен с аккаунтом GitHub
	AuthorName  string
	AuthorEmail string
	CommittedAt time.Time

	HasDetails bool
	Additions  int
	Deletions  int
	Files      []File
}

func repoPath(org, repo string) string {
	return "/repos/" + url.PathEscape(org) + "/" + url.PathEscape(repo)
}

// DefaultBranch возвращает ветку репозитория по умолчанию.
func (c *Client) DefaultBranch(ctx context.Context, repo string) (string, error) {
	var out struct {
		DefaultBranch string `json:"default_branch"`
	}
	if _, err := c.app(ctx, http.MethodGet, repoPath(c.cfg.Org, repo), nil, &out); err != nil {
		return "", err
	}
	return out.DefaultBranch, nil
}

// ListCommits возвращает до maxPages×100 последних коммитов ветки, новые первыми.
// Пустой репозиторий (GitHub отвечает 409) — это не ошибка, просто нет коммитов.
func (c *Client) ListCommits(ctx context.Context, repo, branch string, maxPages int) ([]Commit, error) {
	var all []Commit
	for page := 1; page <= maxPages; page++ {
		var raw []struct {
			SHA     string `json:"sha"`
			HTMLURL string `json:"html_url"`
			Commit  struct {
				Message string `json:"message"`
				Author  struct {
					Name  string    `json:"name"`
					Email string    `json:"email"`
					Date  time.Time `json:"date"`
				} `json:"author"`
				Committer struct {
					Date time.Time `json:"date"`
				} `json:"committer"`
			} `json:"commit"`
			Author *struct {
				Login string `json:"login"`
			} `json:"author"`
		}
		q := url.Values{"per_page": {"100"}, "page": {fmt.Sprint(page)}}
		if branch != "" {
			q.Set("sha", branch)
		}
		_, err := c.app(ctx, http.MethodGet, repoPath(c.cfg.Org, repo)+"/commits?"+q.Encode(), nil, &raw)
		if apiErr, ok := err.(*APIError); ok && apiErr.Status == http.StatusConflict {
			return all, nil
		}
		if err != nil {
			return nil, err
		}
		for _, r := range raw {
			cm := Commit{
				SHA: r.SHA, Message: r.Commit.Message, URL: r.HTMLURL,
				AuthorName: r.Commit.Author.Name, AuthorEmail: r.Commit.Author.Email,
				CommittedAt: r.Commit.Author.Date,
			}
			if cm.CommittedAt.IsZero() {
				cm.CommittedAt = r.Commit.Committer.Date
			}
			if r.Author != nil {
				cm.AuthorLogin = r.Author.Login
			}
			all = append(all, cm)
		}
		if len(raw) < 100 {
			break
		}
	}
	return all, nil
}

// CommitDetails возвращает статистику изменений и список файлов коммита.
func (c *Client) CommitDetails(ctx context.Context, repo, sha string) (Commit, error) {
	var out struct {
		Stats struct {
			Additions int `json:"additions"`
			Deletions int `json:"deletions"`
		} `json:"stats"`
		Files []struct {
			Filename string `json:"filename"`
			Status   string `json:"status"`
		} `json:"files"`
	}
	if _, err := c.app(ctx, http.MethodGet, repoPath(c.cfg.Org, repo)+"/commits/"+url.PathEscape(sha), nil, &out); err != nil {
		return Commit{}, err
	}
	cm := Commit{SHA: sha, HasDetails: true, Additions: out.Stats.Additions, Deletions: out.Stats.Deletions}
	for _, f := range out.Files {
		cm.Files = append(cm.Files, File{Path: f.Filename, Status: normalizeFileStatus(f.Status)})
	}
	return cm, nil
}

// normalizeFileStatus сводит статусы GitHub (renamed, changed, copied…) к трём основным.
func normalizeFileStatus(s string) string {
	switch strings.ToLower(s) {
	case "added", "removed":
		return strings.ToLower(s)
	default:
		return "modified"
	}
}
