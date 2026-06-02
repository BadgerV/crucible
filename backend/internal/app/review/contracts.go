package review

import (
	"context"
	"time"

	"github.com/crucible/crucible/internal/domain/knowledge"
)

// ReviewStore defines review queue persistence.
type ReviewStore interface {
	GetDueReviewItems(ctx context.Context, userID string) ([]knowledge.ReviewItem, error)
	GetReviewItem(ctx context.Context, itemID string) (*knowledge.ReviewItem, error)
	UpsertReviewItem(ctx context.Context, userID, skillID, urgency, note string, dueAt time.Time) error
	ResolveReviewItem(ctx context.Context, userID, itemID string) error
}
