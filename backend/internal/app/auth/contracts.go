package auth

import (
	"context"
	"errors"

	"github.com/crucible/crucible/internal/domain/user"
)

// Sentinel errors.
var (
	ErrNotFound          = errors.New("not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken        = errors.New("email already taken")
)

// UserStore defines the interface for persisting users.
type UserStore interface {
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	FindByID(ctx context.Context, id string) (*user.User, error)
	Create(ctx context.Context, email, passwordHash, name string) (*user.User, error)
	MarkOnboardingComplete(ctx context.Context, id string) error
}

// SessionStore defines the interface for persisting sessions.
type SessionStore interface {
	Create(ctx context.Context, userID, tokenHash string) (*user.Session, error)
	FindByTokenHash(ctx context.Context, hash string) (*user.Session, error)
	Delete(ctx context.Context, id string) error
	DeleteExpired(ctx context.Context) (int64, error)
}

// PasswordHasher defines the interface for password hashing.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) error
}

// TokenGenerator defines the interface for generating session tokens.
type TokenGenerator interface {
	Generate() (token, hash string, err error)
}
