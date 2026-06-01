package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"
)

// Repository defines the data access contract for auth.
// The service depends on this interface — never on the concrete type.
type Repository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	FindUserByEmail(ctx context.Context, email string) (*domain.User, error)
}

type postgresRepository struct {
	db *pgxpool.Pool
}

// NewRepository creates a PostgreSQL-backed auth repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateUser(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO auth.users (
			id, email, password_hash, age, belt_rank, stripes,
			academy, weight_kg, preferred_style
		) VALUES (
			$1, LOWER($2), $3, $4, $5, $6, $7, $8, $9
		)
	`
	_, err := r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Age,
		user.BeltRank,
		user.Stripes,
		user.Academy,
		user.WeightKg,
		user.PreferredStyle,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return apperr.ErrEmailAlreadyTaken
		}
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *postgresRepository) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT
			id, email, password_hash, age, belt_rank, stripes,
			academy, weight_kg, preferred_style,
			subscription_status, email_verified, created_at, updated_at
		FROM auth.users
		WHERE email = LOWER($1)
	`

	user := &domain.User{}
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Age,
		&user.BeltRank,
		&user.Stripes,
		&user.Academy,
		&user.WeightKg,
		&user.PreferredStyle,
		&user.SubscriptionStatus,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrUserNotFound
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return user, nil
}

// isUniqueViolation checks if a pgx error is a PostgreSQL unique constraint violation (23505).
func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
