package training

import (
	"time"

	"github.com/google/uuid"
)

// --- Session requests ---

type CreateSessionRequest struct {
	SessionDate string  `json:"session_date"` // "2026-05-29"
	Mode        string  `json:"mode"`
	Context     string  `json:"context"`
	Notes       *string `json:"notes,omitempty"`
}

type ListSessionsParams struct {
	UserID   uuid.UUID
	Page     int
	PageSize int
}

// --- Entry requests ---

type CreateEntryRequest struct {
	EntryType   string     `json:"entry_type"`
	TechniqueID *uuid.UUID `json:"technique_id,omitempty"`
	PositionID  *uuid.UUID `json:"position_id,omitempty"`
	PartnerID   *uuid.UUID `json:"partner_id,omitempty"`
	Note        *string    `json:"note,omitempty"`
}

// --- Partner requests ---

type CreatePartnerRequest struct {
	Name    string  `json:"name"`
	Academy *string `json:"academy,omitempty"`
}

// --- Responses ---

type SessionResponse struct {
	ID          uuid.UUID `json:"id"`
	SessionDate string    `json:"session_date"`
	Mode        string    `json:"mode"`
	Context     string    `json:"context"`
	Notes       *string   `json:"notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type SessionWithEntriesResponse struct {
	SessionResponse
	Entries []EntryResponse `json:"entries"`
}

type EntryResponse struct {
	ID          uuid.UUID  `json:"id"`
	EntryType   string     `json:"entry_type"`
	TechniqueID *uuid.UUID `json:"technique_id,omitempty"`
	PositionID  *uuid.UUID `json:"position_id,omitempty"`
	PartnerID   *uuid.UUID `json:"partner_id,omitempty"`
	Note        *string    `json:"note,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type PartnerResponse struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Academy *string   `json:"academy,omitempty"`
}

type PaginatedSessions struct {
	Items    []SessionResponse `json:"items"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	HasMore  bool              `json:"has_more"`
}
