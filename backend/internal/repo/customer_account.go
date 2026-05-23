package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CartItem struct {
	ProductID *uuid.UUID `json:"productId,omitempty"`
	Slug      string     `json:"slug"`
	Title     string     `json:"title"`
	SKU       string     `json:"sku"`
	Price     float64    `json:"price"`
	Quantity  int        `json:"quantity"`
}

type CustomerOrder struct {
	ID          uuid.UUID `json:"id"`
	OrderNumber string    `json:"orderNumber"`
	Status      string    `json:"status"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CustomerLead struct {
	ID        uuid.UUID `json:"id"`
	Status    string    `json:"status"`
	LeadType  string    `json:"leadType"`
	Name      *string   `json:"name,omitempty"`
	Phone     string    `json:"phone"`
	CeilingSlug *string `json:"ceilingSlug,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) AdminEmailExists(ctx context.Context, email string) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `SELECT 1 FROM admins WHERE email = $1 LIMIT 1`, email).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) ListOrdersByCustomer(ctx context.Context, customerID uuid.UUID, limit int) ([]CustomerOrder, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.Pool.Query(ctx, `
SELECT id, order_number, status, total_amount, created_at
FROM orders WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2`, customerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CustomerOrder
	for rows.Next() {
		var o CustomerOrder
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) ListLeadsByCustomer(ctx context.Context, customerID uuid.UUID, limit int) ([]CustomerLead, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.Pool.Query(ctx, `
SELECT id, status, lead_type, name, phone, ceiling_slug, created_at
FROM leads WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2`, customerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CustomerLead
	for rows.Next() {
		var l CustomerLead
		if err := rows.Scan(&l.ID, &l.Status, &l.LeadType, &l.Name, &l.Phone, &l.CeilingSlug, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) GetCustomerCart(ctx context.Context, customerID uuid.UUID) ([]CartItem, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT product_id, slug, title, sku, price, quantity
FROM customer_cart_items WHERE customer_id = $1 ORDER BY updated_at DESC`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CartItem
	for rows.Next() {
		var it CartItem
		if err := rows.Scan(&it.ProductID, &it.Slug, &it.Title, &it.SKU, &it.Price, &it.Quantity); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) ReplaceCustomerCart(ctx context.Context, customerID uuid.UUID, items []CartItem) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM customer_cart_items WHERE customer_id = $1`, customerID); err != nil {
		return err
	}
	for _, it := range items {
		if it.Quantity < 1 {
			continue
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO customer_cart_items (customer_id, product_id, slug, title, sku, price, quantity)
VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			customerID, it.ProductID, it.Slug, it.Title, it.SKU, it.Price, it.Quantity); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// MergeCustomerCart объединяет гостевую корзину с сохранённой (суммирует quantity по slug).
func (s *Store) MergeCustomerCart(ctx context.Context, customerID uuid.UUID, incoming []CartItem) ([]CartItem, error) {
	existing, err := s.GetCustomerCart(ctx, customerID)
	if err != nil {
		return nil, err
	}
	bySlug := map[string]CartItem{}
	for _, it := range existing {
		bySlug[it.Slug] = it
	}
	for _, it := range incoming {
		if it.Quantity < 1 {
			continue
		}
		if cur, ok := bySlug[it.Slug]; ok {
			cur.Quantity += it.Quantity
			if it.Title != "" {
				cur.Title = it.Title
			}
			if it.Price > 0 {
				cur.Price = it.Price
			}
			bySlug[it.Slug] = cur
		} else {
			bySlug[it.Slug] = it
		}
	}
	merged := make([]CartItem, 0, len(bySlug))
	for _, it := range bySlug {
		merged = append(merged, it)
	}
	if err := s.ReplaceCustomerCart(ctx, customerID, merged); err != nil {
		return nil, err
	}
	return merged, nil
}
