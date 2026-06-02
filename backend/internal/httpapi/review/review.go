package review

import (
	"net/http"

	appreview "github.com/crucible/crucible/internal/app/review"
	"github.com/crucible/crucible/internal/httpapi"
	"github.com/crucible/crucible/internal/httpapi/middleware"
)

// Handler serves review queue endpoints.
type Handler struct{ svc *appreview.Service }

func NewHandler(svc *appreview.Service) *Handler { return &Handler{svc: svc} }

type reviewItemDTO struct {
	ID         string `json:"id"`
	SkillID    string `json:"skillId"`
	SkillName  string `json:"skillName"`
	SkillType  string `json:"skillType"`
	DomainName string `json:"domainName"`
	Urgency    string `json:"urgency"`
	Note       string `json:"note"`
	DueAt      string `json:"dueAt"`
}

// ListDue serves GET /api/v1/reviews/due
func (h *Handler) ListDue(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		httpapi.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	items, err := h.svc.ListDue(r.Context(), su.ID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "review_error", "Could not load reviews")
		return
	}

	dtos := make([]reviewItemDTO, len(items))
	for i, item := range items {
		dtos[i] = reviewItemDTO{
			ID: item.ID, SkillID: item.SkillID,
			SkillName: item.SkillName, SkillType: item.SkillType,
			DomainName: item.DomainName, Urgency: item.Urgency,
			Note: item.Note, DueAt: item.DueAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	if dtos == nil {
		dtos = []reviewItemDTO{}
	}
	httpapi.OK(w, dtos)
}

// Resolve serves POST /api/v1/reviews/{id}/resolve
func (h *Handler) Resolve(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		httpapi.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	itemID := r.PathValue("id")
	if err := h.svc.Resolve(r.Context(), su.ID, itemID); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "resolve_error", "Could not resolve item")
		return
	}
	httpapi.OK(w, map[string]string{"status": "resolved"})
}

// Snooze serves POST /api/v1/reviews/{id}/snooze
func (h *Handler) Snooze(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		httpapi.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	itemID := r.PathValue("id")
	if err := h.svc.Snooze(r.Context(), su.ID, itemID); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "snooze_error", "Could not snooze item")
		return
	}
	httpapi.OK(w, map[string]string{"status": "snoozed"})
}

