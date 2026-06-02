package proxy

import (
	"context"
	"fmt"
	"time"

	"github.com/crucible/crucible/internal/ai/providers/anthropic"
	"github.com/crucible/crucible/internal/ai/providers/openai"
	"github.com/crucible/crucible/internal/security/secretbox"
)

// ProviderKeyReader retrieves a user's encrypted API key.
type ProviderKeyReader interface {
	GetProviderKeyMeta(ctx context.Context, userID, provider string) (encryptedKey, model string, err error)
	ListProviderKeyMetas(ctx context.Context, userID string) ([]ProviderKeyMeta, error)
}

// ProviderKeyMeta is minimal metadata about a stored provider key.
type ProviderKeyMeta struct {
	Provider string
	Model    string
	IsActive bool
}

// Client is the multi-provider AI proxy.
type Client struct {
	keys      ProviderKeyReader
	secrets   *secretbox.Box
	anthropic *anthropic.Client
	openai    *openai.Client
}

func NewClient(keys ProviderKeyReader, secrets *secretbox.Box) *Client {
	return &Client{
		keys:      keys,
		secrets:   secrets,
		anthropic: anthropic.New(),
		openai:    openai.New(),
	}
}

// Complete routes a completion request to the user's configured provider.
// It enforces a 30-second timeout. On timeout or provider error, it returns
// an error — the caller decides whether to fall back to mock.
func (c *Client) Complete(ctx context.Context, userID string, req CompletionRequest) (*CompletionResponse, error) {
	// Resolve provider and decrypt key
	cfg, err := c.resolveConfig(ctx, userID, req.Provider)
	if err != nil {
		return nil, fmt.Errorf("ai proxy: resolve config: %w", err)
	}

	// Override model if the request specifies one
	if req.Model != "" {
		cfg.Model = req.Model
	}
	if cfg.Model == "" {
		cfg.Model = defaultModel(cfg.Provider)
	}

	// Set max tokens if not specified
	if req.MaxTokens == 0 {
		req.MaxTokens = 1024
	}

	// Enforce 30-second timeout
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	switch cfg.Provider {
	case "anthropic":
		return c.anthropic.Complete(callCtx, *cfg, req)
	case "openai", "deepseek", "groq", "openrouter":
		return c.openai.Complete(callCtx, *cfg, req)
	default:
		return nil, fmt.Errorf("ai proxy: unsupported provider %q", cfg.Provider)
	}
}

// resolveConfig finds the user's active provider and decrypts the key.
// If req.Provider is specified, uses that provider. Otherwise picks the first active one.
func (c *Client) resolveConfig(ctx context.Context, userID, preferredProvider string) (*ProviderConfig, error) {
	if preferredProvider != "" {
		encKey, model, err := c.keys.GetProviderKeyMeta(ctx, userID, preferredProvider)
		if err != nil {
			return nil, fmt.Errorf("get provider key for %q: %w", preferredProvider, err)
		}
		plainKey, err := c.secrets.Decrypt(encKey)
		if err != nil {
			return nil, fmt.Errorf("decrypt key for %q: %w", preferredProvider, err)
		}
		return &ProviderConfig{
			Provider: preferredProvider,
			APIKey:   plainKey,
			Model:    model,
		}, nil
	}

	// No preference — pick first active provider
	keys, err := c.keys.ListProviderKeyMetas(ctx, userID)
	if err != nil || len(keys) == 0 {
		return nil, fmt.Errorf("no AI provider configured for user")
	}

	for _, k := range keys {
		if k.IsActive {
			encKey, model, err := c.keys.GetProviderKeyMeta(ctx, userID, k.Provider)
			if err != nil {
				continue
			}
			plainKey, err := c.secrets.Decrypt(encKey)
			if err != nil {
				continue
			}
			m := model
			if m == "" {
				m = k.Model
			}
			return &ProviderConfig{
				Provider: k.Provider,
				APIKey:   plainKey,
				Model:    m,
			}, nil
		}
	}

	return nil, fmt.Errorf("no active AI provider found for user")
}

func defaultModel(provider string) string {
	switch provider {
	case "anthropic":
		return "claude-sonnet-4-6"
	case "deepseek":
		return "deepseek-chat"
	case "openai":
		return "gpt-4o-mini"
	case "groq":
		return "llama-3.1-70b-versatile"
	case "openrouter":
		return "openai/gpt-4o-mini"
	default:
		return "gpt-4o-mini"
	}
}
