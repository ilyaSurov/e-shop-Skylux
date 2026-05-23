package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LeadProfessionalAsset — файл, прикреплённый специалистом к заявке (чертёж, смета и т.д.).
type LeadProfessionalAsset struct {
	ID               uuid.UUID `json:"id"`
	LeadID           uuid.UUID `json:"leadId"`
	Kind             string    `json:"kind"`
	Title            string    `json:"title"`
	FilePath         string    `json:"filePath"`
	CreatedAt        time.Time `json:"createdAt"`
	LeadName         *string   `json:"leadName,omitempty"`
	LeadPhone        string    `json:"leadPhone,omitempty"`
	LeadAddress      *string   `json:"leadAddress,omitempty"`
}

// ProLeadListItem — заявка в списке кабинета профессионала.
type ProLeadListItem struct {
	ID                uuid.UUID  `json:"id"`
	Status            string     `json:"status"`
	LeadType          string     `json:"leadType"`
	Name              *string    `json:"name,omitempty"`
	Phone             string     `json:"phone"`
	Address           *string    `json:"address,omitempty"`
	Urgent            bool       `json:"urgent"`
	PreferredTime     *string    `json:"preferredTime,omitempty"`
	VisitScheduledAt  *time.Time `json:"visitScheduledAt,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
}

// ProDashboardStats — агрегаты для обзорной страницы /pro/dashboard.
type ProDashboardStats struct {
	AssignedTotal int            `json:"assignedTotal"`
	ByStatus      map[string]int `json:"byStatus"`
	UpcomingVisits int           `json:"upcomingVisits"`
}

func listLeadsForProfessional(ctx context.Context, pool *pgxpool.Pool, proID uuid.UUID) ([]ProLeadListItem, error) {
	rows, err := pool.Query(ctx, `
SELECT id, status, lead_type, name, phone, address, urgent, preferred_time, visit_scheduled_at, created_at
FROM leads
WHERE assigned_professional_id = $1
ORDER BY visit_scheduled_at ASC NULLS LAST, urgent DESC, created_at DESC`, proID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProLeadListItem
	for rows.Next() {
		var it ProLeadListItem
		if err := rows.Scan(&it.ID, &it.Status, &it.LeadType, &it.Name, &it.Phone, &it.Address,
			&it.Urgent, &it.PreferredTime, &it.VisitScheduledAt, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func proDashboardStats(ctx context.Context, pool *pgxpool.Pool, proID uuid.UUID) (*ProDashboardStats, error) {
	row := pool.QueryRow(ctx, `
SELECT
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE status = 'new')::int,
  COUNT(*) FILTER (WHERE status = 'contacted')::int,
  COUNT(*) FILTER (WHERE status = 'scheduled')::int,
  COUNT(*) FILTER (WHERE status = 'done')::int,
  COUNT(*) FILTER (WHERE status = 'cancelled')::int,
  COUNT(*) FILTER (
    WHERE visit_scheduled_at IS NOT NULL
      AND visit_scheduled_at >= now()
      AND status IN ('scheduled', 'contacted')
  )::int
FROM leads WHERE assigned_professional_id = $1`, proID)
	var total, n, c, sch, d, canc, upcoming int
	if err := row.Scan(&total, &n, &c, &sch, &d, &canc, &upcoming); err != nil {
		return nil, err
	}
	return &ProDashboardStats{
		AssignedTotal: total,
		ByStatus: map[string]int{
			"new":        n,
			"contacted":  c,
			"scheduled":  sch,
			"done":       d,
			"cancelled":  canc,
		},
		UpcomingVisits: upcoming,
	}, nil
}

// PatchLeadByProfessional обновляет статус и/или время визита только если заявка назначена на proID.
func patchLeadByProfessional(ctx context.Context, pool *pgxpool.Pool, leadID, proID uuid.UUID, status *string, visitMode int, visit *time.Time) (int64, error) {
	if status == nil && visitMode == 0 {
		return 0, errors.New("nothing to patch")
	}
	args := []any{leadID, proID}
	q := `UPDATE leads SET updated_at = now()`
	idx := 3
	if status != nil {
		q += fmt.Sprintf(`, status = $%d::lead_status`, idx)
		args = append(args, *status)
		idx++
	}
	if visitMode == 1 && visit != nil {
		q += fmt.Sprintf(`, visit_scheduled_at = $%d`, idx)
		args = append(args, *visit)
		idx++
	} else if visitMode == 2 {
		q += `, visit_scheduled_at = NULL`
	}
	q += ` WHERE id = $1 AND assigned_professional_id = $2`
	res, err := pool.Exec(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func listLeadProAssets(ctx context.Context, pool *pgxpool.Pool, leadID, proID uuid.UUID) ([]LeadProfessionalAsset, error) {
	rows, err := pool.Query(ctx, `
