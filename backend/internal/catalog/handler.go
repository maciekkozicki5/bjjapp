package catalog

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"rolldex/backend/pkg/apperr"
	"rolldex/backend/pkg/response"
)

// Handler holds the catalog HTTP handlers.
type Handler struct {
	svc Service
}

// NewHandler creates a catalog handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// ListPositions godoc
// GET /positions?gi_nogi=gi
func (h *Handler) ListPositions(w http.ResponseWriter, r *http.Request) {
	giNogi := r.URL.Query().Get("gi_nogi")

	tree, err := h.svc.GetPositionTree(r.Context(), ListPositionsParams{
		GiNogi: giNogi,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, tree)
}

// ListTechniques godoc
// GET /techniques?position_id=X&gi_nogi=gi&page=1&page_size=20
func (h *Handler) ListTechniques(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	positionIDStr := q.Get("position_id")
	if positionIDStr == "" {
		response.Error(w, fmt.Errorf("%w: position_id is required", apperr.ErrValidation))
		return
	}

	positionID, err := uuid.Parse(positionIDStr)
	if err != nil {
		response.Error(w, fmt.Errorf("%w: invalid position_id", apperr.ErrValidation))
		return
	}

	page     := queryInt(q.Get("page"), 1)
	pageSize := queryInt(q.Get("page_size"), 20)

	result, err := h.svc.GetTechniques(r.Context(), ListTechniquesParams{
		PositionID: positionID,
		GiNogi:     q.Get("gi_nogi"),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, result)
}

func queryInt(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	var i int
	if _, err := fmt.Sscanf(s, "%d", &i); err != nil {
		return fallback
	}
	return i
}
