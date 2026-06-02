package config

import "errors"

var (
	ErrMissingDatabaseURL    = errors.New("config: DATABASE_URL is required")
	ErrShortSessionSecret    = errors.New("config: APP_SESSION_SECRET must be at least 32 characters")
	ErrInvalidEncryptionKey  = errors.New("config: APP_ENCRYPTION_KEY must be 64 hex characters (32 bytes)")
)
