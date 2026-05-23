package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nebesa/backend/internal/api"
)

func (h *Handler) adminListUsers(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListUsers(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

func (h *Handler) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
		Name     string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	body.Email = strings.TrimSpace(body.Email)
	if body.Email == "" || body.Password == "" || body.Role == "" {
		api.Validation(w, map[string]string{"email": "required", "password": "required", "role": "required"})
		return
	}
	allowed := map[string]bool{"superadmin": true, "admin": true, "manager": true, "professional": true, "customer": true}
	if !allowed[body.Role] {
		api.Validation(w, map[string]string{"role": "invalid"})
		return
	}
	hash, err := HashPassword(body.Password)
	if err != nil {
		api.Internal(w, err)
		return
	}
	id, err := h.Store.CreateUser(r.Context(), body.Email, hash, body.Role, body.Name)
	if err != nil {
		api.Internal(w, err)
		return
	}
	cl := ClaimsFromContext(r.Context())
	h.Store.Audit(r.Context(), &cl.AdminID, "user.create", "admin", id.String(), nil)
	api.Created(w, map[string]any{"id": id.String()})
}

func (h *Handler) adminPatchUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body struct {
		Role     *string `json:"role"`
		Name     *string `json:"name"`
		Password *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	var hash *string
	if body.Password != nil && *body.Password != "" {
		h, err := HashPassword(*body.Password)
		if err != nil {
			api.Internal(w, err)
			return
		}
		hash = &h
	}
	if err := h.Store.UpdateUser(r.Context(), id, body.Role, body.Name, hash); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	cl := ClaimsFromContext(r.Context())
	if cl.AdminID == id {
		api.Validation(w, map[string]string{"id": "cannot delete self"})
		return
	}
	if err := h.Store.DeleteUser(r.Context(), id); err != nil {
		api.Internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) adminListReviews(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("status")
	var ptr *string
	if st != "" {
		ptr = &st
	}
	list, err := h.Store.ListReviews(r.Context(), ptr)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

func (h *Handler) adminModerateReview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	if body.Status != "approved" && body.Status != "rejected" && body.Status != "pending" {
		api.Validation(w, map[string]string{"status": "invalid"})
		return
	}
	cl := ClaimsFromContext(r.Context())
	if err := h.Store.ModerateReview(r.Context(), id, body.Status, cl.AdminID); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) listPublicReviews(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.Store.ListApprovedReviews(r.Context(), limit)
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, rv := range list {
		city := ""
		if rv.City != nil {
			city = *rv.City
		}
		out = append(out, map[string]any{
			"id":     rv.ID.String(),
			"author": rv.AuthorName,
			"city":   city,
			"text":   rv.Text,
			"rating": rv.Rating,
			"date":   rv.CreatedAt.Format("2006-01-02"),
		})
	}
	api.OK(w, out)
}

func (h *Handler) postReview(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil || cl.Role != "customer" {
		api.Forbidden(w)
		return
	}
	var body struct {
		Text       string  `json:"text"`
		Rating     int     `json:"rating"`
		City       *string `json:"city"`
		TargetType *string `json:"targetType"`
		TargetSlug *string `json:"targetSlug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	if strings.TrimSpace(body.Text) == "" || body.Rating < 1 || body.Rating > 5 {
		api.Validation(w, map[string]string{"text": "required", "rating": "1-5"})
		return
	}
	u, _ := h.Store.UserByID(r.Context(), cl.AdminID)
	name := cl.Email
	if u != nil && u.Name != "" {
		name = u.Name
	}
	email := cl.Email
	id, err := h.Store.CreateReview(r.Context(), &cl.AdminID, name, &email, body.City, &body.Text, body.Rating, body.TargetType, body.TargetSlug)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{"id": id.String(), "status": "pending"})
}

func (h *Handler) adminListOrders(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.Store.ListOrders(r.Context(), limit)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

func (h *Handler) adminListProducts(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "material"
	}
	ids, slugs, titles, payloads, vis, err := h.Store.ListProductsAdmin(r.Context(), kind)
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(ids))
	for i := range ids {
		m, _ := mergePayload(ids[i], slugs[i], titles[i], payloads[i])
		m["visible"] = vis[i]
		out = append(out, m)
	}
	api.OK(w, out)
}

func (h *Handler) adminStatsReal(w http.ResponseWriter, r *http.Request) {
	stats, err := h.Store.DashboardStats(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, stats)
}

func (h *Handler) adminListBlog(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.BlogPostsAllAdmin(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		item := map[string]any{
			"id": b.ID.String(), "slug": b.Slug, "title": b.Title, "excerpt": b.Excerpt,
			"content": b.Content, "imagePath": b.ImagePath, "visible": b.Visible,
		}
		if b.MetaTitle != nil {
			item["metaTitle"] = *b.MetaTitle
		}
		if b.MetaDescription != nil {
			item["metaDescription"] = *b.MetaDescription
		}
		if b.PublishedAt != nil {
			item["publishedAt"] = b.PublishedAt.Format("2006-01-02")
		}
		out = append(out, item)
	}
	api.OK(w, out)
}

func (h *Handler) adminGetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	o, err := h.Store.OrderByID(r.Context(), id)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if o == nil {
		api.NotFound(w)
		return
	}
	api.OK(w, o)
}

func (h *Handler) adminPatchOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	st := strings.TrimSpace(body.Status)
	allowed := map[string]bool{"new": true, "confirmed": true, "shipped": true, "completed": true, "cancelled": true}
	if !allowed[st] {
		api.Validation(w, map[string]string{"status": "invalid"})
		return
	}
	if err := h.Store.UpdateOrderStatus(r.Context(), id, st); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) adminListProfessionals(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListProfessionals(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}
