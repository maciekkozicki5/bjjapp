package catalog

import "github.com/google/uuid"

// --- Query params ---

type ListPositionsParams struct {
	GiNogi string // "gi", "nogi", "both", or "" for all
}

type ListTechniquesParams struct {
	PositionID uuid.UUID
	GiNogi     string
	Page       int
	PageSize   int
}

// --- Responses ---

type PositionResponse struct {
	ID           uuid.UUID          `json:"id"`
	Name         string             `json:"name"`
	Pillar       string             `json:"pillar"`
	GiNogi       string             `json:"gi_nogi"`
	Level        int                `json:"level"`
	DisplayOrder int                `json:"display_order"`
	Children     []PositionResponse `json:"children,omitempty"`
}

type TechniqueResponse struct {
	ID                  uuid.UUID `json:"id"`
	PositionID          uuid.UUID `json:"position_id"`
	Name                string    `json:"name"`
	Description         *string   `json:"description,omitempty"`
	GiNogi              string    `json:"gi_nogi"`
	YoutubeURL          *string   `json:"youtube_url,omitempty"`
	YoutubeTimestampSec *int      `json:"youtube_timestamp_sec,omitempty"`
}

type PaginatedTechniques struct {
	Items    []TechniqueResponse `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	HasMore  bool                `json:"has_more"`
}
