package api

import (
	"encoding/json"
	"net/http"

	"github.com/nebesa/backend/internal/calculator"
)

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, data any, meta ...any) {
	out := map[string]any{"success": true, "data": data}
	if len(meta) > 0 && meta[0] != nil {
		out["meta"] = meta[0]
	}
	WriteJSON(w, http.StatusOK, out)
}

func Created(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusCreated, map[string]any{"success": true, "data": data})
}

func Err(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	WriteJSON(w, status, map[string]any{
		"success": false,
		"error": ErrorBody{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	})
}

func Validation(w http.ResponseWriter, fields map[string]string) {
	Err(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", fields)
}

func Unauthorized(w http.ResponseWriter) {
	Err(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация", nil)
}

func Forbidden(w http.ResponseWriter) {
	Err(w, http.StatusForbidden, "FORBIDDEN", "Недостаточно прав", nil)
}

func NotFound(w http.ResponseWriter) {
	Err(w, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
}

func Internal(w http.ResponseWriter, err error) {
	Err(w, http.StatusInternalServerError, "INTERNAL", err.Error(), nil)
}

// MergeCalculatorRulesResponse for GET /calculator/config
func MergeCalculatorRulesResponse(rules calculator.Rules) map[string]any {
	b, _ := json.Marshal(rules)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	out["stub"] = false
	return out
}
