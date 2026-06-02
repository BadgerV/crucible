package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/crucible/crucible/internal/app/auth"
	"github.com/crucible/crucible/internal/domain/user"
	"github.com/crucible/crucible/internal/httpapi/respond"
	"github.com/crucible/crucible/internal/security/sessioncookie"
)

// Handler serves auth HTTP endpoints.
type Handler struct {
	svc    *auth.Service
	secure bool
}

// New creates a new auth HTTP handler.
func New(svc *auth.Service, secure bool) *Handler {
	return &Handler{svc: svc, secure: secure}
}

func toUserResponse(u *user.User) UserResponse {
	return UserResponse{
		ID:                u.ID,
		Email:             u.Email,
		Name:              u.Name,
		OnboardingComplete: u.OnboardingComplete,
	}
}

// Signup handles user registration.
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.Password != req.ConfirmPassword {
		respond.Error(w, http.StatusBadRequest, "passwords do not match")
		return
	}

	result, err := h.svc.Signup(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if errors.Is(err, auth.ErrEmailTaken) {
			respond.Error(w, http.StatusConflict, "email already registered")
			return
		}
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sessioncookie.Set(w, result.Token, h.secure)
	respond.JSON(w, http.StatusCreated, toUserResponse(result.User))
}

// Login handles user authentication.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid json")
		return
	}

	result, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			respond.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sessioncookie.Set(w, result.Token, h.secure)
	respond.JSON(w, http.StatusOK, toUserResponse(result.User))
}

// Logout handles session destruction.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, err := sessioncookie.Get(r)
	if err == nil {
		tokenHash := sessioncookie.HashToken(token)
		result, meErr := h.svc.Me(r.Context(), tokenHash)
		if meErr == nil {
			_ = h.svc.Logout(r.Context(), result.Session.ID)
		}
	}

	sessioncookie.Clear(w)
	respond.JSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

// Me returns the current authenticated user.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	token, err := sessioncookie.Get(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "no_session")
		return
	}

	tokenHash := sessioncookie.HashToken(token)
	result, err := h.svc.Me(r.Context(), tokenHash)
	if err != nil {
		sessioncookie.Clear(w)
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "invalid_session")
		return
	}

	respond.JSON(w, http.StatusOK, toUserResponse(result.User))
}

// CompleteOnboarding marks the current user's onboarding as complete.
func (h *Handler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	panic("TODO")
}
