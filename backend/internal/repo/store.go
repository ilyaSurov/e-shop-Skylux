package repo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nebesa/backend/internal/calculator"
)

type Store struct {
	Pool *pgxpool.Pool
}

func (s *Store) Close() {
	s.Pool.Close()
}

func (s *Store) CalculatorRules(ctx context.Context) calculator.Rules {
	def := calculator.DefaultRules()
	row := s.Pool.QueryRow(ctx, `
		SELECT rule_value FROM calculator_rules WHERE rule_key = $1 LIMIT 1`, "defaults")
	var raw []byte
	if err := row.Scan(&raw); err != nil {
		return def
	}
	r, err := calculator.RulesFromJSON(raw, def)
	if err != nil {
		return def
	}
	return r
}

type Admin struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
}

func (s *Store) AdminByEmail(ctx context.Context, email string) (*Admin, error) {
	row := s.Pool.QueryRow(ctx, `SELECT id, email, password_hash, role, name FROM admins WHERE email = $1`, email)
	var a Admin
	err := row.Scan(&a.ID, &a.Email, &a.PasswordHash, &a.Role, &a.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &a, err
}

func (s *Store) AdminByID(ctx context.Context, id uuid.UUID) (*Admin, error) {
	row := s.Pool.QueryRow(ctx, `SELECT id, email, password_hash, role, name FROM admins WHERE id = $1`, id)
	var a Admin
	err := row.Scan(&a.ID, &a.Email, &a.PasswordHash, &a.Role, &a.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &a, err
}

type Lead struct {
	CustomerID       *uuid.UUID       `json:"customerId,omitempty"`
	ID               uuid.UUID        `json:"id"`
	Status           string           `json:"status"`
	LeadType         string           `json:"leadType"`
	Name             *string          `json:"name,omitempty"`
	Phone            string           `json:"phone"`
	Email            *string          `json:"email,omitempty"`
	City             *string          `json:"city,omitempty"`
	Address          *string          `json:"address,omitempty"`
	Comment          *string          `json:"comment,omitempty"`
	PreferredTime    *string          `json:"preferredTime,omitempty"`
	Urgent           bool             `json:"urgent"`
	Consent          bool             `json:"consent"`
	UTM              json.RawMessage  `json:"utm,omitempty"`
	CeilingSlug      *string          `json:"ceilingSlug,omitempty"`
	CalcSnapshot     json.RawMessage  `json:"calcSnapshot,omitempty"`
	CalculatorResult *uuid.UUID       `json:"calculatorResultId,omitempty"`
	Attachments      []string         `json:"photoFiles,omitempty"`
	AssignedProfessionalID *uuid.UUID `json:"assignedProfessionalId,omitempty"`
	VisitScheduledAt *time.Time       `json:"visitScheduledAt,omitempty"`
	CreatedAt        time.Time        `json:"createdAt"`
}

func (s *Store) CreateLead(ctx context.Context, L Lead) (*Lead, error) {
	L.ID = uuid.New()
	row := s.Pool.QueryRow(ctx, `
INSERT INTO leads (id, status, lead_type, name, phone, email, city, address, comment, preferred_time, urgent, consent, utm, ceiling_slug, calc_snapshot, calculator_result_id, attachment_paths, customer_id)
VALUES ($1,'new',$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
RETURNING created_at`,
		L.ID, L.LeadType, L.Name, L.Phone, L.Email, L.City, L.Address, L.Comment, L.PreferredTime, L.Urgent, L.Consent,
		nullJSON(L.UTM), L.CeilingSlug, nullJSON(L.CalcSnapshot), L.CalculatorResult, L.Attachments, L.CustomerID,
	)
	err := row.Scan(&L.CreatedAt)
	return &L, err
}

func nullJSON(b json.RawMessage) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

func (s *Store) SaveCalcResult(ctx context.Context, inputJSON, resultJSON json.RawMessage) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.Pool.Exec(ctx, `
INSERT INTO calculator_results (id, input_json, result_json) VALUES ($1,$2,$3)`, id, inputJSON, resultJSON)
	return id, err
}

func (s *Store) GetCalcResult(ctx context.Context, id uuid.UUID) (input json.RawMessage, result json.RawMessage, err error) {
	row := s.Pool.QueryRow(ctx, `SELECT input_json, result_json FROM calculator_results WHERE id = $1`, id)
	err = row.Scan(&input, &result)
	return
}

func (s *Store) ProductsByKind(ctx context.Context, kind string) ([]uuid.UUID, []string, []string, [][]byte, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, slug, title, payload FROM products WHERE kind = $1::product_kind AND visible = true ORDER BY sort_order, title`, kind)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	var slugs, titles []string
	var payloads [][]byte
	for rows.Next() {
		var id uuid.UUID
		var slug, title string
		var payload []byte
		if err := rows.Scan(&id, &slug, &title, &payload); err != nil {
			return nil, nil, nil, nil, err
		}
		ids = append(ids, id)
		slugs = append(slugs, slug)
		titles = append(titles, title)
		payloads = append(payloads, payload)
	}
	return ids, slugs, titles, payloads, rows.Err()
}

func (s *Store) ProductBySlug(ctx context.Context, kind, slug string) (uuid.UUID, string, string, []byte, error) {
	row := s.Pool.QueryRow(ctx, `
SELECT id, slug, title, payload FROM products WHERE kind = $1::product_kind AND slug = $2 AND visible = true`, kind, slug)
	var id uuid.UUID
	var t string
	var pl []byte
	err := row.Scan(&id, &slug, &t, &pl)
	return id, slug, t, pl, err
}

func (s *Store) Materials(ctx context.Context, category *string) ([]uuid.UUID, []string, []string, [][]byte, error) {
	q := `SELECT id, slug, title, payload FROM products WHERE kind = 'material' AND visible = true`
	args := []any{}
	if category != nil && *category != "" {
		q += ` AND category = $1`
		args = append(args, *category)
	}
	q += ` ORDER BY sort_order, title`
	var rows pgx.Rows
	var err error
	if len(args) > 0 {
		rows, err = s.Pool.Query(ctx, q, args...)
	} else {
		rows, err = s.Pool.Query(ctx, q)
	}
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	var slugs, titles []string
	var payloads [][]byte
	for rows.Next() {
		var id uuid.UUID
		var slug, title string
		var payload []byte
		if err := rows.Scan(&id, &slug, &title, &payload); err != nil {
			return nil, nil, nil, nil, err
		}
		ids = append(ids, id)
		slugs = append(slugs, slug)
		titles = append(titles, title)
		payloads = append(payloads, payload)
	}
	return ids, slugs, titles, payloads, rows.Err()
}

type BlogRow struct {
	ID              uuid.UUID
	Slug            string
	Title           string
	Excerpt         string
	Content         string
	ImagePath       string
	MetaTitle       *string
	MetaDescription *string
	PublishedAt     *time.Time
}

func (s *Store) BlogPosts(ctx context.Context) ([]BlogRow, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, slug, title, excerpt, content, image_path, meta_title, meta_description, published_at
FROM blog_posts WHERE visible = true ORDER BY published_at DESC NULLS LAST, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BlogRow
	for rows.Next() {
		var b BlogRow
		if err := rows.Scan(&b.ID, &b.Slug, &b.Title, &b.Excerpt, &b.Content, &b.ImagePath, &b.MetaTitle, &b.MetaDescription, &b.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) BlogBySlug(ctx context.Context, slug string) (*BlogRow, error) {
	row := s.Pool.QueryRow(ctx, `
SELECT id, slug, title, excerpt, content, image_path, meta_title, meta_description, published_at
FROM blog_posts WHERE slug = $1 AND visible = true`, slug)
	var b BlogRow
	err := row.Scan(&b.ID, &b.Slug, &b.Title, &b.Excerpt, &b.Content, &b.ImagePath, &b.MetaTitle, &b.MetaDescription, &b.PublishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &b, err
}

type GalleryRow struct {
	ID          uuid.UUID
	Title       string
	RoomType    string
	CeilingType string
	ImagePath   string
}

type GalleryAdminRow struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	RoomType    string     `json:"roomType"`
	CeilingType string     `json:"ceilingType"`
	ImagePath   string     `json:"imagePath"`
	SortOrder   int        `json:"sortOrder"`
	Visible     bool       `json:"visible"`
}

func (s *Store) ListGalleryAdmin(ctx context.Context) ([]GalleryAdminRow, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, title, room_type, ceiling_type, image_path, sort_order, visible
FROM gallery_items ORDER BY sort_order, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GalleryAdminRow
	for rows.Next() {
		var g GalleryAdminRow
		if err := rows.Scan(&g.ID, &g.Title, &g.RoomType, &g.CeilingType, &g.ImagePath, &g.SortOrder, &g.Visible); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) DeleteGallery(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM gallery_items WHERE id = $1`, id)
	return err
}

