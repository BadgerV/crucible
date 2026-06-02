package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/crucible/crucible/internal/domain/user"
)

// Service implements the auth application logic.
type Service struct {
	users          UserStore
	sessions       SessionStore
	hasher         PasswordHasher
	tokenGen       TokenGenerator
	sessionTTL     time.Duration
}

// NewService creates a new auth service.
func NewService(users UserStore, sessions SessionStore, hasher PasswordHasher, tokenGen TokenGenerator, sessionTTL time.Duration) *Service {
	return &Service{
		users:      users,
		sessions:   sessions,
		hasher:     hasher,
		tokenGen:   tokenGen,
		sessionTTL: sessionTTL,
	}
}

// SessionResult contains token and session from a successful auth operation.
type SessionResult struct {
	User    *user.User
	Token   string
	Session *user.Session
}

// Signup registers a new user and creates a session.
func (s *Service) Signup(ctx context.Context, email, password, name string) (*SessionResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" || name == "" {
		return nil, fmt.Errorf("email, password and name are required")
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}

	existing, err := s.users.FindByEmail(ctx, email)
	if err != nil && !isNotFound(err) {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u, err := s.users.Create(ctx, email, hash, name)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	result, err := s.createSession(ctx, u.ID)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	result.User = u

	return result, nil
}

// Login authenticates a user and creates a session.
func (s *Service) Login(ctx context.Context, email, password string) (*SessionResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	if err := s.hasher.Verify(u.PasswordHash, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	result, err := s.createSession(ctx, u.ID)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	result.User = u

	return result, nil
}

// Logout deletes a session.
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	return s.sessions.Delete(ctx, sessionID)
}

// MeResult contains the result of a session lookup.
type MeResult struct {
	User    *user.User
	Session *user.Session
}

// Me retrieves the user and session for a given token hash.
func (s *Service) Me(ctx context.Context, tokenHash string) (*MeResult, error) {
	sess, err := s.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find session: %w", err)
	}

	if sess.IsExpired() {
		_ = s.sessions.Delete(ctx, sess.ID)
		return nil, ErrInvalidCredentials
	}

	u, err := s.users.FindByID(ctx, sess.UserID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	return &MeResult{User: u, Session: sess}, nil
}

// CompleteOnboarding marks a user's onboarding as complete.
func (s *Service) CompleteOnboarding(ctx context.Context, userID string) error {
	return s.users.MarkOnboardingComplete(ctx, userID)
}

// CleanExpiredSessions deletes all expired sessions and returns the count.
func (s *Service) CleanExpiredSessions(ctx context.Context) (int64, error) {
	return s.sessions.DeleteExpired(ctx)
}

func (s *Service) createSession(ctx context.Context, userID string) (*SessionResult, error) {
	token, hash, err := s.tokenGen.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	sess, err := s.sessions.Create(ctx, userID, hash)
	if err != nil {
		return nil, fmt.Errorf("save session: %w", err)
	}

	return &SessionResult{Token: token, Session: sess}, nil
}

func isNotFound(err error) bool {
	return err == ErrNotFound || strings.Contains(err.Error(), "not found")
}
