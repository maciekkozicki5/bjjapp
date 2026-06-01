package gameplan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"
)

// Repository defines the data access contract for gameplans.
type Repository interface {
	CreateGameplan(ctx context.Context, g *domain.Gameplan) error
	GetGameplanByID(ctx context.Context, id uuid.UUID) (*domain.Gameplan, error)
	ListGameplans(ctx context.Context, userID uuid.UUID) ([]*domain.Gameplan, error)

	AddNode(ctx context.Context, node *domain.GameplanNode) error
	ListNodes(ctx context.Context, gameplanID uuid.UUID) ([]*domain.GameplanNode, error)
	DeleteNode(ctx context.Context, nodeID uuid.UUID) error
	GetNextNodeOrder(ctx context.Context, gameplanID uuid.UUID) (int, error)

	// Search techniques with position-aware ranking
	SearchTechniques(ctx context.Context, query string, priorityPositionID uuid.UUID) ([]TechniqueSearchResult, error)

	// Fetch technique summaries for node enrichment
	GetTechniqueSummary(ctx context.Context, id uuid.UUID) (*TechniqueSummary, error)
}

type postgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateGameplan(ctx context.Context, g *domain.Gameplan) error {
	query := `
		INSERT INTO gameplan.plans (id, user_id, position_id, title)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(ctx, query, g.ID, g.UserID, g.PositionID, g.Title).
		Scan(&g.CreatedAt, &g.UpdatedAt)
}

func (r *postgresRepository) GetGameplanByID(ctx context.Context, id uuid.UUID) (*domain.Gameplan, error) {
	g := &domain.Gameplan{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, position_id, title, created_at, updated_at
		FROM gameplan.plans WHERE id = $1
	`, id).Scan(&g.ID, &g.UserID, &g.PositionID, &g.Title, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrGameplanNotFound
		}
		return nil, fmt.Errorf("get gameplan: %w", err)
	}
	return g, nil
}

func (r *postgresRepository) ListGameplans(ctx context.Context, userID uuid.UUID) ([]*domain.Gameplan, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, position_id, title, created_at, updated_at
		FROM gameplan.plans
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list gameplans: %w", err)
	}
	defer rows.Close()

	var gameplans []*domain.Gameplan
	for rows.Next() {
		g := &domain.Gameplan{}
		if err := rows.Scan(
			&g.ID, &g.UserID, &g.PositionID, &g.Title, &g.CreatedAt, &g.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan gameplan: %w", err)
		}
		gameplans = append(gameplans, g)
	}
	return gameplans, rows.Err()
}

func (r *postgresRepository) AddNode(ctx context.Context, n *domain.GameplanNode) error {
	query := `
		INSERT INTO gameplan.nodes (id, plan_id, node_order, technique_a_id, condition_b, technique_c_id)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		n.ID, n.GameplanID, n.NodeOrder,
		n.TechniqueAID, n.ConditionB, n.TechniqueCID,
	)
	if err != nil {
		return fmt.Errorf("add node: %w", err)
	}
	return nil
}

func (r *postgresRepository) ListNodes(ctx context.Context, gameplanID uuid.UUID) ([]*domain.GameplanNode, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, plan_id, node_order, technique_a_id, condition_b, technique_c_id
		FROM gameplan.nodes
		WHERE plan_id = $1
		ORDER BY node_order ASC
	`, gameplanID)
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	defer rows.Close()

	var nodes []*domain.GameplanNode
	for rows.Next() {
		n := &domain.GameplanNode{}
		if err := rows.Scan(
			&n.ID, &n.GameplanID, &n.NodeOrder,
			&n.TechniqueAID, &n.ConditionB, &n.TechniqueCID,
		); err != nil {
			return nil, fmt.Errorf("scan node: %w", err)
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

func (r *postgresRepository) DeleteNode(ctx context.Context, nodeID uuid.UUID) error {
	result, err := r.db.Exec(ctx,
		`DELETE FROM gameplan.nodes WHERE id = $1`, nodeID,
	)
	if err != nil {
		return fmt.Errorf("delete node: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperr.ErrNodeNotFound
	}
	return nil
}

// GetNextNodeOrder returns the next available order number for a gameplan.
func (r *postgresRepository) GetNextNodeOrder(ctx context.Context, gameplanID uuid.UUID) (int, error) {
	var max int
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(MAX(node_order), 0) + 1
		FROM gameplan.nodes
		WHERE plan_id = $1
	`, gameplanID).Scan(&max)
	if err != nil {
		return 0, fmt.Errorf("get next node order: %w", err)
	}
	return max, nil
}

// SearchTechniques performs a case-insensitive search across all techniques.
// Results from the priority position appear first, then everything else alphabetically.
func (r *postgresRepository) SearchTechniques(ctx context.Context, query string, priorityPositionID uuid.UUID) ([]TechniqueSearchResult, error) {
	// ILIKE for case-insensitive search
	// ORDER BY: same position first, then alphabetical
	sql := `
		SELECT
			t.id,
			t.name,
			t.position_id,
			p.name  AS position_name,
			t.gi_nogi,
			(t.position_id = $2) AS same_position
		FROM catalog.techniques t
		JOIN catalog.positions p ON p.id = t.position_id
		WHERE t.name ILIKE '%' || $1 || '%'
		ORDER BY
			(t.position_id = $2) DESC,
			t.name ASC
		LIMIT 30
	`

	rows, err := r.db.Query(ctx, sql, query, priorityPositionID)
	if err != nil {
		return nil, fmt.Errorf("search techniques: %w", err)
	}
	defer rows.Close()

	var results []TechniqueSearchResult
	for rows.Next() {
		var res TechniqueSearchResult
		if err := rows.Scan(
			&res.ID, &res.Name, &res.PositionID,
			&res.PositionName, &res.GiNogi, &res.SamePosition,
		); err != nil {
			return nil, fmt.Errorf("scan technique search result: %w", err)
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// GetTechniqueSummary fetches a lightweight technique + position name for node enrichment.
func (r *postgresRepository) GetTechniqueSummary(ctx context.Context, id uuid.UUID) (*TechniqueSummary, error) {
	s := &TechniqueSummary{}
	err := r.db.QueryRow(ctx, `
		SELECT t.id, t.name, p.name AS position_name, t.gi_nogi
		FROM catalog.techniques t
		JOIN catalog.positions p ON p.id = t.position_id
		WHERE t.id = $1
	`, id).Scan(&s.ID, &s.Name, &s.PositionName, &s.GiNogi)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrTechniqueNotFound
		}
		return nil, fmt.Errorf("get technique summary: %w", err)
	}
	return s, nil
}
