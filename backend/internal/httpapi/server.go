package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"github.com/nebesa/backend/internal/api"
	"github.com/nebesa/backend/internal/calculator"
	"github.com/nebesa/backend/internal/config"
	"github.com/nebesa/backend/internal/repo"
)

// Handler wires HTTP to store and config.
type Handler struct {
	Cfg   *config.Config
	Store *repo.Store
	RDB   *redis.Client
}

// NewRouter builds the API (versioned under /api/v1).
func NewRouter(cfg *config.Config, store *repo.Store, rdb *redis.Client) http.Handler {
	h := &Handler{Cfg: cfg, Store: store, RDB: rdb}
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))

	fs := http.FileServer(http.Dir(cfg.StoragePath))
	r.Mount("/files", http.StripPrefix("/files", fs))

	r.Route("/api/v1", func(r chi.Router) {
		registerPublic(r, h)
		registerAuth(r, h)
	})

	return r
}

func mergePayload(id uuid.UUID, slug, title string, payload []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(payload, &m); err != nil {
		m = map[string]any{}
	}
	m["id"] = id.String()
	m["slug"] = slug
	m["title"] = title
	normalizeMergedProduct(m)
	return m, nil
}

// normalizeMergedProduct — поля для витрины: imagePath, значения по умолчанию.
func normalizeMergedProduct(m map[string]any) {
	if path, _ := m["imagePath"].(string); path == "" {
		if u, ok := m["imageUrl"].(string); ok && u != "" {
			m["imagePath"] = u
		}
	}
	if _, ok := m["description"]; !ok {
		m["description"] = ""
	}
	if _, ok := m["type"]; !ok {
		m["type"] = "matte"
	}
	if _, ok := m["pricePerM2Min"]; !ok {
		m["pricePerM2Min"] = float64(0)
	}
	if _, ok := m["pricePerM2Max"]; !ok {
		m["pricePerM2Max"] = m["pricePerM2Min"]
	}
	if _, ok := m["price"]; !ok {
		m["price"] = float64(0)
	}
	if _, ok := m["material"]; !ok {
		m["material"] = ""
	}
	if _, ok := m["installInfo"]; !ok {
		m["installInfo"] = ""
	}
	if _, ok := m["colors"]; !ok {
		m["colors"] = []any{}
	}
	if _, ok := m["galleryPaths"]; !ok {
		m["galleryPaths"] = []any{}
	}
	if _, ok := m["specs"]; !ok {
		m["specs"] = map[string]any{}
	}
	if _, ok := m["popular"]; !ok {
		m["popular"] = false
	}
	if _, ok := m["isNew"]; !ok {
		m["isNew"] = false
	}
	if _, ok := m["inStock"]; !ok {
		m["inStock"] = true
	}
	if _, ok := m["complexity"]; !ok {
		m["complexity"] = "simple"
	}
}

func (h *Handler) publicFileURL(path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	origin := strings.TrimSuffix(strings.TrimRight(h.Cfg.FilesURLPrefix, "/"), "/files")
	if origin == "" {
		origin = "http://127.0.0.1:" + h.Cfg.AppPort
	}
	return origin + path
}

func registerPublic(r chi.Router, h *Handler) {
	r.Post("/auth/login", h.postLogin)
	r.Post("/auth/register", h.postRegister)
	opt := OptionalAuth(h.Cfg)
	r.With(opt).Post("/leads", h.postLead)
	r.Post("/calculator/calculate", h.postCalcCalculate)
	r.Post("/calculator/save", h.postCalcSave)
	r.Get("/calculator/config", h.getCalcConfig)
	r.Get("/calculator/{id}", h.getCalcResult)
	r.Get("/ceilings", h.listCeilings)
	r.Get("/ceilings/{slug}", h.getCeiling)
	r.Get("/products", h.listMaterials)
	r.Get("/products/{slug}", h.getMaterialBySlug)
	r.Get("/blog/posts", h.listBlog)
	r.Get("/blog/posts/{slug}", h.getBlog)
	r.Get("/gallery", h.listGallery)
	r.Get("/faq", h.listFaq)
	r.Get("/reviews", h.listPublicReviews)
	r.With(opt).Post("/orders", h.postOrder)
}

