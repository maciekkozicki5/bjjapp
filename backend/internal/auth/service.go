package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"
	"rolldex/backend/pkg/token"
)

// Service defines the business logic contract for auth.
type Service interface {
	Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)
}

type service struct {
	repo    Repository
	tokens  *token.Manager
}

// NewService creates an auth service with its dependencies injected.
func NewService(repo Repository, tokens *token.Manager) Service {
	return &service{repo: repo, tokens: tokens}
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	if err := validateRegisterRequest(req); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		ID:             uuid.New(),
		Email:          strings.ToLower(req.Email),
		PasswordHash:   string(hash),
		Age:            req.Age,
		BeltRank:       domain.BeltRank(req.BeltRank),
		Stripes:        req.Stripes,
		Academy:        req.Academy,
		WeightKg:       req.WeightKg,
		PreferredStyle: domain.Style(req.PreferredStyle),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return s.buildAuthResponse(user)
}

func (s *service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	user, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		// Mapa ErrUserNotFound → ErrInvalidCredentials
		// żeby nie ujawniać czy email istnieje
		if err == apperr.ErrUserNotFound {
			return nil, apperr.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperr.ErrInvalidCredentials
	}

	return s.buildAuthResponse(user)
}

func (s *service) buildAuthResponse(user *domain.User) (*AuthResponse, error) {
	accessToken, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &AuthResponse{
		AccessToken: accessToken,
		User: UserResponse{
			ID:             user.ID,
			Email:          user.Email,
			BeltRank:       string(user.BeltRank),
			Stripes:        user.Stripes,
			PreferredStyle: string(user.PreferredStyle),
		},
	}, nil
}

func validateRegisterRequest(req RegisterRequest) error {
	if req.Email == "" {
		return fmt.Errorf("%w: email is required", apperr.ErrValidation)
	}
	if len(req.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", apperr.ErrValidation)
	}

	validBelts := map[string]bool{
		"white": true, "blue": true, "purple": true, "brown": true, "black": true,
	}
	if !validBelts[req.BeltRank] {
		return fmt.Errorf("%w: invalid belt rank", apperr.ErrValidation)
	}

	if req.Stripes < 0 || req.Stripes > 4 {
		return fmt.Errorf("%w: stripes must be between 0 and 4", apperr.ErrValidation)
	}

	validStyles := map[string]bool{"gi": true, "nogi": true, "both": true}
	if !validStyles[req.PreferredStyle] {
		return fmt.Errorf("%w: preferred_style must be gi, nogi, or both", apperr.ErrValidation)
	}

	return nil
}
