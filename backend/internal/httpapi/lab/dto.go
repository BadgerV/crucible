package lab

import "github.com/crucible/crucible/internal/domain/lab"

// EnvironmentDTO is returned in the environment browser.
type EnvironmentDTO struct {
	ID          string          `json:"id"`
	Slug        string          `json:"slug"`
	Name        string          `json:"name"`
	Topic       string          `json:"topic"`
	Difficulty  string          `json:"difficulty"`
	SessionType string          `json:"sessionType"`
	Description string          `json:"description"`
	Objectives  []lab.Objective `json:"objectives"`
	HintCount   int             `json:"hintCount"`
	IsAvailable bool            `json:"isAvailable"`
}

// SessionDTO is returned after creating or fetching a session.
type SessionDTO struct {
	ID            string        `json:"id"`
	EnvironmentID string        `json:"environmentId"`
	Status        string        `json:"status"`
	SessionType   string        `json:"sessionType"`
	Commands      []lab.Command `json:"commands"`
	WrittenAnswer *string       `json:"writtenAnswer,omitempty"`
	HintsUsed     int           `json:"hintsUsed"`
	Score         *int          `json:"score,omitempty"`
	MaxScore      int           `json:"maxScore"`
	Feedback      *lab.Feedback `json:"feedback,omitempty"`
	StartedAt     string        `json:"startedAt"`
	EndedAt       *string       `json:"endedAt,omitempty"`
}

// StartSessionRequest is the body for POST /api/v1/labs/:id/start.
type StartSessionRequest struct{}

// RecordCommandRequest is the body for POST /api/v1/lab-sessions/:id/commands.
type RecordCommandRequest struct {
	Input string `json:"input"`
}

// SubmitWrittenRequest is the body for POST /api/v1/lab-sessions/:id/written.
type SubmitWrittenRequest struct {
	Answer string `json:"answer"`
}

// FeedbackDTO is returned by the end session endpoint.
type FeedbackDTO struct {
	Score            int              `json:"score"`
	MaxScore         int              `json:"maxScore"`
	WhatWasGood      []string         `json:"whatWasGood"`
	WhatWasMissing   []string         `json:"whatWasMissing"`
	IdealApproach    string           `json:"idealApproach"`
	KeyCommands      []string         `json:"keyCommands"`
	ConceptsToReview []ConceptNoteDTO `json:"conceptsToReview"`
	HintsUsed        int              `json:"hintsUsed"`
	ScorePenalty     int              `json:"scorePenalty"`
}

// ConceptNoteDTO is a concept flagged for review.
type ConceptNoteDTO struct {
	Concept string `json:"concept"`
	Why     string `json:"why"`
}
