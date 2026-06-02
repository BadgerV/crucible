package dashboard

import (
	"context"

	"github.com/crucible/crucible/internal/domain/competency"
	"github.com/crucible/crucible/internal/domain/curriculum"
	"github.com/crucible/crucible/internal/domain/knowledge"
)

// CurriculumReader provides curriculum data for the dashboard.
type CurriculumReader interface {
	GetAllEnrollments(ctx context.Context, userID string) ([]curriculum.Enrollment, error)
	GetTrack(ctx context.Context, trackID string) (*curriculum.Track, error)
	GetWeekStatus(ctx context.Context, userID, weekID string) (*curriculum.WeekStatus, error)
}

// KnowledgeReader provides skill-state data for the dashboard.
type KnowledgeReader interface {
	ListUserSkillStates(ctx context.Context, userID string) ([]knowledge.SkillState, error)
}

// MapReader provides map data for the dashboard.
type MapReader interface {
	GetUserMap(ctx context.Context, userID string) (*competency.CompetencyMap, error)
	GetActiveCuratedMap(ctx context.Context) (*competency.CompetencyMap, error)
}

// ProviderReader checks whether a user has configured an AI provider.
type ProviderReader interface {
	HasActiveProvider(ctx context.Context, userID string) (bool, error)
}

// ReviewQueueReader provides review queue data for the dashboard.
type ReviewQueueReader interface {
	GetDueReviewItems(ctx context.Context, userID string) ([]knowledge.ReviewItem, error)
}
