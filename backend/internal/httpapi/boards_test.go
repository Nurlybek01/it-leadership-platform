package httpapi

import "testing"

func TestValidateBoard(t *testing.T) {
	ok := []boardColumn{{ID: "todo", Title: "К выполнению", Accent: "bg-ink-400",
		Cards: []boardCard{{ID: "c1", Title: "Задача", Priority: "Высокий"}}}}
	if msg := validateBoard(ok); msg != "" {
		t.Errorf("корректная доска отклонена: %s", msg)
	}
	if msg := validateBoard(nil); msg != "" {
		t.Errorf("пустая доска отклонена: %s", msg)
	}

	bad := map[string][]boardColumn{
		"стиль не из bg-*": {{ID: "a", Title: "A", Accent: "x\" onclick=\""}},
		"пустое название":  {{ID: "a", Title: "", Accent: "bg-ink-400"}},
		"повтор id колонки": {
			{ID: "a", Title: "A", Accent: "bg-ink-400"}, {ID: "a", Title: "B", Accent: "bg-ink-400"}},
		"id карточки = id колонки": {{ID: "a", Title: "A", Accent: "bg-ink-400",
			Cards: []boardCard{{ID: "a", Title: "T", Priority: "Низкий"}}}},
		"неизвестный приоритет": {{ID: "a", Title: "A", Accent: "bg-ink-400",
			Cards: []boardCard{{ID: "c", Title: "T", Priority: "Срочно"}}}},
	}
	for name, cols := range bad {
		if validateBoard(cols) == "" {
			t.Errorf("%s: доска принята", name)
		}
	}
	many := make([]boardColumn, maxBoardColumns+1)
	for i := range many {
		many[i] = boardColumn{ID: string(rune('a' + i)), Title: "T", Accent: "bg-ink-400"}
	}
	if validateBoard(many) == "" {
		t.Error("слишком много колонок принято")
	}
}
