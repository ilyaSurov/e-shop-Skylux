package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nebesa/backend/internal/api"
)

var proAllowedStatuses = map[string]struct{}{
	"contacted": {},
	"scheduled": {},
	"done":      {},
}

var proAssetKinds = map[string]struct{}{
	"drawing":  {},
	"estimate": {},
	"document": {},
	"photo":    {},
}

func (h *Handler) proDashboard(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	stats, err := h.Store.ProDashboardStats(r.Context(), cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	list, err := h.Store.ListLeadsForProfessional(r.Context(), cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{
		"stats":       stats,
		"recentLeads": list,
	})
}

func (h *Handler) proListLeads(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	list, err := h.Store.ListLeadsForProfessional(r.Context(), cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

func (h *Handler) proGetLead(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	ok, err := h.Store.LeadAssignedToProfessional(r.Context(), id, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if !ok {
		api.NotFound(w)
		return
	}
	L, err := h.Store.LeadByID(r.Context(), id)
	if err != nil || L == nil {
		api.NotFound(w)
		return
	}
	comments, err := h.Store.ListLeadComments(r.Context(), id)
	if err != nil {
		api.Internal(w, err)
		return
	}
	assets, err := h.Store.ListLeadProAssets(r.Context(), id, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	raw, err := json.Marshal(L)
	if err != nil {
		api.Internal(w, err)
		return
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		api.Internal(w, err)
		return
	}
	out["comments"] = comments
	out["proAssets"] = assets
	api.OK(w, out)
}

func (h *Handler) proPatchLead(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body struct {
		Status           *string `json:"status"`
		VisitScheduledAt *string `json:"visitScheduledAt"`
		ClearVisit       *bool   `json:"clearVisitScheduled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	var statusPtr *string
	if body.Status != nil {
		st := strings.TrimSpace(*body.Status)
		if st != "" {
			if _, ok := proAllowedStatuses[st]; !ok {
				api.Validation(w, map[string]string{"status": "допустимо: contacted, scheduled, done"})
				return
			}
			statusPtr = &st
		}
	}
	visitMode := 0
	var visit *time.Time
	if body.ClearVisit != nil && *body.ClearVisit {
		visitMode = 2
	} else if body.VisitScheduledAt != nil {
		s := strings.TrimSpace(*body.VisitScheduledAt)
		if s != "" {
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				api.Validation(w, map[string]string{"visitScheduledAt": "ожидается RFC3339"})
				return
			}
			visit = &t
			visitMode = 1
		}
	}
	if statusPtr == nil && visitMode == 0 {
		api.Validation(w, map[string]string{"body": "укажите status и/или visitScheduledAt или clearVisitScheduled"})
		return
	}
	n, err := h.Store.PatchLeadByProfessional(r.Context(), id, cl.AdminID, statusPtr, visitMode, visit)
	if err != nil {
		if err.Error() == "nothing to patch" {
			api.Validation(w, map[string]string{"body": "nothing to patch"})
			return
		}
		api.Internal(w, err)
		return
	}
	if n == 0 {
		api.NotFound(w)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) proLeadComment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	ok, err := h.Store.LeadAssignedToProfessional(r.Context(), id, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if !ok {
		api.NotFound(w)
		return
	}
	var body struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Body) == "" {
		api.Validation(w, map[string]string{"body": "required"})
		return
	}
	if err := h.Store.InsertLeadComment(r.Context(), id, cl.AdminID, body.Body); err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{"ok": true})
}

func (h *Handler) proListAllAssets(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	var kindPtr *string
	if kind != "" {
		if _, ok := proAssetKinds[kind]; !ok {
			api.Validation(w, map[string]string{"kind": "drawing|estimate|document|photo"})
			return
		}
		kindPtr = &kind
	}
	list, err := h.Store.ListAllProAssets(r.Context(), cl.AdminID, kindPtr)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

type proAddAssetBody struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	FilePath string `json:"filePath"`
}

func (h *Handler) proAddLeadAsset(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body proAddAssetBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	kind := strings.TrimSpace(body.Kind)
	title := strings.TrimSpace(body.Title)
	path := strings.TrimSpace(body.FilePath)
	if kind == "" || title == "" || path == "" {
		api.Validation(w, map[string]string{"kind": "required", "title": "required", "filePath": "required"})
		return
	}
	if _, ok := proAssetKinds[kind]; !ok {
		api.Validation(w, map[string]string{"kind": "drawing|estimate|document|photo"})
		return
	}
	if !strings.HasPrefix(path, "/files/uploads/pro/") {
		api.Validation(w, map[string]string{"filePath": "должен начинаться с /files/uploads/pro/"})
		return
	}
	ok, err := h.Store.LeadAssignedToProfessional(r.Context(), leadID, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if !ok {
		api.NotFound(w)
		return
	}
	id, err := h.Store.InsertLeadProAsset(r.Context(), leadID, cl.AdminID, kind, title, path)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{"id": id.String()})
}

func (h *Handler) proDeleteLeadAsset(w http.ResponseWriter, r *http.Request) {
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "assetId"))
	if err != nil {
		api.Validation(w, map[string]string{"assetId": "invalid"})
		return
	}
	ok, err := h.Store.LeadAssignedToProfessional(r.Context(), leadID, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if !ok {
		api.NotFound(w)
		return
	}
	assets, err := h.Store.ListLeadProAssets(r.Context(), leadID, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	found := false
	for _, a := range assets {
		if a.ID == assetID {
			found = true
			break
		}
	}
	if !found {
		api.NotFound(w)
		return
	}
	n, err := h.Store.DeleteLeadProAsset(r.Context(), assetID, cl.AdminID)
	if err != nil {
		api.Internal(w, err)
		return
	}
	if n == 0 {
		api.NotFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) proUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(h.Cfg.UploadMaxMB << 20); err != nil {
		api.Validation(w, map[string]string{"form": err.Error()})
		return
	}
	folder := strings.Trim(strings.ReplaceAll(r.FormValue("folder"), "\\", "/"), "/")
	if folder != "pro" || strings.Contains(folder, "..") {
		api.Validation(w, map[string]string{"folder": "только pro"})
		return
	}
	fhs := r.MultipartForm.File["file"]
	if len(fhs) == 0 {
		api.Validation(w, map[string]string{"file": "required"})
		return
	}
	path, err := h.saveUploadedFile(r.Context(), folder, fhs[0])
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"path": path, "url": h.publicFileURL(path)})
}