func registerAuth(r chi.Router, h *Handler) {
	r.Post("/auth/refresh", func(w http.ResponseWriter, _ *http.Request) {
		api.Err(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Refresh в следующей версии", nil)
	})
	r.Post("/auth/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	r.With(RequireAuth(h.Cfg)).Get("/auth/me", h.authMeEnriched)

	r.With(RequireAuth(h.Cfg), RequireRoles(h.Cfg, "customer")).Post("/reviews", h.postReview)

	customer := func(next http.Handler) http.Handler {
		return RequireAuth(h.Cfg)(RequireRoles(h.Cfg, "customer")(next))
	}
	r.With(customer).Get("/me/orders", h.meListOrders)
	r.With(customer).Get("/me/leads", h.meListLeads)
	r.With(customer).Get("/me/cart", h.meGetCart)
	r.With(customer).Put("/me/cart", h.mePutCart)
	r.With(customer).Post("/me/cart/sync", h.meSyncCart)

	staff := func(next http.Handler) http.Handler {
		return RequireAuth(h.Cfg)(RequireSiteStaff(h.Cfg)(next))
	}

	r.With(staff).Get("/leads", h.adminListLeads)
	r.With(staff).Get("/leads/{id}", h.adminGetLead)
	r.With(staff).Patch("/leads/{id}", h.adminPatchLead)
	r.With(staff).Post("/leads/{id}/comments", h.adminLeadComment)

	r.Route("/admin", func(ar chi.Router) {
		ar.Use(RequireAuth(h.Cfg))
		ar.Use(RequireSiteStaff(h.Cfg))
		ar.Get("/dashboard", h.adminDashboard)
		ar.Get("/stats", h.adminStatsReal)
		ar.Get("/orders", h.adminListOrders)
		ar.Get("/orders/{id}", h.adminGetOrder)
		ar.Patch("/orders/{id}", h.adminPatchOrder)
		ar.Get("/professionals", h.adminListProfessionals)
		ar.Get("/products", h.adminListProducts)
		ar.Post("/media", h.adminUpload)
		ar.Post("/products", h.adminCreateProduct)
		ar.Patch("/products/{id}", h.adminPatchProduct)
		ar.Delete("/products/{id}", h.adminDeleteProduct)
		ar.Patch("/calculator/rules", h.adminPatchCalcRules)
		ar.Get("/blog/posts", h.adminListBlog)
		ar.Post("/blog/posts", h.adminUpsertBlog)
		ar.Get("/gallery/items", h.adminListGallery)
		ar.Post("/gallery/items", h.adminUpsertGallery)
		ar.Delete("/gallery/items/{id}", h.adminDeleteGallery)
		ar.Get("/faq/items", h.adminListFaq)
		ar.Post("/faq/items", h.adminUpsertFaq)
		ar.Delete("/faq/items/{id}", h.adminDeleteFaq)
		ar.Get("/reviews", h.adminListReviews)
		ar.Patch("/reviews/{id}", h.adminModerateReview)

		ar.With(RequireSuperadmin(h.Cfg)).Get("/users", h.adminListUsers)
		ar.With(RequireSuperadmin(h.Cfg)).Post("/users", h.adminCreateUser)
		ar.With(RequireSuperadmin(h.Cfg)).Patch("/users/{id}", h.adminPatchUser)
		ar.With(RequireSuperadmin(h.Cfg)).Delete("/users/{id}", h.adminDeleteUser)
	})

	r.Route("/pro", func(pr chi.Router) {
		pr.Use(RequireAuth(h.Cfg))
		pr.Use(RequireProfessional(h.Cfg))
		pr.Get("/dashboard", h.proDashboard)
		pr.Get("/leads", h.proListLeads)
		pr.Get("/leads/{id}", h.proGetLead)
		pr.Patch("/leads/{id}", h.proPatchLead)
		pr.Post("/leads/{id}/comments", h.proLeadComment)
		pr.Post("/leads/{id}/assets", h.proAddLeadAsset)
		pr.Delete("/leads/{id}/assets/{assetId}", h.proDeleteLeadAsset)
		pr.Get("/assets", h.proListAllAssets)
		pr.Post("/media", h.proUpload)
	})
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) postLogin(w http.ResponseWriter, r *http.Request) {
	var b loginBody
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	a, err := h.Store.AdminByEmail(r.Context(), strings.ToLower(strings.TrimSpace(b.Email)))
	if err != nil || a == nil {
		api.Err(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный email или пароль", nil)
		return
	}
	if err := ComparePassword(a.PasswordHash, b.Password); err != nil {
		api.Err(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный email или пароль", nil)
		return
	}
	tok, err := SignAccess(h.Cfg, a)
	if err != nil {
		api.Internal(w, err)
		return
	}
	user := authUserPayload(a)
	api.OK(w, map[string]any{
		"accessToken": tok,
		"admin":       user,
		"user":        user,
	})
}

type leadPayload struct {
	Type          string            `json:"type"`
	Name          *string           `json:"name"`
	Phone         string            `json:"phone"`
	Email         *string           `json:"email"`
	City          *string           `json:"city"`
	Address       *string           `json:"address"`
	Comment       *string           `json:"comment"`
	PreferredTime *string           `json:"preferredTime"`
	Urgent        *bool             `json:"urgent"`
	Consent       bool              `json:"consent"`
	UTM           map[string]string `json:"utm"`
	CalcSnap      json.RawMessage   `json:"calcSnapshot"`
	CeilingSlug   *string           `json:"ceilingSlug"`
}

func (h *Handler) postLead(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var attachments []string
	var lead leadPayload

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") {
		if err := r.ParseMultipartForm(h.Cfg.UploadMaxMB << 20); err != nil {
			api.Validation(w, map[string]string{"form": "multipart parse failed"})
			return
		}
		payload := r.FormValue("payload")
		if payload == "" {
			api.Validation(w, map[string]string{"payload": "required json field in multipart"})
			return
		}
		if err := json.Unmarshal([]byte(payload), &lead); err != nil {
			api.Validation(w, map[string]string{"payload": "invalid json"})
			return
		}
		for _, fhs := range r.MultipartForm.File {
			for _, fh := range fhs {
				p, err := h.saveUploadedFile(ctx, "leads", fh)
				if err != nil {
					api.Internal(w, err)
					return
				}
				attachments = append(attachments, p)
			}
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&lead); err != nil {
			api.Validation(w, map[string]string{"body": "invalid json"})
			return
		}
	}

	fields := map[string]string{}
	if strings.TrimSpace(lead.Phone) == "" {
		fields["phone"] = "required"
	}
	if !lead.Consent {
		fields["consent"] = "required"
	}
	if len(fields) > 0 {
		api.Validation(w, fields)
		return
	}
	lt := lead.Type
	if lt == "" {
		lt = "quick"
	}
	var utmJSON json.RawMessage
	if lead.UTM != nil {
		b, _ := json.Marshal(lead.UTM)
		utmJSON = b
	}
	urg := false
	if lead.Urgent != nil {
		urg = *lead.Urgent
	}
	L := repo.Lead{
		CustomerID:    customerIDOptional(ctx),
		LeadType:      lt,
		Name:          lead.Name,
		Phone:         strings.TrimSpace(lead.Phone),
		Email:         lead.Email,
		City:          lead.City,
		Address:       lead.Address,
		Comment:       lead.Comment,
		PreferredTime: lead.PreferredTime,
		Urgent:        urg,
		Consent:       lead.Consent,
		UTM:           utmJSON,
		CeilingSlug:   lead.CeilingSlug,
		CalcSnapshot:  lead.CalcSnap,
		Attachments:   attachments,
	}
	out, err := h.Store.CreateLead(ctx, L)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{"id": out.ID.String(), "message": "Заявка принята"})
}

func (h *Handler) saveUploadedFile(ctx context.Context, folder string, fh *multipart.FileHeader) (publicPath string, err error) {
	_ = ctx
	if fh.Size > h.Cfg.UploadMaxMB<<20 {
		return "", fmt.Errorf("file too large")
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext == "" {
		ext = ".bin"
	}
	sub := filepath.Join(h.Cfg.StoragePath, "uploads", folder)
	if err := os.MkdirAll(sub, 0o755); err != nil {
		return "", err
	}
	name := uuid.New().String() + ext
	dst := filepath.Join(sub, name)
	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()
	outf, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outf.Close()
	if _, err := io.Copy(outf, f); err != nil {
		return "", err
	}
	return "/files/uploads/" + folder + "/" + name, nil
}

func (h *Handler) postCalcCalculate(w http.ResponseWriter, r *http.Request) {
	var in calculator.Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	rules := h.Store.CalculatorRules(r.Context())
	res := calculator.Calculate(in, rules)
	api.OK(w, res)
}

func (h *Handler) postCalcSave(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Input  calculator.Input  `json:"input"`
		Result calculator.Result `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	inB, _ := json.Marshal(body.Input)
	resB, _ := json.Marshal(body.Result)
	id, err := h.Store.SaveCalcResult(r.Context(), inB, resB)
	if err != nil {
		api.Internal(w, err)
		return
	}
	url := fmt.Sprintf("%s/calculator?saved=%s", strings.TrimRight(h.Cfg.PublicWebURL, "/"), id.String())
	api.OK(w, map[string]any{"id": id.String(), "url": url})
}

func (h *Handler) getCalcConfig(w http.ResponseWriter, r *http.Request) {
	rules := h.Store.CalculatorRules(r.Context())
	api.OK(w, api.MergeCalculatorRulesResponse(rules))
}

func (h *Handler) getCalcResult(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid uuid"})
		return
	}
	in, res, err := h.Store.GetCalcResult(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			api.NotFound(w)
			return
		}
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"input": json.RawMessage(in), "result": json.RawMessage(res)})
}

func (h *Handler) listCeilings(w http.ResponseWriter, r *http.Request) {
	ids, slugs, titles, payloads, err := h.Store.ProductsByKind(r.Context(), "ceiling")
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(ids))
	for i := range ids {
		m, err := mergePayload(ids[i], slugs[i], titles[i], payloads[i])
		if err != nil {
			continue
		}
		out = append(out, m)
	}
	api.OK(w, out)
}

func (h *Handler) getCeiling(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	id, s, title, pl, err := h.Store.ProductBySlug(r.Context(), "ceiling", slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			api.NotFound(w)
			return
		}
		api.Internal(w, err)
		return
	}
	m, _ := mergePayload(id, s, title, pl)
	api.OK(w, m)
}

func (h *Handler) listMaterials(w http.ResponseWriter, r *http.Request) {
	cat := r.URL.Query().Get("category")
	var cptr *string
	if cat != "" {
		cptr = &cat
	}
	ids, slugs, titles, payloads, err := h.Store.Materials(r.Context(), cptr)
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(ids))
	for i := range ids {
		m, err := mergePayload(ids[i], slugs[i], titles[i], payloads[i])
		if err != nil {
			continue
		}
		out = append(out, m)
	}
	api.OK(w, out)
}

func (h *Handler) getMaterialBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	id, s, title, pl, err := h.Store.ProductBySlug(r.Context(), "material", slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			api.NotFound(w)
			return
		}
		api.Internal(w, err)
		return
	}
	m, _ := mergePayload(id, s, title, pl)
	api.OK(w, m)
}

func (h *Handler) listBlog(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.BlogPosts(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		item := map[string]any{
			"id":          b.ID.String(),
			"slug":        b.Slug,
			"title":       b.Title,
			"excerpt":     b.Excerpt,
			"content":     b.Content,
			"imagePath":   b.ImagePath,
			"publishedAt": "",
		}
		if b.PublishedAt != nil {
			item["publishedAt"] = b.PublishedAt.Format("2006-01-02")
		}
		if b.MetaTitle != nil {
			item["metaTitle"] = *b.MetaTitle
		}
		if b.MetaDescription != nil {
			item["metaDescription"] = *b.MetaDescription
		}
		out = append(out, item)
	}
	api.OK(w, out)
}

func (h *Handler) getBlog(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	b, err := h.Store.BlogBySlug(r.Context(), slug)
	if err != nil || b == nil {
		api.NotFound(w)
		return
	}
	item := map[string]any{
		"id": b.ID.String(), "slug": b.Slug, "title": b.Title, "excerpt": b.Excerpt,
		"content": b.Content, "imagePath": b.ImagePath, "publishedAt": "",
	}
	if b.PublishedAt != nil {
		item["publishedAt"] = b.PublishedAt.Format("2006-01-02")
	}
	if b.MetaTitle != nil {
		item["metaTitle"] = *b.MetaTitle
	}
	if b.MetaDescription != nil {
		item["metaDescription"] = *b.MetaDescription
	}
	api.OK(w, item)
}

func (h *Handler) listGallery(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.Gallery(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, g := range rows {
		out = append(out, map[string]any{
			"id":          g.ID.String(),
			"title":       g.Title,
			"roomType":    g.RoomType,
			"ceilingType": g.CeilingType,
			"imagePath":   g.ImagePath,
		})
	}
	api.OK(w, out)
}

type orderReq struct {
	Items    []orderItemReq `json:"items"`
	Name     string         `json:"name"`
	Phone    string         `json:"phone"`
	Email    string         `json:"email"`
	Delivery string         `json:"delivery"`
	Address  *string        `json:"address"`
	Payment  string         `json:"payment"`
	Comment  *string        `json:"comment"`
	Consent  bool           `json:"consent"`
}

type orderItemReq struct {
	Slug     string  `json:"slug"`
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	SKU      string  `json:"sku"`
}

func (h *Handler) postOrder(w http.ResponseWriter, r *http.Request) {
	var body orderReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	f := map[string]string{}
	if body.Name == "" {
		f["name"] = "required"
	}
	if body.Phone == "" {
		f["phone"] = "required"
	}
	if body.Email == "" || !strings.Contains(body.Email, "@") {
		f["email"] = "invalid"
	}
	if body.Delivery != "pickup" && body.Delivery != "courier" && body.Delivery != "delivery" {
		f["delivery"] = "invalid"
	}
	if body.Delivery != "pickup" && (body.Address == nil || strings.TrimSpace(*body.Address) == "") {
		f["address"] = "required for delivery"
	}
	if !body.Consent {
		f["consent"] = "required"
	}
	if len(body.Items) == 0 {
		f["items"] = "required"
	}
	if len(f) > 0 {
		api.Validation(w, f)
		return
	}
	var total float64
	items := make([]repo.OrderItemRow, 0, len(body.Items))
	for _, it := range body.Items {
		if it.Quantity < 1 {
			continue
		}
		total += it.Price * float64(it.Quantity)
		items = append(items, repo.OrderItemRow{
			Slug: it.Slug, Title: it.Title, SKU: it.SKU, Price: it.Price, Quantity: it.Quantity,
		})
	}
	num := fmt.Sprintf("ORD-%d", time.Now().UnixMilli())
	id, err := h.Store.CreateOrder(r.Context(), repo.OrderCreate{
		CustomerID:  customerIDOptional(r.Context()),
		OrderNumber: num,
		Name:        body.Name,
		Phone:       body.Phone,
		Email:       body.Email,
		Delivery:    body.Delivery,
		Address:     body.Address,
		Payment:     body.Payment,
		Comment:     body.Comment,
		Consent:     body.Consent,
		Total:       total,
		Items:       items,
	})
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.Created(w, map[string]any{"orderId": num, "id": id.String(), "message": "Заказ оформлен"})
}

func (h *Handler) adminDashboard(w http.ResponseWriter, _ *http.Request) {
	api.OK(w, map[string]any{"status": "ok", "env": h.Cfg.AppEnv})
}

func (h *Handler) adminListLeads(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	list, err := h.Store.ListLeads(r.Context(), limit, offset)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, list)
}

func (h *Handler) adminGetLead(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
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
	assignName := ""
	if L.AssignedProfessionalID != nil {
		if u, err := h.Store.UserByID(r.Context(), *L.AssignedProfessionalID); err == nil && u != nil {
			assignName = strings.TrimSpace(u.Name)
			if assignName == "" {
				assignName = u.Email
			}
		}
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
	if assignName != "" {
		out["assignedProfessionalName"] = assignName
	}
	api.OK(w, out)
}

func (h *Handler) adminPatchLead(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	var body struct {
		Status                 string  `json:"status"`
		AssignedProfessionalID *string `json:"assignedProfessionalId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	if strings.TrimSpace(body.Status) == "" {
		api.Validation(w, map[string]string{"status": "required"})
		return
	}
	var assign *uuid.UUID
	if body.AssignedProfessionalID != nil && strings.TrimSpace(*body.AssignedProfessionalID) != "" {
		pid, err := uuid.Parse(strings.TrimSpace(*body.AssignedProfessionalID))
		if err != nil {
			api.Validation(w, map[string]string{"assignedProfessionalId": "invalid uuid"})
			return
		}
		assign = &pid
	}
	if err := h.Store.PatchLeadStatusAndAssign(r.Context(), id, strings.TrimSpace(body.Status), assign); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) adminLeadComment(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) adminUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(h.Cfg.UploadMaxMB << 20); err != nil {
		api.Validation(w, map[string]string{"form": err.Error()})
		return
	}
	folder := strings.Trim(strings.ReplaceAll(r.FormValue("folder"), "\\", "/"), "/")
	if folder == "" || strings.Contains(folder, "..") {
		api.Validation(w, map[string]string{"folder": "use blog | ceilings | gallery | materials | leads"})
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

func (h *Handler) adminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind      string          `json:"kind"`
		Slug      string          `json:"slug"`
		SKU       string          `json:"sku"`
		Category  string          `json:"category"`
		Title     string          `json:"title"`
		Payload   json.RawMessage `json:"payload"`
		Visible   bool            `json:"visible"`
		SortOrder int             `json:"sortOrder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid json"})
		return
	}
	if body.Slug == "" || body.Title == "" || body.Kind == "" {
		api.Validation(w, map[string]string{"slug": "required", "kind": "ceiling|material"})
		return
	}
	if len(body.Payload) == 0 {
		body.Payload = []byte("{}")
	}
	id, err := h.Store.UpsertProduct(r.Context(), nil, body.Kind, body.Slug, body.SKU, body.Category, body.Title, body.Payload, body.Visible, body.SortOrder)
	if err != nil {
		api.Internal(w, err)
		return
	}
	cl := ClaimsFromContext(r.Context())
	if cl == nil {
		api.Unauthorized(w)
		return
	}
	h.Store.Audit(r.Context(), &cl.AdminID, "product.upsert", "product", id.String(), nil)
	api.Created(w, map[string]any{"id": id.String()})
}

func (h *Handler) adminPatchProduct(w http.ResponseWriter, _ *http.Request) {
	api.Err(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Используйте POST /admin/products (upsert по slug)", nil)
}

func (h *Handler) adminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	if err := h.Store.SoftDeleteProduct(r.Context(), id); err != nil {
		api.Internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) adminPatchCalcRules(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(r.Body)
	if err != nil || len(b) == 0 {
		api.Validation(w, map[string]string{"body": "required json"})
		return
	}
	if err := h.Store.UpsertCalculatorRules(r.Context(), "defaults", b); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) adminUpsertBlog(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug            string  `json:"slug"`
		Title           string  `json:"title"`
		Excerpt         string  `json:"excerpt"`
		Content         string  `json:"content"`
		ImagePath       string  `json:"imagePath"`
		MetaTitle       *string `json:"metaTitle"`
		MetaDescription *string `json:"metaDescription"`
		PublishedAt     *string `json:"publishedAt"`
		Visible         bool    `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	var pub *time.Time
	if body.PublishedAt != nil && *body.PublishedAt != "" {
		t, err := time.Parse("2006-01-02", *body.PublishedAt)
		if err == nil {
			pub = &t
		}
	}
	if err := h.Store.UpsertBlog(r.Context(), body.Slug, body.Title, body.Excerpt, body.Content, body.ImagePath, body.MetaTitle, body.MetaDescription, pub, body.Visible); err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true})
}

