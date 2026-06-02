package maps

import (
	"net/http"

	appmaps "github.com/crucible/crucible/internal/app/maps"
	"github.com/crucible/crucible/internal/domain/competency"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	"github.com/crucible/crucible/internal/httpapi/respond"
)

// Handler serves competency map HTTP endpoints.
type Handler struct {
	svc *appmaps.Service
}

// New creates a new maps handler.
func New(svc *appmaps.Service) *Handler {
	return &Handler{svc: svc}
}

// GetActiveMap handles GET /api/v1/maps/active.
func (h *Handler) GetActiveMap(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	domains, err := h.svc.GetAllDomainsWithStates(r.Context(), user.ID)
	if err != nil {
		if err == competency.ErrMapNotFound {
			respond.Error(w, http.StatusNotFound, "no active competency map found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "failed to load competency map")
		return
	}

	// Build the first domain's map metadata from the first domain
	// (the map itself is the same for all domains)
	if len(domains) == 0 {
		respond.Error(w, http.StatusNotFound, "no active competency map found")
		return
	}

	// We need map metadata; Build a minimal DTO from the first domain's parent info
	// The service returns domains without map metadata, so we construct what we can
	resp := &MapDetailDTO{
		Domains: make([]DomainDTO, 0, len(domains)),
	}

	// Get the map info from the service
	// Since we don't have it directly, use the first domain's data
	// Actually we need the map metadata - let's build it from what we have
	for _, dws := range domains {
		dto := DomainDTO{
			ID:          dws.Domain.ID,
			Slug:        dws.Domain.Slug,
			Name:        dws.Domain.Name,
			Description: dws.Domain.Description,
			SortOrder:   dws.Domain.SortOrder,
			Categories:  make([]CategoryDTO, 0, len(dws.Categories)),
		}
		for _, cws := range dws.Categories {
			catDTO := CategoryDTO{
				ID:          cws.Category.ID,
				Slug:        cws.Category.Slug,
				Name:        cws.Category.Name,
				Description: cws.Category.Description,
				SortOrder:   cws.Category.SortOrder,
				Skills:      make([]SkillDTO, 0, len(cws.Skills)),
			}
			for _, sws := range cws.Skills {
				skillDTO := SkillDTO{
					ID:          sws.Skill.ID,
					Slug:        sws.Skill.Slug,
					Name:        sws.Skill.Name,
					Description: sws.Skill.Description,
					SkillType:   sws.Skill.SkillType,
					SessionType: sws.Skill.SessionType,
					MaxLevel:    sws.Skill.MaxLevel,
					SortOrder:   sws.Skill.SortOrder,
					Levels:      make([]SkillLevelDTO, 0, len(sws.Skill.Levels)),
					State:       stateToDTO(sws.State),
				}
				for _, l := range sws.Skill.Levels {
					skillDTO.Levels = append(skillDTO.Levels, SkillLevelDTO{
						Level:       l.Level,
						Description: l.Description,
					})
				}
				catDTO.Skills = append(catDTO.Skills, skillDTO)
			}
			dto.Categories = append(dto.Categories, catDTO)
		}
		resp.Domains = append(resp.Domains, dto)
	}

	respond.JSON(w, http.StatusOK, resp)
}

// GetSkillDetail handles GET /api/v1/skills/{id}.
func (h *Handler) GetSkillDetail(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	skillID := r.PathValue("id")
	if skillID == "" {
		respond.Error(w, http.StatusBadRequest, "skill id is required")
		return
	}

	sws, err := h.svc.GetSkillDetail(r.Context(), user.ID, skillID)
	if err != nil {
		if err == competency.ErrSkillNotFound {
			respond.Error(w, http.StatusNotFound, "skill not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "failed to load skill detail")
		return
	}

	skillDTO := SkillDTO{
		ID:          sws.Skill.ID,
		Slug:        sws.Skill.Slug,
		Name:        sws.Skill.Name,
		Description: sws.Skill.Description,
		SkillType:   sws.Skill.SkillType,
		SessionType: sws.Skill.SessionType,
		MaxLevel:    sws.Skill.MaxLevel,
		SortOrder:   sws.Skill.SortOrder,
		Levels:      make([]SkillLevelDTO, 0, len(sws.Skill.Levels)),
		State:       stateToDTO(sws.State),
	}
	for _, l := range sws.Skill.Levels {
		skillDTO.Levels = append(skillDTO.Levels, SkillLevelDTO{
			Level:       l.Level,
			Description: l.Description,
		})
	}

	resp := SkillDetailDTO{
		Skill: skillDTO,
		State: stateToDTO(sws.State),
	}

	respond.JSON(w, http.StatusOK, resp)
}