func (s *Store) Gallery(ctx context.Context) ([]GalleryRow, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, title, room_type, ceiling_type, image_path FROM gallery_items WHERE visible = true ORDER BY sort_order`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GalleryRow
	for rows.Next() {
		var g GalleryRow
		if err := rows.Scan(&g.ID, &g.Title, &g.RoomType, &g.CeilingType, &g.ImagePath); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

type OrderCreate struct {
	CustomerID  *uuid.UUID
	OrderNumber string
	Status      string
	Name        string
	Phone       string
	Email       string
	Delivery    string
	Address     *string
	Payment     string
	Comment     *string
	Consent     bool
	Total       float64
	Items       []OrderItemRow
}

type OrderItemRow struct {
	Slug     string
	Title    string
	SKU      string
	Price    float64
	Quantity int
}

func (s *Store) CreateOrder(ctx context.Context, o OrderCreate) (uuid.UUID, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	id := uuid.New()
	_, err = tx.Exec(ctx, `
INSERT INTO orders (id, order_number, status, customer_name, customer_phone, customer_email, delivery, address, payment, comment, consent, total_amount, customer_id)
VALUES ($1,$2,'new',$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		id, o.OrderNumber, o.Name, o.Phone, o.Email, o.Delivery, o.Address, o.Payment, o.Comment, o.Consent, o.Total, o.CustomerID,
	)
	if err != nil {
		return uuid.Nil, err
	}
	for _, it := range o.Items {
		pid := uuid.New()
		if _, err := tx.Exec(ctx, `
INSERT INTO order_items (id, order_id, slug, title, sku, price, quantity) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			pid, id, it.Slug, it.Title, it.SKU, it.Price, it.Quantity); err != nil {
			return uuid.Nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *Store) UpsertCalculatorRules(ctx context.Context, key string, value json.RawMessage) error {
	_, err := s.Pool.Exec(ctx, `
INSERT INTO calculator_rules (rule_key, rule_value) VALUES ($1, $2)
ON CONFLICT (rule_key) DO UPDATE SET rule_value = EXCLUDED.rule_value`, key, value)
	return err
}

func (s *Store) UpsertProduct(ctx context.Context, id *uuid.UUID, kind, slug, sku, category, title string, payload json.RawMessage, visible bool, sortOrder int) (uuid.UUID, error) {
	if id == nil || *id == uuid.Nil {
		newID := uuid.New()
		id = &newID
	}
	_, err := s.Pool.Exec(ctx, `
INSERT INTO products (id, kind, slug, sku, category, title, payload, visible, sort_order)
VALUES ($1, $2::product_kind, $3, NULLIF($4,''), NULLIF($5,''), $6, $7, $8, $9)
ON CONFLICT (kind, slug) DO UPDATE SET
  sku = EXCLUDED.sku, category = EXCLUDED.category, title = EXCLUDED.title,
  payload = EXCLUDED.payload, visible = EXCLUDED.visible, sort_order = EXCLUDED.sort_order, updated_at = now()`, *id, kind, slug, sku, category, title, payload, visible, sortOrder)
	return *id, err
}

func (s *Store) ListLeads(ctx context.Context, limit, offset int) ([]LeadSummary, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := s.Pool.Query(ctx, `
SELECT id, status, lead_type, name, phone, created_at FROM leads ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeadSummary
	for rows.Next() {
		var ls LeadSummary
		if err := rows.Scan(&ls.ID, &ls.Status, &ls.LeadType, &ls.Name, &ls.Phone, &ls.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ls)
	}
	return out, rows.Err()
}

type LeadSummary struct {
	ID        uuid.UUID  `json:"id"`
	Status    string     `json:"status"`
	LeadType  string     `json:"leadType"`
	Name      *string    `json:"name,omitempty"`
	Phone     string     `json:"phone"`
	CreatedAt time.Time  `json:"createdAt"`
}

func (s *Store) LeadByID(ctx context.Context, id uuid.UUID) (*Lead, error) {
	row := s.Pool.QueryRow(ctx, `
SELECT id, status, lead_type, name, phone, email, city, address, comment, preferred_time, urgent, consent,
       utm, ceiling_slug, calc_snapshot, calculator_result_id, attachment_paths, assigned_professional_id,
       visit_scheduled_at, created_at
FROM leads WHERE id = $1`, id)
	var L Lead
	var utm, snap []byte
	var calcID *uuid.UUID
	err := row.Scan(&L.ID, &L.Status, &L.LeadType, &L.Name, &L.Phone, &L.Email, &L.City, &L.Address, &L.Comment, &L.PreferredTime,
		&L.Urgent, &L.Consent, &utm, &L.CeilingSlug, &snap, &calcID, &L.Attachments, &L.AssignedProfessionalID,
		&L.VisitScheduledAt, &L.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	L.UTM = utm
	L.CalcSnapshot = snap
	L.CalculatorResult = calcID
	return &L, err
}

func (s *Store) UpdateLeadStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE leads SET status = $2::lead_status, updated_at = now() WHERE id = $1`, id, status)
	return err
}

func (s *Store) InsertLeadComment(ctx context.Context, leadID, adminID uuid.UUID, body string) error {
	_, err := s.Pool.Exec(ctx, `
INSERT INTO lead_comments (lead_id, author_admin_id, body) VALUES ($1,$2,$3)`, leadID, adminID, body)
	return err
}

func (s *Store) SoftDeleteProduct(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `UPDATE products SET visible = false, updated_at = now() WHERE id = $1`, id)
	return err
}
func (s *Store) UpsertBlog(ctx context.Context, slug, title, excerpt, content, imagePath string, metaTitle, metaDesc *string, published *time.Time, visible bool) error {
	var pub any
	if published != nil {
		pub = *published
	}
	_, err := s.Pool.Exec(ctx, `
INSERT INTO blog_posts (slug, title, excerpt, content, image_path, meta_title, meta_description, published_at, visible)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT (slug) DO UPDATE SET
  title=$2, excerpt=$3, content=$4, image_path=$5, meta_title=$6, meta_description=$7, published_at=$8, visible=$9, updated_at=now()`,
		slug, title, excerpt, content, imagePath, metaTitle, metaDesc, pub, visible)
	return err
}

func (s *Store) UpsertGallery(ctx context.Context, gid *uuid.UUID, title, roomType, ceilType, imagePath string, sort int, visible bool) (uuid.UUID, error) {
	if gid == nil {
		id := uuid.New()
		_, err := s.Pool.Exec(ctx, `
INSERT INTO gallery_items (id, title, room_type, ceiling_type, image_path, sort_order, visible)
VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, title, roomType, ceilType, imagePath, sort, visible)
		return id, err
	}
	_, err := s.Pool.Exec(ctx, `
UPDATE gallery_items SET title=$2, room_type=$3, ceiling_type=$4, image_path=$5, sort_order=$6, visible=$7, updated_at=now() WHERE id=$1`,
		*gid, title, roomType, ceilType, imagePath, sort, visible)
	return *gid, err
}

func (s *Store) Audit(ctx context.Context, adminID *uuid.UUID, action, entityType, entityID string, meta json.RawMessage) {
	_, _ = s.Pool.Exec(ctx, `
INSERT INTO audit_logs (admin_id, action, entity_type, entity_id, meta) VALUES ($1,$2,$3,$4,$5)`,
		adminID, action, entityType, entityID, nullJSON(meta))
}
