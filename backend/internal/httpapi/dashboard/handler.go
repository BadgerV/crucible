package dashboard

import (
	"net/http"

	appdash "github.com/crucible/crucible/internal/app/dashboard"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	"github.com/crucible/crucible/internal/httpapi/respond"
)

// Handler serves dashboard endpoints.
type Handler struct {
	svc *appdash.Service
}

// NewHandler creates a new dashboard handler.
func NewHandler(svc *appdash.Service) *Handler {
	return &Handler{svc: svc}
}

// GetSummary returns the dashboard summary for the authenticated user.
// GET /api/v1/dashboard
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	summary, err := h.svc.GetSummary(r.Context(), user.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "dashboard_error", "Could not load dashboard")
		return
	}

	respond.JSON(w, http.StatusOK, summary)
}
