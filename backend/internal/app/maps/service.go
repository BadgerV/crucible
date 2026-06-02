package maps

import (
	"context"
	"fmt"

	"github.com/crucible/crucible/internal/domain/competency"
	"github.com/crucible/crucible/internal/domain/knowledge"
)

// Service provides competency map operations.
type Service struct {
	maps    MapStore
	knowled KnowledgeStore
}

// NewService creates a new maps service.
func NewService(m MapStore, k KnowledgeStore) *Service {
	return &Service{maps: m, knowled: k}
}

// SkillWithState pairs a skill with its user state.
type SkillWithState struct {
	Skill competency.Skill        `json:"skill"`
	State *knowledge.SkillState   `json:"state"`
}

// CategoryWithStates pairs a category with its skills+states.
type CategoryWithStates struct {
	Category competency.Category `json:"category"`
	Skills   []SkillWithState   `json:"skills"`
}

// DomainWithStates pairs a domain with its categories+skills+states.
type DomainWithStates struct {
	Domain     competency.Domain   `json:"domain"`
	Categories []CategoryWithStates `json:"categories"`
}

// GetActiveMapForUser returns the active map for a user, auto-enrolling if needed.
// Returns the first domain enriched with user skill states.
func (s *Service) GetActiveMapForUser(ctx context.Context, userID string) (*DomainWithStates, error) {
	domains, err := s.getAllDomainsWithStates(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(domains) == 0 {
		return nil, competency.ErrMapNotFound
	}
	return &domains[0], nil
}

// GetAllDomainsWithStates returns all domains enriched with user skill states.
func (s *Service) GetAllDomainsWithStates(ctx context.Context, userID string) ([]DomainWithStates, error) {
	return s.getAllDomainsWithStates(ctx, userID)
}

// GetSkillDetail returns a single skill with levels and user state.
func (s *Service) GetSkillDetail(ctx context.Context, userID, skillID string) (*SkillWithState, error) {
	skill, err := s.maps.GetSkillByID(ctx, skillID)
	if err != nil {
		return nil, fmt.Errorf("get skill detail: %w", err)
	}

	state, err := s.knowled.GetSkillState(ctx, userID, skillID)
	if err != nil {
		return nil, fmt.Errorf("get skill state: %w", err)
	}

	return &SkillWithState{Skill: *skill, State: state}, nil
}

// --- private helpers ---

func (s *Service) getAllDomainsWithStates(ctx context.Context, userID string) ([]DomainWithStates, error) {
	// Find or auto-enroll user in active curated map
	userMap, err := s.maps.GetUserMap(ctx, userID)
	if err != nil {
		activeMap, err := s.maps.GetActiveCuratedMap(ctx)
		if err != nil {
			return nil, fmt.Errorf("no active curated map: %w", err)
		}
		if err := s.maps.EnrollUser(ctx, userID, activeMap.ID); err != nil {
			return nil, fmt.Errorf("auto-enroll user: %w", err)
		}
		userMap = activeMap
	}

	fullMap, err := s.maps.GetMapWithDomains(ctx, userMap.ID)
	if err != nil {
		return nil, fmt.Errorf("get map with domains: %w", err)
	}

	states, err := s.knowled.ListUserSkillStates(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list skill states: %w", err)
	}

	// Build state lookup map
	stateMap := make(map[string]*knowledge.SkillState)
	for i := range states {
		stateMap[states[i].SkillID] = &states[i]
	}

	// Enrich domains with states
	var result []DomainWithStates
	for _, d := range fullMap.Domains {
		dws := DomainWithStates{Domain: d}
		for _, c := range d.Categories {
			cws := CategoryWithStates{Category: c}
			for _, sk := range c.Skills {
				state := stateMap[sk.ID]
				if state == nil {
					state = &knowledge.SkillState{
						SkillID: sk.ID,
						State:   knowledge.Blind,
					}
				}
				cws.Skills = append(cws.Skills, SkillWithState{Skill: sk, State: state})
			}
			dws.Categories = append(dws.Categories, cws)
		}
		result = append(result, dws)
	}

	return result, nil
}
