package postgres

import (
	"context"
	"fmt"

	"github.com/crucible/crucible/internal/app/auth"
	"github.com/crucible/crucible/internal/domain/user"
	"github.com/jackc/pgx/v5"
)

// SessionRepo implements auth.SessionStore.
type SessionRepo struct {
	*DB
}

// NewSessionRepo creates a new SessionRepo.
func NewSessionRepo(db *DB) *SessionRepo {
	return &SessionRepo{db}
}

// Create inserts a new session.
func (r *SessionRepo) Create(ctx context.Context, userID, tokenHash string) (*user.Session, error) {
	s := &user.Session{}
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, now() + interval '7 days')
		RETURNING id, user_id, token_hash, expires_at, created_at
	`, userID, tokenHash).Scan(&s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &s.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return s, nil
}

// FindByTokenHash looks up a session by its token hash.
func (r *SessionRepo) FindByTokenHash(ctx context.Context, hash string) (*user.Session, error) {
	s := &user.Session{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, created_at
		FROM sessions WHERE token_hash = $1
	`, hash).Scan(&s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &s.CreatedAt)

	if err == pgx.ErrNoRows {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find by token hash: %w", err)
	}
	return s, nil
}

// Delete removes a session by ID.
func (r *SessionRepo) Delete(ctx context.Context, id string) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteExpired removes all expired sessions and returns the count.
func (r *SessionRepo) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := r.Pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return tag.RowsAffected(), nil
}
