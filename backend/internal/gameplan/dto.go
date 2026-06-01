package gameplan

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

type CreateGameplanRequest struct {
	PositionID uuid.UUID `json:"position_id"`
	Title      string    `json:"title"`
}

type AddNodeRequest struct {
	TechniqueAID uuid.UUID `json:"technique_a_id"`
	ConditionB   string    `json:"condition_b"`
	TechniqueCID uuid.UUID `json:"technique_c_id"`
}

// --- Responses ---

type GameplanResponse struct {
	ID         uuid.UUID      `json:"id"`
	PositionID uuid.UUID      `json:"position_id"`
	Title      string         `json:"title"`
	CreatedAt  time.Time      `json:"created_at"`
	Nodes      []NodeResponse `json:"nodes,omitempty"`
}

type NodeResponse struct {
	ID           uuid.UUID          `json:"id"`
	NodeOrder    int                `json:"node_order"`
	TechniqueA   TechniqueSummary   `json:"technique_a"`
	ConditionB   string             `json:"condition_b"`
	TechniqueC   TechniqueSummary   `json:"technique_c"`
}

// TechniqueSummary is a lightweight technique representation used inside nodes.
// We embed the name so the client doesn't need a second request.
type TechniqueSummary struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	PositionName string    `json:"position_name"`
	GiNogi       string    `json:"gi_nogi"`
}

// TechniqueSearchResult extends the catalog response with a relevance hint.
type TechniqueSearchResult struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	PositionID   uuid.UUID `json:"position_id"`
	PositionName string    `json:"position_name"`
	GiNogi       string    `json:"gi_nogi"`
	SamePosition bool      `json:"same_position"` // true = same position as gameplan
}