SELECT a.id, a.lead_id, a.kind::text, a.title, a.file_path, a.created_at
FROM lead_professional_assets a
JOIN leads l ON l.id = a.lead_id
WHERE a.lead_id = $1 AND l.assigned_professional_id = $2
ORDER BY a.created_at DESC`, leadID, proID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLeadProfessionalAssets(rows)
}

func listAllProAssets(ctx context.Context, pool *pgxpool.Pool, proID uuid.UUID, kind *string) ([]LeadProfessionalAsset, error) {
	q := `
SELECT a.id, a.lead_id, a.kind::text, a.title, a.file_path, a.created_at,
       l.name, l.phone, l.address
FROM lead_professional_assets a
JOIN leads l ON l.id = a.lead_id
WHERE l.assigned_professional_id = $1`
	args := []any{proID}
	if kind != nil && strings.TrimSpace(*kind) != "" {
		q += ` AND a.kind = $2::professional_asset_kind`
		args = append(args, strings.TrimSpace(*kind))
	}
	q += ` ORDER BY a.created_at DESC`
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeadProfessionalAsset
	for rows.Next() {
		var a LeadProfessionalAsset
		if err := rows.Scan(&a.ID, &a.LeadID, &a.Kind, &a.Title, &a.FilePath, &a.CreatedAt,
			&a.LeadName, &a.LeadPhone, &a.LeadAddress); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func scanLeadProfessionalAssets(rows pgx.Rows) ([]LeadProfessionalAsset, error) {
	var out []LeadProfessionalAsset
	for rows.Next() {
		var a LeadProfessionalAsset
		if err := rows.Scan(&a.ID, &a.LeadID, &a.Kind, &a.Title, &a.FilePath, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func insertLeadProAsset(ctx context.Context, pool *pgxpool.Pool, leadID, proID uuid.UUID, kind, title, filePath string) (uuid.UUID, error) {
	var id uuid.UUID
	err := pool.QueryRow(ctx, `
INSERT INTO lead_professional_assets (lead_id, professional_id, kind, title, file_path)
VALUES ($1, $2, $3::professional_asset_kind, $4, $5)
RETURNING id`, leadID, proID, kind, title, filePath).Scan(&id)
	return id, err
}

func deleteLeadProAsset(ctx context.Context, pool *pgxpool.Pool, assetID, proID uuid.UUID) (int64, error) {
	res, err := pool.Exec(ctx, `
DELETE FROM lead_professional_assets WHERE id = $1 AND professional_id = $2`, assetID, proID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func leadAssignedTo(ctx context.Context, pool *pgxpool.Pool, leadID, proID uuid.UUID) (bool, error) {
	row := pool.QueryRow(ctx, `
SELECT assigned_professional_id FROM leads WHERE id = $1`, leadID)
	var a *uuid.UUID
	if err := row.Scan(&a); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return a != nil && *a == proID, nil
}

// Exported wrappers on Store

func (s *Store) ListLeadsForProfessional(ctx context.Context, proID uuid.UUID) ([]ProLeadListItem, error) {
	return listLeadsForProfessional(ctx, s.Pool, proID)
}

func (s *Store) ProDashboardStats(ctx context.Context, proID uuid.UUID) (*ProDashboardStats, error) {
	return proDashboardStats(ctx, s.Pool, proID)
}

func (s *Store) PatchLeadByProfessional(ctx context.Context, leadID, proID uuid.UUID, status *string, visitMode int, visit *time.Time) (int64, error) {
	return patchLeadByProfessional(ctx, s.Pool, leadID, proID, status, visitMode, visit)
}

func (s *Store) ListLeadProAssets(ctx context.Context, leadID, proID uuid.UUID) ([]LeadProfessionalAsset, error) {
	return listLeadProAssets(ctx, s.Pool, leadID, proID)
}

func (s *Store) ListAllProAssets(ctx context.Context, proID uuid.UUID, kind *string) ([]LeadProfessionalAsset, error) {
	return listAllProAssets(ctx, s.Pool, proID, kind)
}

func (s *Store) InsertLeadProAsset(ctx context.Context, leadID, proID uuid.UUID, kind, title, filePath string) (uuid.UUID, error) {
	return insertLeadProAsset(ctx, s.Pool, leadID, proID, kind, title, filePath)
}

func (s *Store) DeleteLeadProAsset(ctx context.Context, assetID, proID uuid.UUID) (int64, error) {
	return deleteLeadProAsset(ctx, s.Pool, assetID, proID)
}

func (s *Store) LeadAssignedToProfessional(ctx context.Context, leadID, proID uuid.UUID) (bool, error) {
	return leadAssignedTo(ctx, s.Pool, leadID, proID)
}
