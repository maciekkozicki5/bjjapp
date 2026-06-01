package auth

import "github.com/google/uuid"

type RegisterRequest struct {
	Email          string   `json:"email"`
	Password       string   `json:"password"`
	Age            *int     `json:"age,omitempty"`
	WeightKg       *float64 `json:"weight_kg,omitempty"`
	BeltRank       string   `json:"belt_rank"`
	Stripes        int      `json:"stripes"`
	Academy        *string  `json:"academy,omitempty"`
	PreferredStyle string   `json:"preferred_style"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken string       `json:"access_token"`
	User        UserResponse `json:"user"`
}

type UserResponse struct {
	ID             uuid.UUID `json:"id"`
	Email          string    `json:"email"`
	BeltRank       string    `json:"belt_rank"`
	Stripes        int       `json:"stripes"`
	PreferredStyle string    `json:"preferred_style"`
}
