package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type FaqItem struct {
	ID        uuid.UUID `json:"id"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	SortOrder int       `json:"sortOrder"`
	Visible   bool      `json:"visible"`
}

func (s *Store) ListFaq(ctx context.Context) ([]FaqItem, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, question, answer, sort_order, visible
FROM faq_items WHERE visible = true ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaqRows(rows)
}

func (s *Store) ListFaqAdmin(ctx context.Context) ([]FaqItem, error) {
	rows, err := s.Pool.Query(ctx, `
SELECT id, question, answer, sort_order, visible
FROM faq_items ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaqRows(rows)
}

func scanFaqRows(rows pgx.Rows) ([]FaqItem, error) {
	var out []FaqItem
	for rows.Next() {
		var f FaqItem
		if err := rows.Scan(&f.ID, &f.Question, &f.Answer, &f.SortOrder, &f.Visible); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) UpsertFaq(ctx context.Context, id *uuid.UUID, question, answer string, sortOrder int, visible bool) (uuid.UUID, error) {
	if id == nil {
		newID := uuid.New()
		_, err := s.Pool.Exec(ctx, `
INSERT INTO faq_items (id, question, answer, sort_order, visible)
VALUES ($1, $2, $3, $4, $5)`, newID, question, answer, sortOrder, visible)
		return newID, err
	}
	_, err := s.Pool.Exec(ctx, `
UPDATE faq_items SET question = $2, answer = $3, sort_order = $4, visible = $5, updated_at = now()
WHERE id = $1`, *id, question, answer, sortOrder, visible)
	return *id, err
}

func (s *Store) DeleteFaq(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM faq_items WHERE id = $1`, id)
	return err
}
