package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SystemUser struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) ListUsers(ctx context.Context) ([]SystemUser, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, email, role, name, created_at FROM admins ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SystemUser
	for rows.Next() {
		var u SystemUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.Name, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) CreateUser(ctx context.Context, email, passwordHash, role, name string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.Pool.Exec(ctx, `
INSERT INTO admins (id, email, password_hash, role, name) VALUES ($1,$2,$3,$4::user_role,$5)`,
		id, email, passwordHash, role, name)
	return id, err
}

func (s *Store) UpdateUser(ctx context.Context, id uuid.UUID, role, name *string, passwordHash *string) error {
	if role != nil {
		if _, err := s.Pool.Exec(ctx, `UPDATE admins SET role = $2::user_role, updated_at = now() WHERE id = $1`, id, *role); err != nil {
			return err
		}
	}
	if name != nil {
		if _, err := s.Pool.Exec(ctx, `UPDATE admins SET name = $2, updated_at = now() WHERE id = $1`, id, *name); err != nil {
			return err
		}
	}
	if passwordHash != nil {
		if _, err := s.Pool.Exec(ctx, `UPDATE admins SET password_hash = $2, updated_at = now() WHERE id = $1`, id, *passwordHash); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteUser(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM admins WHERE id = $1`, id)
	return err
}

type Review struct {
	ID          uuid.UUID  `json:"id"`
	AuthorID    *uuid.UUID `json:"authorId,omitempty"`
	AuthorName  string     `json:"authorName"`
	AuthorEmail *string    `json:"authorEmail,omitempty"`
	City        *string    `json:"city,omitempty"`
	Text        string     `json:"text"`
	Rating      int        `json:"rating"`
	Status      string     `json:"status"`
	TargetType  *string    `json:"targetType,omitempty"`
	TargetSlug  *string    `json:"targetSlug,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

func (s *Store) ListApprovedReviews(ctx context.Context, limit int) ([]Review, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.Pool.Query(ctx, `
SELECT id, author_id, author_name, author_email, city, text, rating, status, target_type, target_slug, created_at
FROM reviews WHERE status = 'approved' ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Review
	for rows.Next() {
		var rv Review
		if err := rows.Scan(&rv.ID, &rv.AuthorID, &rv.AuthorName, &rv.AuthorEmail, &rv.City, &rv.Text, &rv.Rating, &rv.Status, &rv.TargetType, &rv.TargetSlug, &rv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rv)
	}
	return out, rows.Err()
}

func (s *Store) ListReviews(ctx context.Context, status *string) ([]Review, error) {
	q := `SELECT id, author_id, author_name, author_email, city, text, rating, status, target_type, target_slug, created_at FROM reviews`
	args := []any{}
	if status != nil && *status != "" {
		q += ` WHERE status = $1::review_status`
		args = append(args, *status)
	}
	q += ` ORDER BY created_at DESC`
	var rows pgx.Rows
	var err error
	if len(args) > 0 {
		rows, err = s.Pool.Query(ctx, q, args...)
	} else {
		rows, err = s.Pool.Query(ctx, q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Review
	for rows.Next() {
		var rv Review
		if err := rows.Scan(&rv.ID, &rv.AuthorID, &rv.AuthorName, &rv.AuthorEmail, &rv.City, &rv.Text, &rv.Rating, &rv.Status, &rv.TargetType, &rv.TargetSlug, &rv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rv)
	}
	return out, rows.Err()
}

func (s *Store) CreateReview(ctx context.Context, authorID *uuid.UUID, authorName string, authorEmail, city, text *string, rating int, targetType, targetSlug *string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.Pool.Exec(ctx, `
INSERT INTO reviews (id, author_id, author_name, author_email, city, text, rating, status, target_type, target_slug)
VALUES ($1,$2,$3,$4,$5,$6,$7,'pending',$8,$9)`,
		id, authorID, authorName, authorEmail, city, text, rating, targetType, targetSlug)
	return id, err
}

func (s *Store) ModerateReview(ctx context.Context, id uuid.UUID, status string, moderatorID uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `
UPDATE reviews SET status = $2::review_status, moderator_id = $3, moderated_at = now() WHERE id = $1`,
		id, status, moderatorID)
	return err
}

type OrderSummary struct {
	ID          uuid.UUID `json:"id"`
	OrderNumber string    `json:"orderNumber"`
	Status      string    `json:"status"`
	CustomerName string   `json:"customerName"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (s *Store) ListOrders(ctx context.Context, limit int) ([]OrderSummary, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.Pool.Query(ctx, `
SELECT id, order_number, status, customer_name, customer_phone, customer_email, total_amount, created_at
FROM orders ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrderSummary
	for rows.Next() {
		var o OrderSummary
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Status, &o.CustomerName, &o.Phone, &o.Email, &o.Total, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) ListProductsAdmin(ctx context.Context, kind string) ([]uuid.UUID, []string, []string, [][]byte, []bool, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, slug, title, payload, visible FROM products WHERE kind = $1::product_kind ORDER BY sort_order, title`, kind)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	var slugs, titles []string
	var payloads [][]byte
	var vis []bool
	for rows.Next() {
		var id uuid.UUID
		var slug, title string
		var pl []byte
		var v bool
		if err := rows.Scan(&id, &slug, &title, &pl, &v); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		ids = append(ids, id)
		slugs = append(slugs, slug)
		titles = append(titles, title)
		payloads = append(payloads, pl)
		vis = append(vis, v)
	}
	return ids, slugs, titles, payloads, vis, rows.Err()
}

func (s *Store) DashboardStats(ctx context.Context) (map[string]int, error) {
	var leadsNew, ordersNew, reviewsPending, productsVisible int
	_ = s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM leads WHERE status = 'new'`).Scan(&leadsNew)
	_ = s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE status = 'new'`).Scan(&ordersNew)
	_ = s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE status = 'pending'`).Scan(&reviewsPending)
	_ = s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM products WHERE visible = true`).Scan(&productsVisible)
	return map[string]int{
		"leadsNew":         leadsNew,
		"ordersNew":        ordersNew,
		"reviewsPending":   reviewsPending,
		"productsVisible":  productsVisible,
	}, nil
}

func (s *Store) ListProfessionals(ctx context.Context) ([]SystemUser, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, email, role, name, created_at FROM admins WHERE role = 'professional'::user_role ORDER BY name, email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SystemUser
	for rows.Next() {
		var u SystemUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.Name, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (*SystemUser, error) {
	row := s.Pool.QueryRow(ctx, `SELECT id, email, role, name, created_at FROM admins WHERE id = $1`, id)
	var u SystemUser
	err := row.Scan(&u.ID, &u.Email, &u.Role, &u.Name, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}
