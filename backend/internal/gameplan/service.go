package gameplan

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"
)

// Service defines the business logic contract for gameplans.
type Service interface {
	SearchTechniques(ctx context.Context, query string, priorityPositionID uuid.UUID) ([]TechniqueSearchResult, error)

	CreateGameplan(ctx context.Context, userID uuid.UUID, req CreateGameplanRequest) (*GameplanResponse, error)
	ListGameplans(ctx context.Context, userID uuid.UUID) ([]GameplanResponse, error)
	GetGameplan(ctx context.Context, userID, gameplanID uuid.UUID) (*GameplanResponse, error)

	AddNode(ctx context.Context, userID, gameplanID uuid.UUID, req AddNodeRequest) (*NodeResponse, error)
	DeleteNode(ctx context.Context, userID, gameplanID, nodeID uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// SearchTechniques delegates to the repository.
// Business rule: results from the priority position come first.
func (s *service) SearchTechniques(ctx context.Context, query string, priorityPositionID uuid.UUID) ([]TechniqueSearchResult, error) {
	if len(query) < 2 {
		return nil, fmt.Errorf("%w: search query must be at least 2 characters", apperr.ErrValidation)
	}
	return s.repo.SearchTechniques(ctx, query, priorityPositionID)
}

func (s *service) CreateGameplan(ctx context.Context, userID uuid.UUID, req CreateGameplanRequest) (*GameplanResponse, error) {
	if err := validateCreateGameplan(req); err != nil {
		return nil, err
	}

	g := &domain.Gameplan{
		ID:         uuid.New(),
		UserID:     userID,
		PositionID: req.PositionID,
		Title:      req.Title,
	}

	if err := s.repo.CreateGameplan(ctx, g); err != nil {
		return nil, err
	}

	return &GameplanResponse{
		ID:         g.ID,
		PositionID: g.PositionID,
		Title:      g.Title,
		CreatedAt:  g.CreatedAt,
		Nodes:      []NodeResponse{},
	}, nil
}

func (s *service) ListGameplans(ctx context.Context, userID uuid.UUID) ([]GameplanResponse, error) {
	gameplans, err := s.repo.ListGameplans(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]GameplanResponse, len(gameplans))
	for i, g := range gameplans {
		result[i] = GameplanResponse{
			ID:         g.ID,
			PositionID: g.PositionID,
			Title:      g.Title,
			CreatedAt:  g.CreatedAt,
		}
	}
	return result, nil
}

func (s *service) GetGameplan(ctx context.Context, userID, gameplanID uuid.UUID) (*GameplanResponse, error) {
	g, err := s.repo.GetGameplanByID(ctx, gameplanID)
	if err != nil {
		return nil, err
	}

	if g.UserID != userID {
		return nil, apperr.ErrUnauthorized
	}

	nodes, err := s.repo.ListNodes(ctx, gameplanID)
	if err != nil {
		return nil, err
	}

	// Enrich each node with technique names — one batch of lookups
	enriched, err := s.enrichNodes(ctx, nodes)
	if err != nil {
		return nil, err
	}

	return &GameplanResponse{
		ID:         g.ID,
		PositionID: g.PositionID,
		Title:      g.Title,
		CreatedAt:  g.CreatedAt,
		Nodes:      enriched,
	}, nil
}

func (s *service) AddNode(ctx context.Context, userID, gameplanID uuid.UUID, req AddNodeRequest) (*NodeResponse, error) {
	if err := validateAddNode(req); err != nil {
		return nil, err
	}

	// Ownership check
	g, err := s.repo.GetGameplanByID(ctx, gameplanID)
	if err != nil {
		return nil, err
	}
	if g.UserID != userID {
		return nil, apperr.ErrUnauthorized
	}

	// Verify both techniques exist
	techA, err := s.repo.GetTechniqueSummary(ctx, req.TechniqueAID)
	if err != nil {
		return nil, fmt.Errorf("technique_a: %w", err)
	}
	techC, err := s.repo.GetTechniqueSummary(ctx, req.TechniqueCID)
	if err != nil {
		return nil, fmt.Errorf("technique_c: %w", err)
	}

	order, err := s.repo.GetNextNodeOrder(ctx, gameplanID)
	if err != nil {
		return nil, err
	}

	node := &domain.GameplanNode{
		ID:           uuid.New(),
		GameplanID:   gameplanID,
		NodeOrder:    order,
		TechniqueAID: req.TechniqueAID,
		ConditionB:   req.ConditionB,
		TechniqueCID: req.TechniqueCID,
	}

	if err := s.repo.AddNode(ctx, node); err != nil {
		return nil, err
	}

	return &NodeResponse{
		ID:        node.ID,
		NodeOrder: node.NodeOrder,
		TechniqueA: *techA,
		ConditionB: node.ConditionB,
		TechniqueC: *techC,
	}, nil
}

func (s *service) DeleteNode(ctx context.Context, userID, gameplanID, nodeID uuid.UUID) error {
	// Ownership check via gameplan
	g, err := s.repo.GetGameplanByID(ctx, gameplanID)
	if err != nil {
		return err
	}
	if g.UserID != userID {
		return apperr.ErrUnauthorized
	}

	return s.repo.DeleteNode(ctx, nodeID)
}

// enrichNodes fetches technique summaries for all nodes.
// Uses a local cache to avoid duplicate DB hits when the same technique
// appears in multiple nodes (e.g. Kimura used as both A and C).
func (s *service) enrichNodes(ctx context.Context, nodes []*domain.GameplanNode) ([]NodeResponse, error) {
	cache := make(map[uuid.UUID]*TechniqueSummary)

	lookup := func(id uuid.UUID) (*TechniqueSummary, error) {
		if t, ok := cache[id]; ok {
			return t, nil
		}
		t, err := s.repo.GetTechniqueSummary(ctx, id)
		if err != nil {
			return nil, err
		}
		cache[id] = t
		return t, nil
	}

	result := make([]NodeResponse, len(nodes))
	for i, n := range nodes {
		techA, err := lookup(n.TechniqueAID)
		if err != nil {
			return nil, err
		}
		techC, err := lookup(n.TechniqueCID)
		if err != nil {
			return nil, err
		}
		result[i] = NodeResponse{
			ID:         n.ID,
			NodeOrder:  n.NodeOrder,
			TechniqueA: *techA,
			ConditionB: n.ConditionB,
			TechniqueC: *techC,
		}
	}
	return result, nil
}

// --- Validation ---

func validateCreateGameplan(req CreateGameplanRequest) error {
	if req.PositionID == uuid.Nil {
		return fmt.Errorf("%w: position_id is required", apperr.ErrValidation)
	}
	if req.Title == "" {
		return fmt.Errorf("%w: title is required", apperr.ErrValidation)
	}
	return nil
}

func validateAddNode(req AddNodeRequest) error {
	if req.TechniqueAID == uuid.Nil {
		return fmt.Errorf("%w: technique_a_id is required", apperr.ErrValidation)
	}
	if req.ConditionB == "" {
		return fmt.Errorf("%w: condition_b is required", apperr.ErrValidation)
	}
	if req.TechniqueCID == uuid.Nil {
		return fmt.Errorf("%w: technique_c_id is required", apperr.ErrValidation)
	}
	return nil
}
