package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type LeadComment struct {
	ID          uuid.UUID `json:"id"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"createdAt"`
	AuthorName  string    `json:"authorName"`
	AuthorEmail string    `json:"authorEmail,omitempty"`
}

func (s *Store) ListLeadComments(ctx context.Context, leadID uuid.UUID) ([]LeadComment, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT c.id, c.body, c.created_at, COALESCE(a.name, ''), COALESCE(a.email, '')
FROM lead_comments c
LEFT JOIN admins a ON a.id = c.author_admin_id
WHERE c.lead_id = $1
ORDER BY c.created_at ASC`, leadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeadComment
	for rows.Next() {
		var c LeadComment
		if err := rows.Scan(&c.ID, &c.Body, &c.CreatedAt, &c.AuthorName, &c.AuthorEmail); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// PatchLeadStatusAndAssign задаёт статус и назначенного специалиста (assignID nil — очистить).
func (s *Store) PatchLeadStatusAndAssign(ctx context.Context, id uuid.UUID, status string, assignID *uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `
UPDATE leads SET status = $2::lead_status, assigned_professional_id = $3, updated_at = now() WHERE id = $1`,
		id, status, assignID)
	return err
}

type OrderItemDetail struct {
	ID       uuid.UUID `json:"id"`
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	SKU      string    `json:"sku"`
	Price    float64   `json:"price"`
	Quantity int       `json:"quantity"`
}

type OrderDetail struct {
	ID           uuid.UUID         `json:"id"`
	OrderNumber  string            `json:"orderNumber"`
	Status       string            `json:"status"`
	CustomerName string            `json:"customerName"`
	Phone        string            `json:"phone"`
	Email        string            `json:"email"`
	Delivery     string            `json:"delivery"`
	Address      *string           `json:"address,omitempty"`
	Payment      string            `json:"payment"`
	Comment      *string           `json:"comment,omitempty"`
	Consent      bool              `json:"consent"`
	Total        float64           `json:"total"`
	CreatedAt    time.Time         `json:"createdAt"`
	Items        []OrderItemDetail `json:"items"`
}

func (s *Store) OrderByID(ctx context.Context, id uuid.UUID) (*OrderDetail, error) {
	row := s.Pool.QueryRow(ctx, `
SELECT id, order_number, status, customer_name, customer_phone, customer_email, delivery, address, payment, comment, consent, total_amount, created_at
FROM orders WHERE id = $1`, id)
	var o OrderDetail
	err := row.Scan(&o.ID, &o.OrderNumber, &o.Status, &o.CustomerName, &o.Phone, &o.Email, &o.Delivery, &o.Address, &o.Payment, &o.Comment, &o.Consent, &o.Total, &o.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	items, err := s.OrderItemsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Items = items
	return &o, nil
}

func (s *Store) OrderItemsByOrderID(ctx context.Context, orderID uuid.UUID) ([]OrderItemDetail, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, slug, title, sku, price::float8, quantity FROM order_items WHERE order_id = $1 ORDER BY title`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrderItemDetail
	for rows.Next() {
		var it OrderItemDetail
		if err := rows.Scan(&it.ID, &it.Slug, &it.Title, &it.SKU, &it.Price, &it.Quantity); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE orders SET status = $2::order_status, updated_at = now() WHERE id = $1`, id, status)
	return err
}

type BlogAdminRow struct {
	ID              uuid.UUID
	Slug            string
	Title           string
	Excerpt         string
	Content         string
	ImagePath       string
	MetaTitle       *string
	MetaDescription *string
	PublishedAt     *time.Time
	Visible         bool
}

func (s *Store) BlogPostsAllAdmin(ctx context.Context) ([]BlogAdminRow, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, slug, title, excerpt, content, image_path, meta_title, meta_description, published_at, visible
FROM blog_posts ORDER BY updated_at DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BlogAdminRow
	for rows.Next() {
		var b BlogAdminRow
		if err := rows.Scan(&b.ID, &b.Slug, &b.Title, &b.Excerpt, &b.Content, &b.ImagePath, &b.MetaTitle, &b.MetaDescription, &b.PublishedAt, &b.Visible); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
