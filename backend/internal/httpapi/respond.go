package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
)

// decode читает JSON-тело (не больше 1 МиБ). При ошибке сам отвечает 400 и возвращает false.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// serverError логирует причину и отдаёт клиенту общий текст, не раскрывая детали.
func serverError(w http.ResponseWriter, err error) {
	log.Println("internal error:", err)
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}
