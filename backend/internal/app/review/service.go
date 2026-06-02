package review

import (
	"context"
	"fmt"
	"time"

	"github.com/crucible/crucible/internal/domain/knowledge"
)

// Service handles review queue use cases.
type Service struct {
	store ReviewStore
}

func NewService(store ReviewStore) *Service {
	return &Service{store: store}
}

// ListDue returns all review items currently due for a user.
func (s *Service) ListDue(ctx context.Context, userID string) ([]knowledge.ReviewItem, error) {
	return s.store.GetDueReviewItems(ctx, userID)
}

// Resolve marks a review item as done.
func (s *Service) Resolve(ctx context.Context, userID, itemID string) error {
	return s.store.ResolveReviewItem(ctx, userID, itemID)
}

// SnoozeItem re-schedules a review item for later without resolving it.
func (s *Service) Snooze(ctx context.Context, userID, skillID string) error {
	return s.store.UpsertReviewItem(
		ctx, userID, skillID, "low",
		"Snoozed by user.",
		time.Now().AddDate(0, 0, 3), // Snooze 3 days
	)
}

// GetQueueSize returns the number of due review items for dashboard display.
func (s *Service) GetQueueSize(ctx context.Context, userID string) (int, error) {
	items, err := s.store.GetDueReviewItems(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("review service: queue size: %w", err)
	}
	return len(items), nil
}
