package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"rolldex/backend/internal/domain"
)

// Repository defines the data access contract for the catalog.
type Repository interface {
	ListPositions(ctx context.Context, giNogi string) ([]*domain.Position, error)
	ListTechniques(ctx context.Context, params ListTechniquesParams) ([]*domain.Technique, int, error)
}

type postgresRepository struct {
	db *pgxpool.Pool
}

// NewRepository creates a PostgreSQL-backed catalog repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &postgresRepository{db: db}
}

// ListPositions fetches all positions filtered by gi_nogi.
// The tree is built in the service layer — repository returns a flat list.
func (r *postgresRepository) ListPositions(ctx context.Context, giNogi string) ([]*domain.Position, error) {
	query := `
		SELECT id, parent_id, name, pillar, gi_nogi, level, display_order
		FROM catalog.positions
		WHERE ($1 = '' OR gi_nogi = $1 OR gi_nogi = 'both')
		ORDER BY level, display_order
	`

	rows, err := r.db.Query(ctx, query, giNogi)
	if err != nil {
		return nil, fmt.Errorf("list positions: %w", err)
	}
	defer rows.Close()

	var positions []*domain.Position
	for rows.Next() {
		p := &domain.Position{}
		if err := rows.Scan(
			&p.ID,
			&p.ParentID,
			&p.Name,
			&p.Pillar,
			&p.GiNogi,
			&p.Level,
			&p.DisplayOrder,
		); err != nil {
			return nil, fmt.Errorf("scan position: %w", err)
		}
		positions = append(positions, p)
	}

	return positions, rows.Err()
}

// ListTechniques fetches paginated techniques for a given position.
// Returns the slice, total count, and error.
func (r *postgresRepository) ListTechniques(ctx context.Context, params ListTechniquesParams) ([]*domain.Technique, int, error) {
	offset := (params.Page - 1) * params.PageSize

	// Count query — same filters, no pagination
	countQuery := `
		SELECT COUNT(*)
		FROM catalog.techniques
		WHERE position_id = $1
		  AND ($2 = '' OR gi_nogi = $2 OR gi_nogi = 'both')
	`
	var total int
	if err := r.db.QueryRow(ctx, countQuery, params.PositionID, params.GiNogi).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count techniques: %w", err)
	}

	if total == 0 {
		return []*domain.Technique{}, 0, nil
	}

	// Data query — paginated
	dataQuery := `
		SELECT id, position_id, name, description, gi_nogi,
		       youtube_url, youtube_timestamp_sec, created_at
		FROM catalog.techniques
		WHERE position_id = $1
		  AND ($2 = '' OR gi_nogi = $2 OR gi_nogi = 'both')
		ORDER BY name
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, dataQuery,
		params.PositionID,
		params.GiNogi,
		params.PageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list techniques: %w", err)
	}
	defer rows.Close()

	var techniques []*domain.Technique
	for rows.Next() {
		t := &domain.Technique{}
		if err := rows.Scan(
			&t.ID,
			&t.PositionID,
			&t.Name,
			&t.Description,
			&t.GiNogi,
			&t.YoutubeURL,
			&t.YoutubeTimestampSec,
			&t.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan technique: %w", err)
		}
		techniques = append(techniques, t)
	}

	return techniques, total, rows.Err()
}
