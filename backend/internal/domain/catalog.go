package domain

import (
	"time"

	"github.com/google/uuid"
)

// GiNogi represents training style for a position or technique.
type GiNogi string

const (
	GiNogiGi   GiNogi = "gi"
	GiNogiNogi GiNogi = "nogi"
	GiNogiBoth GiNogi = "both"
)

// Pillar represents the top-level position category.
type Pillar string

const (
	PillarStanding Pillar = "standing"
	PillarGround   Pillar = "ground"
)

// Position represents a BJJ position in the hierarchy.
type Position struct {
	ID           uuid.UUID
	ParentID     *uuid.UUID
	Name         string
	Pillar       Pillar
	GiNogi       GiNogi
	Level        int
	DisplayOrder int
	Children     []*Position // Built in-memory, not stored in DB
}

// Technique represents a BJJ technique belonging to a position.
type Technique struct {
	ID                  uuid.UUID
	PositionID          uuid.UUID
	Name                string
	Description         *string
	GiNogi              GiNogi
	YoutubeURL          *string
	YoutubeTimestampSec *int
	CreatedAt           time.Time
}
