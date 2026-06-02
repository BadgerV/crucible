package settings

import (
	"encoding/json"
	"net/http"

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
