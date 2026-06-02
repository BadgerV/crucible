package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/crucible/crucible/internal/ai/proxy"
)

// ProviderKeyRow represents a stored provider API key.
type ProviderKeyRow struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Provider  string    `json:"provider"`
	KeyLabel  string    `json:"keyLabel"`
	Model     string    `json:"model"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ProviderKeySecret includes the encrypted key and model.
type ProviderKeySecret struct {
	EncryptedKey string `json:"encryptedKey"`
	Model        string `json:"model"`
}

// SettingsRepo persists user settings and provider keys.
type SettingsRepo struct {
	*DB
}

// NewSettingsRepo creates a new SettingsRepo.
func NewSettingsRepo(db *DB) *SettingsRepo {
	return &SettingsRepo{db}
}

// HasActiveProvider returns true if the user has at least one active provider key.
func (r *SettingsRepo) HasActiveProvider(ctx context.Context, userID string) (bool, error) {
	var count int
	err := r.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM provider_keys WHERE user_id = $1 AND is_active = TRUE
	`, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("has active provider: %w", err)
	}
	return count > 0, nil
}

// SaveProviderKey upserts a provider API key.
func (r *SettingsRepo) SaveProviderKey(ctx context.Context, userID, provider, encryptedKey, model string) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO provider_keys (user_id, provider, encrypted_key, model, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		ON CONFLICT (user_id, provider) DO UPDATE SET
			encrypted_key = EXCLUDED.encrypted_key,
			model = EXCLUDED.model,
			is_active = TRUE,
			updated_at = NOW()
	`, userID, provider, encryptedKey, model)
	if err != nil {
		return fmt.Errorf("save provider key: %w", err)
	}
	return nil
}

// ListProviderKeys returns all provider keys for a user (without the encrypted key).
func (r *SettingsRepo) ListProviderKeys(ctx context.Context, userID string) ([]ProviderKeyRow, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, user_id, provider, key_label, model, is_active, created_at, updated_at
		FROM provider_keys WHERE user_id = $1 ORDER BY provider
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list provider keys: %w", err)
	}
	defer rows.Close()

	var keys []ProviderKeyRow
	for rows.Next() {
		var k ProviderKeyRow
		if err := rows.Scan(&k.ID, &k.UserID, &k.Provider, &k.KeyLabel, &k.Model, &k.IsActive, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan provider key: %w", err)
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// GetProviderKey returns the encrypted key and model for a provider.
func (r *SettingsRepo) GetProviderKey(ctx context.Context, userID, provider string) (*ProviderKeySecret, error) {
	s := &ProviderKeySecret{}
	err := r.Pool.QueryRow(ctx, `
		SELECT encrypted_key, model FROM provider_keys
		WHERE user_id = $1 AND provider = $2 AND is_active = TRUE
	`, userID, provider).Scan(&s.EncryptedKey, &s.Model)
	if err != nil {
		return nil, fmt.Errorf("get provider key: %w", err)
	}
	return s, nil
}

// ── proxy.ProviderKeyReader adapter ────────────────────────────────────────────

// GetProviderKeyMeta returns the encrypted key and model for a provider,
// conforming to the proxy.ProviderKeyReader interface.
func (r *SettingsRepo) GetProviderKeyMeta(ctx context.Context, userID, provider string) (encryptedKey, model string, err error) {
	secret, err := r.GetProviderKey(ctx, userID, provider)
	if err != nil {
		return "", "", err
	}
	return secret.EncryptedKey, secret.Model, nil
}

// ListProviderKeyMetas returns provider key metadata for the proxy.
func (r *SettingsRepo) ListProviderKeyMetas(ctx context.Context, userID string) ([]proxy.ProviderKeyMeta, error) {
	rows, err := r.ListProviderKeys(ctx, userID)
	if err != nil {
		return nil, err
	}
	metas := make([]proxy.ProviderKeyMeta, len(rows))
	for i, row := range rows {
		metas[i] = proxy.ProviderKeyMeta{
			Provider: row.Provider,
			Model:    row.Model,
			IsActive: row.IsActive,
		}
	}
	return metas, nil
}
