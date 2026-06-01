package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/cache"
)

const (
	positionsCacheTTL  = 1 * time.Hour
	techniquesCacheTTL = 1 * time.Hour
)

type Service interface {
	GetPositionTree(ctx context.Context, params ListPositionsParams) ([]PositionResponse, error)
	GetTechniques(ctx context.Context, params ListTechniquesParams) (*PaginatedTechniques, error)
	InvalidateCache(ctx context.Context) error
}

type service struct {
	repo  Repository
	cache cache.Cache
}

func NewService(repo Repository, c cache.Cache) Service {
	return &service{repo: repo, cache: c}
}

func (s *service) GetPositionTree(ctx context.Context, params ListPositionsParams) ([]PositionResponse, error) {
	cacheKey := fmt.Sprintf("positions:tree:%s", params.GiNogi)

	if cached, ok := s.cache.Get(ctx, cacheKey); ok {
		var result []PositionResponse
		if err := json.Unmarshal(cached, &result); err == nil {
			slog.Debug("cache hit", "key", cacheKey)
			return result, nil
		}
	}

	positions, err := s.repo.ListPositions(ctx, params.GiNogi)
	if err != nil {
		return nil, err
	}

	tree := buildTree(positions)

	if data, err := json.Marshal(tree); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data, positionsCacheTTL)
	}

	return tree, nil
}

func (s *service) GetTechniques(ctx context.Context, params ListTechniquesParams) (*PaginatedTechniques, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	cacheKey := fmt.Sprintf("techniques:%s:%s:%d:%d",
		params.PositionID, params.GiNogi, params.Page, params.PageSize,
	)

	if cached, ok := s.cache.Get(ctx, cacheKey); ok {
		var result PaginatedTechniques
		if err := json.Unmarshal(cached, &result); err == nil {
			slog.Debug("cache hit", "key", cacheKey)
			return &result, nil
		}
	}

	techniques, total, err := s.repo.ListTechniques(ctx, params)
	if err != nil {
		return nil, err
	}

	result := &PaginatedTechniques{
		Items:    mapTechniques(techniques),
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
		HasMore:  params.Page*params.PageSize < total,
	}

	if data, err := json.Marshal(result); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data, techniquesCacheTTL)
	}

	return result, nil
}

func (s *service) InvalidateCache(ctx context.Context) error {
	slog.Info("catalog cache invalidated")
	return s.cache.Flush(ctx)
}

// treeNode is an internal type used during tree construction.
// We use slices of pointers so that appending children to a parent
// mutates the actual node in the index, not a copy.
type treeNode struct {
	PositionResponse
	children []*treeNode
}

func buildTree(positions []*domain.Position) []PositionResponse {
	// Step 1: build index of all nodes as pointers
	index := make(map[uuid.UUID]*treeNode, len(positions))
	for _, p := range positions {
		index[p.ID] = &treeNode{
			PositionResponse: PositionResponse{
				ID:           p.ID,
				Name:         p.Name,
				Pillar:       string(p.Pillar),
				GiNogi:       string(p.GiNogi),
				Level:        p.Level,
				DisplayOrder: p.DisplayOrder,
			},
		}
	}

	// Step 2: wire children to parents via pointers
	var roots []*treeNode
	for _, p := range positions {
		node := index[p.ID]
		if p.ParentID == nil {
			roots = append(roots, node)
		} else if parent, ok := index[*p.ParentID]; ok {
			parent.children = append(parent.children, node)
		}
	}

	// Step 3: recursively convert to PositionResponse with children
	result := make([]PositionResponse, len(roots))
	for i, r := range roots {
		result[i] = toResponse(r)
	}
	return result
}

// toResponse recursively converts a treeNode to PositionResponse.
func toResponse(n *treeNode) PositionResponse {
	resp := n.PositionResponse
	resp.Children = make([]PositionResponse, len(n.children))
	for i, child := range n.children {
		resp.Children[i] = toResponse(child)
	}
	return resp
}

func mapTechniques(techniques []*domain.Technique) []TechniqueResponse {
	result := make([]TechniqueResponse, len(techniques))
	for i, t := range techniques {
		result[i] = TechniqueResponse{
			ID:                  t.ID,
			PositionID:          t.PositionID,
			Name:                t.Name,
			Description:         t.Description,
			GiNogi:              string(t.GiNogi),
			YoutubeURL:          t.YoutubeURL,
			YoutubeTimestampSec: t.YoutubeTimestampSec,
		}
	}
	return result
}
