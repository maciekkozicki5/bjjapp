package training

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"

	"github.com/google/uuid"
)

// Repository defines the data access contract for training.
type Repository interface {
	// Sessions
	CreateSession(ctx context.Context, session *domain.TrainingSession) error
	GetSessionByID(ctx context.Context, id uuid.UUID) (*domain.TrainingSession, error)
	ListSessions(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.TrainingSession, int, error)

	// Entries
	CreateEntry(ctx context.Context, entry *domain.SessionEntry) error
	ListEntriesBySession(ctx context.Context, sessionID uuid.UUID) ([]*domain.SessionEntry, error)

	// Partners
	CreatePartner(ctx context.Context, partner *domain.SparringPartner) error
	ListPartners(ctx context.Context, userID uuid.UUID) ([]*domain.SparringPartner, error)
	GetPartnerByID(ctx context.Context, id uuid.UUID) (*domain.SparringPartner, error)
}

type postgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &postgresRepository{db: db}
}

// --- Sessions ---

func (r *postgresRepository) CreateSession(ctx context.Context, s *domain.TrainingSession) error {
	query := `
		INSERT INTO training.sessions (id, user_id, session_date, mode, context, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at
	`
	return r.db.QueryRow(ctx, query,
		s.ID, s.UserID, s.SessionDate, s.Mode, s.Context, s.Notes,
	).Scan(&s.CreatedAt)
}

func (r *postgresRepository) GetSessionByID(ctx context.Context, id uuid.UUID) (*domain.TrainingSession, error) {
	query := `
		SELECT id, user_id, session_date, mode, context, notes, created_at
		FROM training.sessions
		WHERE id = $1
	`
	s := &domain.TrainingSession{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.UserID, &s.SessionDate, &s.Mode, &s.Context, &s.Notes, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrSessionNotFound
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	return s, nil
}

func (r *postgresRepository) ListSessions(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.TrainingSession, int, error) {
	offset := (page - 1) * pageSize

	var total int
	if err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM training.sessions WHERE user_id = $1`, userID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count sessions: %w", err)
	}

	if total == 0 {
		return []*domain.TrainingSession{}, 0, nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, session_date, mode, context, notes, created_at
		FROM training.sessions
		WHERE user_id = $1
		ORDER BY session_date DESC, created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*domain.TrainingSession
	for rows.Next() {
		s := &domain.TrainingSession{}
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.SessionDate, &s.Mode, &s.Context, &s.Notes, &s.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, total, rows.Err()
}

// --- Entries ---

func (r *postgresRepository) CreateEntry(ctx context.Context, e *domain.SessionEntry) error {
	query := `
		INSERT INTO training.entries (id, session_id, entry_type, technique_id, position_id, partner_id, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at
	`
	return r.db.QueryRow(ctx, query,
		e.ID, e.SessionID, e.EntryType,
		e.TechniqueID, e.PositionID, e.PartnerID, e.Note,
	).Scan(&e.CreatedAt)
}

func (r *postgresRepository) ListEntriesBySession(ctx context.Context, sessionID uuid.UUID) ([]*domain.SessionEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, session_id, entry_type, technique_id, position_id, partner_id, note, created_at
		FROM training.entries
		WHERE session_id = $1
		ORDER BY created_at ASC
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []*domain.SessionEntry
	for rows.Next() {
		e := &domain.SessionEntry{}
		if err := rows.Scan(
			&e.ID, &e.SessionID, &e.EntryType,
			&e.TechniqueID, &e.PositionID, &e.PartnerID, &e.Note, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// --- Partners ---

func (r *postgresRepository) CreatePartner(ctx context.Context, p *domain.SparringPartner) error {
	query := `
		INSERT INTO training.sparring_partners (id, user_id, name, academy)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`
	return r.db.QueryRow(ctx, query,
		p.ID, p.UserID, p.Name, p.Academy,
	).Scan(&p.CreatedAt)
}

func (r *postgresRepository) ListPartners(ctx context.Context, userID uuid.UUID) ([]*domain.SparringPartner, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, name, academy, created_at
		FROM training.sparring_partners
		WHERE user_id = $1
		ORDER BY name ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list partners: %w", err)
	}
	defer rows.Close()

	var partners []*domain.SparringPartner
	for rows.Next() {
		p := &domain.SparringPartner{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Academy, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan partner: %w", err)
		}
		partners = append(partners, p)
	}
	return partners, rows.Err()
}

func (r *postgresRepository) GetPartnerByID(ctx context.Context, id uuid.UUID) (*domain.SparringPartner, error) {
	p := &domain.SparringPartner{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, name, academy, created_at
		FROM training.sparring_partners WHERE id = $1
	`, id).Scan(&p.ID, &p.UserID, &p.Name, &p.Academy, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrPartnerNotFound
		}
		return nil, fmt.Errorf("get partner: %w", err)
	}
	return p, nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
