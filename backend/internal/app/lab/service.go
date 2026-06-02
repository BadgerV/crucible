package lab

import (
	"context"
	"errors"
	"fmt"
	"time"

	domlab "github.com/crucible/crucible/internal/domain/lab"
	"github.com/crucible/crucible/internal/grader"
)

// Service handles lab session use cases.
type Service struct {
	store     LabStore
	grader    SessionGrader
	knowledge KnowledgeUpdater // may be nil if not configured
}

func NewService(store LabStore, grader SessionGrader, knowledge KnowledgeUpdater) *Service {
	return &Service{store: store, grader: grader, knowledge: knowledge}
}

// ListEnvironments returns all available lab environments.
func (s *Service) ListEnvironments(ctx context.Context) ([]domlab.Environment, error) {
	return s.store.ListEnvironments(ctx)
}

// StartSession creates a new lab session for the given environment.
func (s *Service) StartSession(ctx context.Context, userID, envID string) (*domlab.Session, *domlab.Environment, error) {
	env, err := s.store.GetEnvironment(ctx, envID)
	if err != nil {
		return nil, nil, err
	}

	session, err := s.store.CreateSession(ctx, userID, envID, env.SessionType)
	if err != nil {
		return nil, nil, fmt.Errorf("lab service: create session: %w", err)
	}

	return session, env, nil
}

// RecordCommand adds a command to an active terminal session.
func (s *Service) RecordCommand(ctx context.Context, userID, sessionID, input string) error {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.UserID != userID {
		return domlab.ErrSessionNotOwned
	}
	if session.Status != domlab.StatusActive {
		return domlab.ErrSessionNotActive
	}

	cmd := domlab.Command{
		Input:  input,
		SeqNum: len(session.Commands) + 1,
		At:     time.Now().Format(time.RFC3339),
	}
	return s.store.AppendCommand(ctx, sessionID, cmd)
}

// RevealHint increments the hints counter for a session.
func (s *Service) RevealHint(ctx context.Context, userID, sessionID string) error {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.UserID != userID {
		return domlab.ErrSessionNotOwned
	}
	if session.Status != domlab.StatusActive {
		return domlab.ErrSessionNotActive
	}
	return s.store.IncrementHints(ctx, sessionID)
}

// SubmitWritten stores the written answer for a written session.
func (s *Service) SubmitWritten(ctx context.Context, userID, sessionID, answer string) error {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.UserID != userID {
		return domlab.ErrSessionNotOwned
	}
	if session.Status != domlab.StatusActive {
		return domlab.ErrSessionNotActive
	}
	return s.store.SetWrittenAnswer(ctx, sessionID, answer)
}

// EndSession grades and finalises a session.
func (s *Service) EndSession(ctx context.Context, userID, sessionID string) (*domlab.Session, *domlab.Feedback, error) {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return nil, nil, err
	}
	if session.UserID != userID {
		return nil, nil, domlab.ErrSessionNotOwned
	}
	if session.Status != domlab.StatusActive {
		// Already ended — return existing feedback
		return session, session.Feedback, nil
	}

	env, err := s.store.GetEnvironment(ctx, session.EnvironmentID)
	if err != nil {
		return nil, nil, err
	}

	written := ""
	if session.WrittenAnswer != nil {
		written = *session.WrittenAnswer
	}

	feedback, score, err := s.grader.Grade(ctx, grader.GradeRequest{
		UserID:                 userID,
		EnvironmentDescription: env.Description,
		Objectives:             env.Objectives,
		SessionType:            session.SessionType,
		Commands:               session.Commands,
		WrittenAnswer:          written,
		HintsUsed:              session.HintsUsed,
	})
	if err != nil {
		// Grading failed â use a minimal fallback score
		feedback = &domlab.Feedback{Score: 50, MaxScore: 100,
			WhatWasGood:    []string{"Attempted the session"},
			WhatWasMissing: []string{"Grading unavailable â AI provider not configured"},
		}
		score = 50
	}

	if err := s.store.CompleteSession(ctx, sessionID, score, feedback); err != nil {
		return nil, nil, fmt.Errorf("lab service: complete session: %w", err)
	}

	session.Status = domlab.StatusCompleted
	session.Feedback = feedback
	session.Score = &score

	// Update skill state if the environment is linked to a skill
	if s.knowledge != nil && env.SkillID != nil {
		skillState, getErr := s.knowledge.GetSkillState(ctx, userID, *env.SkillID)
		if getErr == nil {
			underPressure := false // lab sessions are not under pressure; exams are
			skillState.ApplyDemonstration(1, "lab", underPressure)
			_ = s.knowledge.UpsertSkillState(ctx, skillState)
		}
	}

	return session, feedback, nil

// AbandonSession marks a session as abandoned without grading.
func (s *Service) AbandonSession(ctx context.Context, userID, sessionID string) error {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, domlab.ErrSessionNotFound) {
			return nil
		}
		return err
	}
	if session.UserID != userID {
		return domlab.ErrSessionNotOwned
	}
	return s.store.AbandonSession(ctx, sessionID)
}

// GetSession returns a session (verifying ownership).
func (s *Service) GetSession(ctx context.Context, userID, sessionID string) (*domlab.Session, *domlab.Environment, error) {
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return nil, nil, err
	}
	if session.UserID != userID {
		return nil, nil, domlab.ErrSessionNotOwned
	}
	env, err := s.store.GetEnvironment(ctx, session.EnvironmentID)
	if err != nil {
		return nil, nil, err
	}
	return session, env, nil
}

// ListUserSessions returns all sessions for a user.
func (s *Service) ListUserSessions(ctx context.Context, userID string) ([]domlab.Session, error) {
	return s.store.ListUserSessions(ctx, userID)
}
