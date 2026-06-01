package domain

import (
	"time"

	"github.com/google/uuid"
)

// Gameplan represents a positional fight plan for a specific position.
type Gameplan struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	PositionID uuid.UUID
	Title      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// GameplanNode represents a single A→B→C decision chain within a gameplan.
type GameplanNode struct {
	ID             uuid.UUID
	GameplanID     uuid.UUID
	NodeOrder      int
	TechniqueAID   uuid.UUID
	ConditionB     string
	TechniqueCID   uuid.UUID
}
