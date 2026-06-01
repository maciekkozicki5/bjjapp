package domain

import (
	"time"

	"github.com/google/uuid"
)

// SessionMode represents Gi or No-Gi training.
type SessionMode string

const (
	SessionModeGi   SessionMode = "gi"
	SessionModeNogi SessionMode = "nogi"
)

// SessionContext represents the type of training session.
type SessionContext string

const (
	SessionContextClass    SessionContext = "class"
	SessionContextSparring SessionContext = "sparring"
	SessionContextOpenMat  SessionContext = "open_mat"
	SessionContextSeminar  SessionContext = "seminar"
)

// EntryType represents what happened in a session entry.
type EntryType string

const (
	EntryTypeHit          EntryType = "hit"
	EntryTypeTappedOut    EntryType = "tapped_out"
	EntryTypeGotTapped    EntryType = "got_tapped"
	EntryTypeLostPosition EntryType = "lost_position"
	EntryTypeEscaped      EntryType = "escaped"
)

// TrainingSession represents a single training session.
type TrainingSession struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	SessionDate time.Time
	Mode        SessionMode
	Context     SessionContext
	Notes       *string
	CreatedAt   time.Time
}

// SessionEntry represents a single event within a training session.
type SessionEntry struct {
	ID          uuid.UUID
	SessionID   uuid.UUID
	EntryType   EntryType
	TechniqueID *uuid.UUID
	PositionID  *uuid.UUID
	PartnerID   *uuid.UUID
	Note        *string
	CreatedAt   time.Time
}

// SparringPartner represents a training partner known to a user.
type SparringPartner struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Academy   *string
	CreatedAt time.Time
}
