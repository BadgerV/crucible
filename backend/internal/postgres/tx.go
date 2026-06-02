package postgres

import (
	"context"
	"fmt"
)

// WithTx executes fn within a database transaction.
// Commits on success, rolls back on error or panic.
func WithTx(ctx context.Context, pool interface {
	Begin(ctx context.Context) (interface{ Commit(ctx context.Context) error; Rollback(ctx context.Context) error }, error)
}, fn func(ctx context.Context) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	rolledBack := false
	defer func() {
		if !rolledBack {
			_ = tx.Rollback(ctx)
		}
	}()

	if err := fn(ctx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	rolledBack = true
	return nil
}
