package domain

import (
	"time"

	"github.com/google/uuid"
)

// BeltRank represents a BJJ belt.
type BeltRank string

const (
	BeltWhite  BeltRank = "white"
	BeltBlue   BeltRank = "blue"
	BeltPurple BeltRank = "purple"
	BeltBrown  BeltRank = "brown"
	BeltBlack  BeltRank = "black"
)

// Style represents the training style preference.
type Style string

const (
	StyleGi   Style = "gi"
	StyleNogi Style = "nogi"
	StyleBoth Style = "both"
)

// SubscriptionStatus represents the user's subscription tier.
type SubscriptionStatus string

const (
	SubscriptionFree    SubscriptionStatus = "free"
	SubscriptionPremium SubscriptionStatus = "premium"
)

// User is the core domain type.
// It contains no JSON tags, no DB tags — it is the pure business object.
type User struct {
	ID                 uuid.UUID
	Email              string
	PasswordHash       string
	Age                *int
	BeltRank           BeltRank
	Stripes            int
	Academy            *string
	WeightKg           *float64
	PreferredStyle     Style
	SubscriptionStatus SubscriptionStatus
	EmailVerified      bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
