package maps

import (
	"context"

	"github.com/crucible/crucible/internal/domain/competency"
	"github.com/crucible/crucible/internal/domain/knowledge"
)

// MapStore defines the interface for persisting competency maps.
type MapStore interface {
	GetActiveCuratedMap(ctx context.Context) (*competency.CompetencyMap, error)
	GetMapWithDomains(ctx context.Context, mapID string) (*competency.CompetencyMap, error)
	GetSkillByID(ctx context.Context, skillID string) (*competency.Skill, error)
	ListMaps(ctx context.Context) ([]competency.CompetencyMap, error)
	EnrollUser(ctx context.Context, userID, mapID string) error
	GetUserMap(ctx context.Context, userID string) (*competency.CompetencyMap, error)
}

// KnowledgeStore defines the interface for persisting user skill states.
type KnowledgeStore interface {
	GetSkillState(ctx context.Context, userID, skillID string) (*knowledge.SkillState, error)
	ListUserSkillStates(ctx context.Context, userID string) ([]knowledge.SkillState, error)
	UpsertSkillState(ctx context.Context, s *knowledge.SkillState) error
}
