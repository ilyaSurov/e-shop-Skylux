package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/nebesa/backend/internal/api"
	"github.com/nebesa/backend/internal/repo"
)

func customerIDOptional(ctx context.Context) *uuid.UUID {
	cl := ClaimsFromContext(ctx)
	if cl == nil || cl.Role != "customer" {
		return nil
	}
	id := cl.AdminID
	return &id
}

func authUserPayload(a *repo.Admin) map[string]any {
	return map[string]any{
		"id":    a.ID.String(),
		"email": a.Email,
		"role":  a.Role,
		"name":  a.Name,
	}
}

type registerBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func validateCustomerPassword(pw string) string {
	if len(pw) < 8 {
		return "минимум 8 символов"
	}
	return ""
}

func (h *Handler) postRegister(w http.ResponseWriter, r *http.Request) {
	var b registerBody
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	email := strings.TrimSpace(strings.ToLower(b.Email))
	fields := map[string]string{}
	if email == "" || !strings.Contains(email, "@") {
		fields["email"] = "invalid"
	}
	if msg := validateCustomerPassword(b.Password); msg != "" {
		fields["password"] = msg
	}
	if len(fields) > 0 {
		api.Validation(w, fields)
		return
	}
	exists, err := h.Store.AdminEmailExists(r.Context(), email)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if exists {
		api.Err(w, http.StatusConflict, "EMAIL_EXISTS", "Пользователь с таким email уже зарегистрирован", nil)
		return
	}
	hash, err := HashPassword(b.Password)
	if err != nil {
		api.Internal(w, err)
		return
	}
	name := strings.TrimSpace(b.Name)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	id, err := h.Store.CreateUser(r.Context(), email, hash, "customer", name)
	if err != nil {
		api.Internal(w, err)
		return
	}
	a, err := h.Store.AdminByID(r.Context(), id)
	if err != nil || a == nil {
		api.Internal(w, err)
		return
	}
	tok, err := SignAccess(h.Cfg, a)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{
		"accessToken": tok,
		"user":        authUserPayload(a),
	})
}

func (h *Handler) authMeEnriched(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	u, err := h.Store.UserByID(r.Context(), cl.AdminID)
	if err != nil || u == nil {
		api.OK(w, map[string]any{"id": cl.AdminID.String(), "email": cl.Email, "role": cl.Role, "name": ""})
		return
	}
	api.OK(w, map[string]any{
		"id":    u.ID.String(),
		"email": u.Email,
		"role":  u.Role,
		"name":  u.Name,
	})
}

func (h *Handler) meListOrders(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	list, err := h.Store.ListOrdersByCustomer(r.Context(), cl.AdminID, 50)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if list == nil {
		list = []repo.CustomerOrder{}
	}
	api.OK(w, list)
}

func (h *Handler) meListLeads(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	list, err := h.Store.ListLeadsByCustomer(r.Context(), cl.AdminID, 50)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if list == nil {
		list = []repo.CustomerLead{}
	}
	api.OK(w, list)
}

func (h *Handler) meGetCart(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	items, err := h.Store.GetCustomerCart(r.Context(), cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if items == nil {
		items = []repo.CartItem{}
	}
	api.OK(w, items)
}

type cartSyncBody struct {
	Items []repo.CartItem `json:"items"`
}

func (h *Handler) meSyncCart(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	var body cartSyncBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	merged, err := h.Store.MergeCustomerCart(r.Context(), cl.AdminID, body.Items)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, merged)
}

func (h *Handler) mePutCart(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	var body cartSyncBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	if err := h.Store.ReplaceCustomerCart(r.Context(), cl.AdminID, body.Items); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}