func (h *Handler) adminListGallery(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListGalleryAdmin(r.Context())
	if err != nil {
		api.Internal(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, g := range list {
		out = append(out, map[string]any{
			"id":          g.ID.String(),
			"title":       g.Title,
			"roomType":    g.RoomType,
			"ceilingType": g.CeilingType,
			"imagePath":   g.ImagePath,
			"sortOrder":   g.SortOrder,
			"visible":     g.Visible,
		})
	}
	api.OK(w, out)
}

func (h *Handler) adminUpsertGallery(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID          *uuid.UUID `json:"id"`
		Title       string     `json:"title"`
		RoomType    string     `json:"roomType"`
		CeilingType string     `json:"ceilingType"`
		ImagePath   string     `json:"imagePath"`
		SortOrder   int        `json:"sortOrder"`
		Visible     bool       `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.Validation(w, map[string]string{"body": "invalid"})
		return
	}
	if strings.TrimSpace(body.Title) == "" {
		api.Validation(w, map[string]string{"title": "required"})
		return
	}
	id, err := h.Store.UpsertGallery(r.Context(), body.ID, body.Title, body.RoomType, body.CeilingType, body.ImagePath, body.SortOrder, body.Visible)
	if err != nil {
		api.Internal(w, err)
		return
	}
	api.OK(w, map[string]any{"ok": true, "id": id.String()})
}

func (h *Handler) adminDeleteGallery(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		api.Validation(w, map[string]string{"id": "invalid"})
		return
	}
	if err := h.Store.DeleteGallery(r.Context(), id); err != nil {
		api.Internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
