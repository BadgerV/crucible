package lab

import (
	"encoding/json"
	"time"
)

// SessionType distinguishes terminal from written lab sessions.
type SessionType string

const (
	SessionTypeTerminal SessionType = "terminal"
	SessionTypeWritten  SessionType = "written"
)

// SessionStatus is the lifecycle state of a lab session.
type SessionStatus string

const (
	StatusActive    SessionStatus = "active"
	StatusCompleted SessionStatus = "completed"
	StatusAbandoned SessionStatus = "abandoned"
)

// Environment is a pre-defined broken scenario available as a lab.
type Environment struct {
	ID          string
	Slug        string
	Name        string
	Topic       string
	Difficulty  string
	SessionType SessionType
	Description string
	Objectives  []Objective
	Hints       []string
	SkillID     *string
	IsAvailable bool
	SortOrder   int
	CreatedAt   time.Time
}

// Objective is one goal within a lab environment.
type Objective struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Command is a single command entry in the terminal session history.
type Command struct {
	Input  string `json:"input"`
	SeqNum int    `json:"seqNum"`
	At     string `json:"at"`
}

// Feedback is the structured AI evaluation result.
type Feedback struct {
	Score            int           `json:"score"`
	MaxScore         int           `json:"maxScore"`
	WhatWasGood      []string      `json:"whatWasGood"`
	WhatWasMissing   []string      `json:"whatWasMissing"`
	IdealApproach    string        `json:"idealApproach"`
	KeyCommands      []string      `json:"keyCommands"`
	ConceptsToReview []ConceptNote `json:"conceptsToReview"`
}

// ConceptNote is a skill flagged for further review after a session.
type ConceptNote struct {
	Concept string `json:"concept"`
	Why     string `json:"why"`
}

// Session is a single user attempt at a lab environment.
type Session struct {
	ID            string
	UserID        string
	EnvironmentID string
	Status        SessionStatus
	SessionType   SessionType
	Commands      []Command
	WrittenAnswer *string
	HintsUsed     int
	Score         *int
	MaxScore      int
	Feedback      *Feedback
	StartedAt     time.Time
	EndedAt       *time.Time
}

// ObjectivesJSON marshals objectives to JSONB.
func MarshalObjectives(objs []Objective) ([]byte, error) {
	return json.Marshal(objs)
}

// UnmarshalObjectives parses JSONB into objectives.
func UnmarshalObjectives(data []byte) ([]Objective, error) {
	var objs []Objective
	if err := json.Unmarshal(data, &objs); err != nil {
		return nil, err
	}
	return objs, nil
}
