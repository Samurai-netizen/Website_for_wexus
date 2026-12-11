package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"wexus/backend/internal/domain"
)

// apiError — единый формат ошибки: {"error": "код", "message": "...", "fields": {...}}.
type apiError struct {
	Error   string             `json:"error"`
	Message string             `json:"message"`
	Fields  domain.FieldErrors `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: code, Message: msg})
}

func writeValidation(w http.ResponseWriter, fields domain.FieldErrors) {
	writeJSON(w, http.StatusUnprocessableEntity, apiError{
		Error: "validation", Message: "Проверь поля формы", Fields: fields,
	})
}

// decodeJSON читает тело не больше maxBytes и отклоняет неизвестные поля.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Ожидается application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", "Слишком большой запрос")
		} else {
			writeError(w, http.StatusBadRequest, "bad_json", "Некорректный JSON")
		}
		return false
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		writeError(w, http.StatusBadRequest, "bad_json", "В теле запроса лишние данные")
		return false
	}
	return true
}
