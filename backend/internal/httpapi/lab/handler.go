package lab

import (
	"encoding/json"
	"errors"
	"net/http"

	applab "github.com/crucible/crucible/internal/app/lab"
	domlab "github.com/crucible/crucible/internal/domain/lab"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	"github.com/crucible/crucible/internal/httpapi/respond"
)

// Handler serves lab endpoints.
type Handler struct{ svc *applab.Service }

func NewHandler(svc *applab.Service) *Handler { return &Handler{svc: svc} }

// ListEnvironments serves GET /api/v1/labs
func (h *Handler) ListEnvironments(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	envs, err := h.svc.ListEnvironments(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "lab_error", "Could not load environments")
		return
	}

	dtos := make([]EnvironmentDTO, len(envs))
	for i, e := range envs {
		dtos[i] = EnvironmentDTO{
			ID: e.ID, Slug: e.Slug, Name: e.Name, Topic: e.Topic,
			Difficulty: e.Difficulty, SessionType: string(e.SessionType),
			Description: e.Description, Objectives: e.Objectives,
			HintCount: len(e.Hints), IsAvailable: e.IsAvailable,
		}
	}
	respond.OK(w, dtos)
}

// StartSession serves POST /api/v1/labs/{id}/start
func (h *Handler) StartSession(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	envID := r.PathValue("id")
	session, env, err := h.svc.StartSession(r.Context(), su.ID, envID)
	if errors.Is(err, domlab.ErrEnvironmentNotFound) {
		respond.Error(w, http.StatusNotFound, "env_not_found", "Environment not found")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "session_error", "Could not start session")
		return
	}

	respond.OK(w, map[string]interface{}{
		"session": sessionToDTO(session),
		"environment": EnvironmentDTO{
			ID: env.ID, Slug: env.Slug, Name: env.Name, Topic: env.Topic,
			Difficulty: env.Difficulty, SessionType: string(env.SessionType),
			Description: env.Description, Objectives: env.Objectives,
			HintCount: len(env.Hints), IsAvailable: env.IsAvailable,
		},
	})
}

// RecordCommand serves POST /api/v1/lab-sessions/{id}/commands
func (h *Handler) RecordCommand(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	sessionID := r.PathValue("id")
	var req RecordCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}
	if req.Input == "" {
		respond.Error(w, http.StatusBadRequest, "empty_command", "Command cannot be empty")
		return
	}

	if err := h.svc.RecordCommand(r.Context(), su.ID, sessionID, req.Input); err != nil {
		if errors.Is(err, domlab.ErrSessionNotActive) {
			respond.Error(w, http.StatusConflict, "session_ended", "Session is no longer active")
			return
		}
		if errors.Is(err, domlab.ErrSessionNotOwned) {
			respond.Error(w, http.StatusForbidden, "forbidden", "Not your session")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "command_error", "Could not record command")
		return
	}

	respond.OK(w, map[string]string{"status": "recorded"})
}

// RevealHint serves POST /api/v1/lab-sessions/{id}/hints
func (h *Handler) RevealHint(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	sessionID := r.PathValue("id")
	if err := h.svc.RevealHint(r.Context(), su.ID, sessionID); err != nil {
		respond.Error(w, http.StatusInternalServerError, "hint_error", "Could not reveal hint")
		return
	}
	respond.OK(w, map[string]string{"status": "hint_revealed"})
}

// SubmitWritten serves POST /api/v1/lab-sessions/{id}/written
func (h *Handler) SubmitWritten(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	sessionID := r.PathValue("id")
	var req SubmitWrittenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}
	if err := h.svc.SubmitWritten(r.Context(), su.ID, sessionID, req.Answer); err != nil {
		respond.Error(w, http.StatusInternalServerError, "written_error", "Could not save answer")
		return
	}
	respond.OK(w, map[string]string{"status": "saved"})
}

// EndSession serves POST /api/v1/lab-sessions/{id}/end
func (h *Handler) EndSession(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	sessionID := r.PathValue("id")
	_, feedback, err := h.svc.EndSession(r.Context(), su.ID, sessionID)
	if errors.Is(err, domlab.ErrSessionNotOwned) {
		respond.Error(w, http.StatusForbidden, "forbidden", "Not your session")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "end_error", "Could not end session")
		return
	}

	dto := FeedbackDTO{MaxScore: 100}
	if feedback != nil {
		dto.Score = feedback.Score
		dto.MaxScore = feedback.MaxScore
		dto.WhatWasGood = feedback.WhatWasGood
		dto.WhatWasMissing = feedback.WhatWasMissing
		dto.IdealApproach = feedback.IdealApproach
		dto.KeyCommands = feedback.KeyCommands
		for _, c := range feedback.ConceptsToReview {
			dto.ConceptsToReview = append(dto.ConceptsToReview, ConceptNoteDTO{
				Concept: c.Concept, Why: c.Why,
			})
		}
	}
	respond.OK(w, dto)
}

// GetSession serves GET /api/v1/lab-sessions/{id}
func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	su := middleware.AuthenticatedUser(r)
	if su == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}
	sessionID := r.PathValue("id")
	session, _, err := h.svc.GetSession(r.Context(), su.ID, sessionID)
	if errors.Is(err, domlab.ErrSessionNotFound) {
		respond.Error(w, http.StatusNotFound, "session_not_found", "Session not found")
		return
	}
	if errors.Is(err, domlab.ErrSessionNotOwned) {
		respond.Error(w, http.StatusForbidden, "forbidden", "Not your session")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "session_error", "Could not load session")
		return
	}
	respond.OK(w, sessionToDTO(session))
}

func sessionToDTO(s *domlab.Session) SessionDTO {
	dto := SessionDTO{
		ID: s.ID, EnvironmentID: s.EnvironmentID,
		Status: string(s.Status), SessionType: string(s.SessionType),
		Commands: s.Commands, WrittenAnswer: s.WrittenAnswer,
		HintsUsed: s.HintsUsed, Score: s.Score, MaxScore: s.MaxScore,
		Feedback: s.Feedback, StartedAt: s.StartedAt.Format("2006-01-02T15:04:05Z"),
	}
	if s.EndedAt != nil {
		t := s.EndedAt.Format("2006-01-02T15:04:05Z")
		dto.EndedAt = &t
	}
	if dto.Commands == nil {
		dto.Commands = []domlab.Command{}
	}
	return dto
}
