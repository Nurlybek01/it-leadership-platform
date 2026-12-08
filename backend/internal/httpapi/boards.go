package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"backend/internal/store"
)

const (
	maxBoardColumns = 12
	maxBoardCards   = 300
)

var (
	accentRe   = regexp.MustCompile(`^bg-[a-z0-9-]{1,30}$`)
	priorities = map[string]bool{"Низкий": true, "Средний": true, "Высокий": true}
)

type boardCard struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Assignee    string `json:"assignee"`
}

type boardColumn struct {
	ID     string      `json:"id"`
	Title  string      `json:"title"`
	Accent string      `json:"accent"`
	Cards  []boardCard `json:"cards"`
}

type boardResponse struct {
	Version   int           `json:"version"` // 0 — доска ещё не сохранялась, интерфейс покажет стандартные колонки
	Columns   []boardColumn `json:"columns"`
	UpdatedAt *time.Time    `json:"updatedAt,omitempty"`
}

type saveBoardRequest struct {
	Version int           `json:"version"`
	Columns []boardColumn `json:"columns"`
}

func tooLong(s string, max int) bool { return utf8.RuneCountInString(s) > max }

// validateBoard ограничивает размер и содержимое: доску пишет клиент, а читают все.
func validateBoard(columns []boardColumn) string {
	if len(columns) > maxBoardColumns {
		return "слишком много колонок"
	}
	cards := 0
	seen := map[string]bool{}
	for i := range columns {
		c := &columns[i]
		if c.ID == "" || tooLong(c.ID, 64) || seen[c.ID] {
			return "некорректный идентификатор колонки"
		}
		seen[c.ID] = true
		if c.Title == "" || tooLong(c.Title, 80) || !accentRe.MatchString(c.Accent) {
			return "некорректная колонка"
		}
		if c.Cards == nil {
			c.Cards = []boardCard{}
		}
		for _, card := range c.Cards {
			cards++
			if card.ID == "" || tooLong(card.ID, 64) || seen[card.ID] {
				return "некорректный идентификатор карточки"
			}
			seen[card.ID] = true
			if card.Title == "" || tooLong(card.Title, 200) || tooLong(card.Description, 2000) ||
				tooLong(card.Assignee, 80) || !priorities[card.Priority] {
				return "некорректная карточка"
			}
		}
	}
	if cards > maxBoardCards {
		return "слишком много карточек"
	}
	return ""
}

func (a *API) boardResponseFor(w http.ResponseWriter, r *http.Request, teamID string) {
	b, err := a.store.BoardByTeam(r.Context(), teamID)
	if err != nil {
		serverError(w, err)
		return
	}
	resp := boardResponse{Version: b.Version, Columns: []boardColumn{}}
	if err := json.Unmarshal(b.Columns, &resp.Columns); err != nil {
		serverError(w, err)
		return
	}
	if b.Version > 0 {
		resp.UpdatedAt = &b.UpdatedAt
	}
	writeJSON(w, http.StatusOK, resp)
}

// getTeamBoard — доска команды для её участника.
func (a *API) getTeamBoard(w http.ResponseWriter, r *http.Request) {
	team, ok := a.loadTeamForMember(w, r)
	if !ok {
		return
	}
	a.boardResponseFor(w, r, team.ID)
}

// getTeacherTeamBoard — доска любой команды для преподавателя (только чтение).
func (a *API) getTeacherTeamBoard(w http.ResponseWriter, r *http.Request) {
	team, ok := a.teacherTeam(w, r)
	if !ok {
		return
	}
	a.boardResponseFor(w, r, team.ID)
}

// saveTeamBoard сохраняет доску. Если с момента загрузки её успел изменить другой
// участник, отвечает 409, и интерфейс перезагружает актуальную версию.
func (a *API) saveTeamBoard(w http.ResponseWriter, r *http.Request) {
	team, ok := a.loadTeamForMember(w, r)
	if !ok {
		return
	}
	var req saveBoardRequest
	if !decode(w, r, &req) {
		return
	}
	if msg := validateBoard(req.Columns); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	raw, err := json.Marshal(req.Columns)
	if err != nil {
		serverError(w, err)
		return
	}
	version, err := a.store.SaveBoard(r.Context(), team.ID, userFromContext(r.Context()).ID, raw, req.Version)
	if errors.Is(err, store.ErrBoardConflict) {
		writeError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	now := time.Now()
	writeJSON(w, http.StatusOK, boardResponse{Version: version, Columns: req.Columns, UpdatedAt: &now})
}
