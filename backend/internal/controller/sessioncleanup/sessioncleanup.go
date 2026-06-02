package sessioncleanup

import (
	"context"
	"log"
	"time"

	"github.com/crucible/crucible/internal/app/auth"
)

// Controller periodically deletes expired sessions.
type Controller struct {
	svc    *auth.Service
	ticker *time.Ticker
	done   chan struct{}
}

// New creates a session cleanup controller.
func New(svc *auth.Service, interval time.Duration) *Controller {
	return &Controller{
		svc:    svc,
		ticker: time.NewTicker(interval),
		done:   make(chan struct{}),
	}
}

// Start begins the periodic cleanup loop.
func (c *Controller) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-c.ticker.C:
				count, err := c.svc.CleanExpiredSessions(ctx)
				if err != nil {
					log.Printf("session cleanup error: %v", err)
				} else if count > 0 {
					log.Printf("session cleanup: removed %d expired sessions", count)
				}
			case <-c.done:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop stops the periodic cleanup loop.
func (c *Controller) Stop() {
	c.ticker.Stop()
	close(c.done)
}
