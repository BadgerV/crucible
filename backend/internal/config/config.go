package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppEnv         string
	AppPort        string
	DatabaseURL    string
	SessionSecret  string
	EncryptionKey  string
	FrontendOrigin string
	CookieSecure   bool
}

// Load reads configuration from environment variables with validation.
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:         getEnv("APP_ENV", "development"),
		AppPort:        getEnv("APP_PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		SessionSecret:  getEnv("APP_SESSION_SECRET", ""),
		EncryptionKey:  getEnv("APP_ENCRYPTION_KEY", ""),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		CookieSecure:   getEnvBool("COOKIE_SECURE", false),
	}

	if cfg.DatabaseURL == "" {
		return nil, ErrMissingDatabaseURL
	}
	if len(cfg.SessionSecret) < 32 {
		return nil, ErrShortSessionSecret
	}
	if len(cfg.EncryptionKey) != 64 {
		return nil, ErrInvalidEncryptionKey
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return b
}
