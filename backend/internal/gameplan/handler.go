package gameplan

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

// GET /techniques/search?q=kimura&position_id=X
func (h *Handler) SearchTechniques(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		response.Error(w, fmt.Errorf("%w: q is required", apperr.ErrValidation))
		return
	}

	// position_id is optional — if missing, no priority sorting
	var priorityPositionID uuid.UUID
	if pid := r.URL.Query().Get("position_id"); pid != "" {
		priorityPositionID, _ = uuid.Parse(pid)
	}

	results, err := h.svc.SearchTechniques(r.Context(), q, priorityPositionID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, results)
}

// POST /gameplans
func (h *Handler) CreateGameplan(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	var req CreateGameplanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, fmt.Errorf("%w: invalid request body", apperr.ErrValidation))
		return
	}

	gp, err := h.svc.CreateGameplan(r.Context(), userID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, gp)
}

// GET /gameplans
func (h *Handler) ListGameplans(w http.ResponseWriter, r *http.Request) {
	userID := currentUserID(r)

	gameplans, err := h.svc.ListGameplans(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, gameplans)
}

// GET /gameplans/:id
func (h *Handler) GetGameplan(w http.ResponseWriter, r *http.Request) {
	userID     := currentUserID(r)
	gameplanID := urlUUID(r, "id")

	gp, err := h.svc.GetGameplan(r.Context(), userID, gameplanID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, gp)
}

// POST /gameplans/:id/nodes
func (h *Handler) AddNode(w http.ResponseWriter, r *http.Request) {
	userID     := currentUserID(r)
	gameplanID := urlUUID(r, "id")

	var req AddNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, fmt.Errorf("%w: invalid request body", apperr.ErrValidation))
		return
	}

	node, err := h.svc.AddNode(r.Context(), userID, gameplanID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, node)
}

// DELETE /gameplans/:id/nodes/:node_id
func (h *Handler) DeleteNode(w http.ResponseWriter, r *http.Request) {
	userID     := currentUserID(r)
	gameplanID := urlUUID(r, "id")
	nodeID     := urlUUID(r, "node_id")

	if err := h.svc.DeleteNode(r.Context(), userID, gameplanID, nodeID); err != nil {
		response.Error(w, err)
		return
	}

	response.NoContent(w)
}

// --- Helpers ---

func currentUserID(r *http.Request) uuid.UUID {
	return middleware.ClaimsFromContext(r.Context()).UserID
}

func urlUUID(r *http.Request, param string) uuid.UUID {
	id, _ := uuid.Parse(chi.URLParam(r, param))
	return id
}
