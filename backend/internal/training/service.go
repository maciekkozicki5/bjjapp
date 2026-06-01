package training

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"rolldex/backend/internal/domain"
	"rolldex/backend/pkg/apperr"
)

// Service defines the business logic contract for training.
type Service interface {
	// Sessions
	CreateSession(ctx context.Context, userID uuid.UUID, req CreateSessionRequest) (*SessionResponse, error)
	GetSession(ctx context.Context, userID, sessionID uuid.UUID) (*SessionWithEntriesResponse, error)
	ListSessions(ctx context.Context, params ListSessionsParams) (*PaginatedSessions, error)

	// Entries
	CreateEntry(ctx context.Context, userID, sessionID uuid.UUID, req CreateEntryRequest) (*EntryResponse, error)

	// Partners
	CreatePartner(ctx context.Context, userID uuid.UUID, req CreatePartnerRequest) (*PartnerResponse, error)
	ListPartners(ctx context.Context, userID uuid.UUID) ([]PartnerResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// --- Sessions ---

func (s *service) CreateSession(ctx context.Context, userID uuid.UUID, req CreateSessionRequest) (*SessionResponse, error) {
	if err := validateSessionRequest(req); err != nil {
		return nil, err
	}

	date, err := time.Parse("2006-01-02", req.SessionDate)
	if err != nil {
		return nil, fmt.Errorf("%w: session_date must be YYYY-MM-DD", apperr.ErrValidation)
	}

	session := &domain.TrainingSession{
		ID:          uuid.New(),
		UserID:      userID,
		SessionDate: date,
		Mode:        domain.SessionMode(req.Mode),
		Context:     domain.SessionContext(req.Context),
		Notes:       req.Notes,
	}

	if err := s.repo.CreateSession(ctx, session); err != nil {
		return nil, err
	}

	return mapSessionResponse(session), nil
}

func (s *service) GetSession(ctx context.Context, userID, sessionID uuid.UUID) (*SessionWithEntriesResponse, error) {
	session, err := s.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Ownership check — users can only see their own sessions
	if session.UserID != userID {
		return nil, apperr.ErrUnauthorized
	}

	entries, err := s.repo.ListEntriesBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	resp := &SessionWithEntriesResponse{
		SessionResponse: *mapSessionResponse(session),
		Entries:         mapEntries(entries),
	}
	return resp, nil
}

func (s *service) ListSessions(ctx context.Context, params ListSessionsParams) (*PaginatedSessions, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	sessions, total, err := s.repo.ListSessions(ctx, params.UserID, params.Page, params.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]SessionResponse, len(sessions))
	for i, s := range sessions {
		items[i] = *mapSessionResponse(s)
	}

	return &PaginatedSessions{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
		HasMore:  params.Page*params.PageSize < total,
	}, nil
}

// --- Entries ---

func (s *service) CreateEntry(ctx context.Context, userID, sessionID uuid.UUID, req CreateEntryRequest) (*EntryResponse, error) {
	if err := validateEntryRequest(req); err != nil {
		return nil, err
	}

	// Verify session exists and belongs to this user
	session, err := s.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.UserID != userID {
		return nil, apperr.ErrUnauthorized
	}

	// Verify partner belongs to this user if provided
	if req.PartnerID != nil {
		partner, err := s.repo.GetPartnerByID(ctx, *req.PartnerID)
		if err != nil {
			return nil, err
		}
		if partner.UserID != userID {
			return nil, apperr.ErrUnauthorized
		}
	}

	entry := &domain.SessionEntry{
		ID:          uuid.New(),
		SessionID:   sessionID,
		EntryType:   domain.EntryType(req.EntryType),
		TechniqueID: req.TechniqueID,
		PositionID:  req.PositionID,
		PartnerID:   req.PartnerID,
		Note:        req.Note,
	}

	if err := s.repo.CreateEntry(ctx, entry); err != nil {
		return nil, err
	}

	// Note: mastery update is handled by the DB trigger (training.auto_update_mastery).
	// The service doesn't need to do anything extra for 'hit' entries.

	return mapEntryResponse(entry), nil
}

// --- Partners ---

func (s *service) CreatePartner(ctx context.Context, userID uuid.UUID, req CreatePartnerRequest) (*PartnerResponse, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("%w: name is required", apperr.ErrValidation)
	}

	partner := &domain.SparringPartner{
		ID:      uuid.New(),
		UserID:  userID,
		Name:    req.Name,
		Academy: req.Academy,
	}

	if err := s.repo.CreatePartner(ctx, partner); err != nil {
		return nil, err
	}

	return &PartnerResponse{
		ID:      partner.ID,
		Name:    partner.Name,
		Academy: partner.Academy,
	}, nil
}

func (s *service) ListPartners(ctx context.Context, userID uuid.UUID) ([]PartnerResponse, error) {
	partners, err := s.repo.ListPartners(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]PartnerResponse, len(partners))
	for i, p := range partners {
		result[i] = PartnerResponse{
			ID:      p.ID,
			Name:    p.Name,
			Academy: p.Academy,
		}
	}
	return result, nil
}

// --- Validation ---

func validateSessionRequest(req CreateSessionRequest) error {
	if req.SessionDate == "" {
		return fmt.Errorf("%w: session_date is required", apperr.ErrValidation)
	}

	validModes := map[string]bool{"gi": true, "nogi": true}
	if !validModes[req.Mode] {
		return fmt.Errorf("%w: mode must be gi or nogi", apperr.ErrValidation)
	}

	validContexts := map[string]bool{
		"class": true, "sparring": true, "open_mat": true, "seminar": true,
	}
	if !validContexts[req.Context] {
		return fmt.Errorf("%w: invalid context", apperr.ErrValidation)
	}

	return nil
}

func validateEntryRequest(req CreateEntryRequest) error {
	validTypes := map[string]bool{
		"hit":           true,
		"tapped_out":    true,
		"got_tapped":    true,
		"lost_position": true,
		"escaped":       true,
	}
	if !validTypes[req.EntryType] {
		return fmt.Errorf("%w: invalid entry_type", apperr.ErrValidation)
	}

	// hit and tapped_out require a technique
	if (req.EntryType == "hit" || req.EntryType == "tapped_out") && req.TechniqueID == nil {
		return fmt.Errorf("%w: technique_id is required for hit and tapped_out entries", apperr.ErrValidation)
	}

	return nil
}

// --- Mappers ---

func mapSessionResponse(s *domain.TrainingSession) *SessionResponse {
	return &SessionResponse{
		ID:          s.ID,
		SessionDate: s.SessionDate.Format("2006-01-02"),
		Mode:        string(s.Mode),
		Context:     string(s.Context),
		Notes:       s.Notes,
		CreatedAt:   s.CreatedAt,
	}
}

func mapEntries(entries []*domain.SessionEntry) []EntryResponse {
	result := make([]EntryResponse, len(entries))
	for i, e := range entries {
		result[i] = *mapEntryResponse(e)
	}
	return result
}

func mapEntryResponse(e *domain.SessionEntry) *EntryResponse {
	return &EntryResponse{
		ID:          e.ID,
		EntryType:   string(e.EntryType),
		TechniqueID: e.TechniqueID,
		PositionID:  e.PositionID,
		PartnerID:   e.PartnerID,
		Note:        e.Note,
		CreatedAt:   e.CreatedAt,
	}
}
