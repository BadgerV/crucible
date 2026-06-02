package postgres

import (
	"context"
	"fmt"

	"github.com/crucible/crucible/internal/app/auth"
	"github.com/crucible/crucible/internal/domain/user"
	"github.com/jackc/pgx/v5"
)

// UserRepo implements auth.UserStore.
type UserRepo struct {
	*DB
}

// NewUserRepo creates a new UserRepo.
func NewUserRepo(db *DB) *UserRepo {
	return &UserRepo{db}
}

// FindByEmail looks up a user by email.
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	u := &user.User{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, email, password_hash, name, onboarding_complete, created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.OnboardingComplete, &u.CreatedAt, &u.UpdatedAt)

	if err == pgx.ErrNoRows {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find by email: %w", err)
	}
	return u, nil
}

// FindByID looks up a user by ID.
func (r *UserRepo) FindByID(ctx context.Context, id string) (*user.User, error) {
	u := &user.User{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, email, password_hash, name, onboarding_complete, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.OnboardingComplete, &u.CreatedAt, &u.UpdatedAt)

	if err == pgx.ErrNoRows {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find by id: %w", err)
	}
	return u, nil
}

// Create inserts a new user and returns it.
func (r *UserRepo) Create(ctx context.Context, email, passwordHash, name string) (*user.User, error) {
	u := &user.User{}
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, name)
		VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, name, onboarding_complete, created_at, updated_at
	`, email, passwordHash, name).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.OnboardingComplete, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// MarkOnboardingComplete sets the onboarding_complete flag.
func (r *UserRepo) MarkOnboardingComplete(ctx context.Context, id string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE users SET onboarding_complete = true, updated_at = now() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("mark onboarding complete: %w", err)
	}
	return nil
}
