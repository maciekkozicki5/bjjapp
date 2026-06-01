package training

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"rolldex/backend/internal/middleware"
	"rolldex/backend/pkg/apperr"
	"rolldex/backend/pkg/response"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// POST /sessions
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, fmt.Errorf("%w: invalid request body", apperr.ErrValidation))
		return
	}

	session, err := h.svc.CreateSession(r.Context(), userID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, session)
}

// GET /sessions
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	result, err := h.svc.ListSessions(r.Context(), ListSessionsParams{
		UserID:   userID,
		Page:     queryInt(r, "page", 1),
		PageSize: queryInt(r, "page_size", 20),
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, result)
}

// GET /sessions/:id
func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	userID    := currentUserID(r)
	sessionID := urlUUID(r, "id")

	session, err := h.svc.GetSession(r.Context(), userID, sessionID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, session)
}

// POST /sessions/:id/entries
func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	userID    := currentUserID(r)
	sessionID := urlUUID(r, "id")

	var req CreateEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, fmt.Errorf("%w: invalid request body", apperr.ErrValidation))
		return
	}

	entry, err := h.svc.CreateEntry(r.Context(), userID, sessionID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, entry)
}

// POST /partners
func (h *Handler) CreatePartner(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	var req CreatePartnerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, fmt.Errorf("%w: invalid request body", apperr.ErrValidation))
		return
	}

	partner, err := h.svc.CreatePartner(r.Context(), userID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, partner)
}

// GET /partners
func (h *Handler) ListPartners(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	partners, err := h.svc.ListPartners(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, partners)
}

// --- Helpers ---

// currentUserID extracts the authenticated user's ID from the request context.
// Safe to call only on routes protected by the Auth middleware.
func currentUserID(r *http.Request) uuid.UUID {
	return middleware.ClaimsFromContext(r.Context()).UserID
}

// urlUUID extracts and parses a UUID from a chi URL parameter.
// Returns uuid.Nil on failure — the service layer will handle the invalid ID.
func urlUUID(r *http.Request, param string) uuid.UUID {
	id, _ := uuid.Parse(chi.URLParam(r, param))
	return id
}

func queryInt(r *http.Request, key string, fallback int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return fallback
	}
	var i int
	if _, err := fmt.Sscanf(val, "%d", &i); err != nil {
		return fallback
	}
	return i
}
