package settings

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/crucible/crucible/internal/ai/providers/anthropic"
	"github.com/crucible/crucible/internal/ai/providers/openai"
	"github.com/crucible/crucible/internal/ai/proxy"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	"github.com/crucible/crucible/internal/httpapi/respond"
	"github.com/crucible/crucible/internal/postgres"
	"github.com/crucible/crucible/internal/security/secretbox"
)

// Handler serves settings endpoints.
type Handler struct {
	repo *postgres.SettingsRepo
	box  *secretbox.Box
}

// NewHandler creates a new settings handler.
func NewHandler(repo *postgres.SettingsRepo, box *secretbox.Box) *Handler {
	return &Handler{repo: repo, box: box}
}

// saveProviderKeyRequest is the request body for saving a provider key.
type saveProviderKeyRequest struct {
	Provider    string `json:"provider"`
	APIKey      string `json:"apiKey"`
	Model       string `json:"model"`
}

// providerKeyResponse is a masked provider key returned to the client.
type providerKeyResponse struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	KeyLabel string `json:"keyLabel"`
	Model    string `json:"model"`
	IsActive bool   `json:"isActive"`
}

// ListProviderKeys returns all provider keys for the authenticated user.
// GET /api/v1/settings/provider-keys
func (h *Handler) ListProviderKeys(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	keys, err := h.repo.ListProviderKeys(r.Context(), user.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "settings_error", "Could not load provider keys")
		return
	}

	dtos := make([]providerKeyResponse, len(keys))
	for i, k := range keys {
		dtos[i] = providerKeyResponse{
			ID:       k.ID,
			Provider: k.Provider,
			KeyLabel: k.KeyLabel,
			Model:    k.Model,
			IsActive: k.IsActive,
		}
	}
	respond.JSON(w, http.StatusOK, dtos)
}

// SaveProviderKey saves or updates a provider API key.
// POST /api/v1/settings/provider-keys
func (h *Handler) SaveProviderKey(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	var req saveProviderKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	if req.Provider == "" || req.APIKey == "" {
		respond.Error(w, http.StatusBadRequest, "missing_fields", "Provider and apiKey are required")
		return
	}

	if req.Model == "" {
		req.Model = defaultModel(req.Provider)
	}

	encrypted, err := h.box.Encrypt([]byte(req.APIKey))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "encrypt_error", "Could not encrypt API key")
		return
	}

	if err := h.repo.SaveProviderKey(r.Context(), user.ID, req.Provider, encrypted, req.Model); err != nil {
		respond.Error(w, http.StatusInternalServerError, "save_error", "Could not save provider key")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func defaultModel(provider string) string {
	switch provider {
	case "openai":
		return "gpt-4o"
	case "anthropic":
		return "claude-sonnet-4-20250514"
	case "deepseek":
		return "deepseek-chat"
	case "groq":
		return "mixtral-8x7b-32768"
	default:
		return ""
	}
}

// testProviderKeyRequest is the request body for testing a provider key.
type testProviderKeyRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

// TestProviderKey tests whether a provider key works.
// POST /api/v1/settings/provider-keys/test
func (h *Handler) TestProviderKey(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	var req testProviderKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	// Test the key with a minimal completion
	testCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	// Create a temporary proxy config for testing (key is not yet encrypted/stored)
	cfg := proxy.ProviderConfig{
		Provider: req.Provider,
		APIKey:   req.APIKey,
		Model:    req.Model,
	}
	if cfg.Model == "" {
		cfg.Model = defaultModel(req.Provider)
	}

	// Use the appropriate client directly
	start := time.Now()
	var testErr error

	testReq := proxy.CompletionRequest{
		System:    "You are a test. Respond with only the word 'OK'.",
		Messages:  []proxy.Message{{Role: "user", Content: "ping"}},
		MaxTokens: 10,
	}

	var resp *proxy.CompletionResponse
	switch req.Provider {
	case "anthropic":
		anthropicClient := anthropic.New()
		resp, testErr = anthropicClient.Complete(testCtx, cfg, testReq)
	case "openai", "deepseek", "groq", "openrouter":
		openaiClient := openai.New()
		resp, testErr = openaiClient.Complete(testCtx, cfg, testReq)
	default:
		respond.Error(w, http.StatusBadRequest, "unknown_provider", "Unknown provider")
		return
	}

	latency := time.Since(start).Milliseconds()

	if testErr != nil {
		respond.OK(w, map[string]interface{}{
			"ok":      false,
			"error":   testErr.Error(),
			"latency": latency,
		})
		return
	}

	respond.OK(w, map[string]interface{}{
		"ok":      true,
		"latency": latency,
		"model":   resp.Model,
	})
}
