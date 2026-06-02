package reviewflagger

import (
	"context"
	"fmt"
	"time"
)

// KnowledgeStore is the subset of knowledge persistence needed by this controller.
type KnowledgeStore interface {
	FlagFadingSkills(ctx context.Context, thresholdDays int) (int, error)
}

// Controller periodically flags skills that need review.
type Controller struct {
	store         KnowledgeStore
	interval      time.Duration
	thresholdDays int
}

func New(store KnowledgeStore) *Controller {
	return &Controller{
		store:         store,
		interval:      6 * time.Hour,
		thresholdDays: 7,
	}
}

// Run starts the review flagging loop. Blocks until ctx is cancelled.
func (c *Controller) Run(ctx context.Context) {
	// Run once immediately on startup, then on interval
	c.flag(ctx)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.flag(ctx)
		}
	}
}

func (c *Controller) flag(ctx context.Context) {
	n, err := c.store.FlagFadingSkills(ctx, c.thresholdDays)
	if err != nil {
		fmt.Printf("review flagger: error: %v\n", err)
	} else if n > 0 {
		fmt.Printf("review flagger: flagged %d skills for review\n", n)
	}
}
