package grader

import (
	"context"
	"github.com/crucible/crucible/internal/domain/lab"
)

// GradeRequest is the input to the grader.
type GradeRequest struct {
	EnvironmentDescription string
	Objectives             []lab.Objective
	SessionType            lab.SessionType
	Commands               []lab.Command  // terminal sessions
	WrittenAnswer          string         // written sessions
	HintsUsed              int
}

// Grader evaluates a lab session.
type Grader interface {
	Grade(ctx context.Context, req GradeRequest) (*lab.Feedback, int, error)
}

// MockGrader returns plausible placeholder feedback.
// Replaced by real AI grader in Prompt 7.
type MockGrader struct{}

func NewMockGrader() *MockGrader { return &MockGrader{} }

func (g *MockGrader) Grade(ctx context.Context, req GradeRequest) (*lab.Feedback, int, error) {
	score := 72

	// Reduce score based on hints used
	score -= req.HintsUsed * 8

	// For terminal sessions, check if any commands were entered
	if req.SessionType == lab.SessionTypeTerminal && len(req.Commands) == 0 {
		score = 20
	}

	// For written sessions, check if any text was written
	if req.SessionType == lab.SessionTypeWritten && len(req.WrittenAnswer) < 50 {
		score = 15
	}

	if score < 0 {
		score = 0
	}

	fb := &lab.Feedback{
		Score:    score,
		MaxScore: 100,
		WhatWasGood: []string{
			"Systematic diagnostic approach",
			"Checked relevant system indicators",
		},
		WhatWasMissing: []string{
			"Could have checked /proc/pressure/memory first",
			"OOM evidence in dmesg not examined",
		},
		IdealApproach: "Start with dmesg -T | grep 'killed process' to confirm OOM, " +
			"then examine the cgroup memory.events file to identify the limit being hit. " +
			"Finally check /proc/pressure/memory for PSI metrics.",
		KeyCommands: []string{
			"dmesg -T | grep -i 'killed process'",
			"cat /sys/fs/cgroup/memory.events",
			"cat /proc/pressure/memory",
		},
		ConceptsToReview: []lab.ConceptNote{
			{Concept: "PSI (Pressure Stall Information)", Why: "Critical for memory pressure diagnosis before reaching OOM"},
			{Concept: "cgroup v2 memory.events", Why: "Shows the actual cgroup limit being enforced"},
		},
	}

	// TODO: Replace with real AI grading in Prompt 7
	return fb, score, nil
}
