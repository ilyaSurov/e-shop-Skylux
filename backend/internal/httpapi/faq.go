package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nebesa/backend/internal/api"
)

func (h *Handler) listFaq(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListFaq(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, f := range list {
		out = append(out, map[string]any{
			"id":       f.ID.String(),
			"question": f.Question,
			"answer":   f.Answer,
		})
	}
	api.OK(w, out)
}

func (h *Handler) adminListFaq(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListFaqAdmin(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, f := range list {
		out = append(out, map[string]any{
			"id":        f.ID.String(),
			"question":  f.Question,
			"answer":    f.Answer,
			"sortOrder": f.SortOrder,
			"visible":   f.Visible,
		})
	}
	api.OK(w, out)
}

func (h *Handler) adminUpsertFaq(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID        *uuid.UUID `json:"id"`
		Question  string     `json:"question"`
		Answer    string     `json:"answer"`
		SortOrder int        `json:"sortOrder"`
		Visible   bool       `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	body.Question = strings.TrimSpace(body.Question)
	body.Answer = strings.TrimSpace(body.Answer)
	if body.Question == "" || body.Answer == "" {
		api.Validation(w, map[string]string{"question": "required", "answer": "required"})
		return
	}
	id, err := h.Store.UpsertFaq(r.Context(), body.ID, body.Question, body.Answer, body.SortOrder, body.Visible)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true, "id": id.String()})
}

func (h *Handler) adminDeleteFaq(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	if err := h.Store.DeleteFaq(r.Context(), id); err != nil {
		api.Internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
