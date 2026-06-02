package grader

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/crucible/crucible/internal/ai/prompts"
	"github.com/crucible/crucible/internal/ai/proxy"
	"github.com/crucible/crucible/internal/domain/lab"
)

// GradeRequest is the input to the grader.
type GradeRequest struct {
	UserID                 string
	EnvironmentDescription string
	Objectives             []lab.Objective
	SessionType            lab.SessionType
	Commands               []lab.Command
	WrittenAnswer          string
	HintsUsed              int
	SkillName              string
}

// Grader evaluates a lab session.
type Grader interface {
	Grade(ctx context.Context, req GradeRequest) (*lab.Feedback, int, error)
}

// AIGrader uses an AI provider to evaluate sessions.
type AIGrader struct {
	p *proxy.Client
}

func NewAIGrader(p *proxy.Client) *AIGrader {
	return &AIGrader{p: p}
}

func (g *AIGrader) Grade(ctx context.Context, req GradeRequest) (*lab.Feedback, int, error) {
	promptInput := prompts.GradingPromptInput{
		EnvironmentDescription: req.EnvironmentDescription,
		Objectives:             req.Objectives,
		SessionType:            req.SessionType,
		Commands:               req.Commands,
		WrittenAnswer:          req.WrittenAnswer,
		HintsUsed:              req.HintsUsed,
		SkillName:              req.SkillName,
	}

	// Apply 30-second timeout
	gradeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := g.p.Complete(gradeCtx, req.UserID, proxy.CompletionRequest{
		System:      prompts.BuildGradingSystem(),
		Messages:    []proxy.Message{{Role: "user", Content: prompts.BuildGradingPrompt(promptInput)}},
		MaxTokens:   1024,
		Temperature: 0.2,
	})
	if err != nil {
		// Fall back to mock on error
		fmt.Printf("grader: AI call failed (%v), using mock fallback\n", err)
		return mockFeedback(req), mockScore(req), nil
	}

	feedback, score, err := parseGradingResponse(resp.Content, req.HintsUsed)
	if err != nil {
		fmt.Printf("grader: parse failed (%v), using mock fallback\n", err)
		return mockFeedback(req), mockScore(req), nil
	}

	return feedback, score, nil
}

// parseGradingResponse extracts structured feedback from the AI response text.
func parseGradingResponse(content string, hintsUsed int) (*lab.Feedback, int, error) {
	// Strip any markdown code fences the model might have added
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		lines := strings.Split(content, "\n")
		if len(lines) > 2 {
			content = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	type gradingJSON struct {
		Score          int      `json:"score"`
		WhatWasGood    []string `json:"whatWasGood"`
		WhatWasMissing []string `json:"whatWasMissing"`
		IdealApproach  string   `json:"idealApproach"`
		KeyCommands    []string `json:"keyCommands"`
		ConceptsToReview []struct {
			Concept string `json:"concept"`
			Why     string `json:"why"`
		} `json:"conceptsToReview"`
	}

	var parsed gradingJSON
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, 0, fmt.Errorf("parse grading JSON: %w (content: %q)", err, content[:minInt(len(content), 200)])
	}

	score := parsed.Score
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	concepts := make([]lab.ConceptNote, len(parsed.ConceptsToReview))
	for i, c := range parsed.ConceptsToReview {
		concepts[i] = lab.ConceptNote{Concept: c.Concept, Why: c.Why}
	}

	fb := &lab.Feedback{
		Score:            score,
		MaxScore:         100,
		WhatWasGood:      parsed.WhatWasGood,
		WhatWasMissing:   parsed.WhatWasMissing,
		IdealApproach:    parsed.IdealApproach,
		KeyCommands:      parsed.KeyCommands,
		ConceptsToReview: concepts,
	}

	if fb.WhatWasGood == nil {
		fb.WhatWasGood = []string{}
	}
	if fb.WhatWasMissing == nil {
		fb.WhatWasMissing = []string{}
	}
	if fb.KeyCommands == nil {
		fb.KeyCommands = []string{}
	}
	if fb.ConceptsToReview == nil {
		fb.ConceptsToReview = []lab.ConceptNote{}
	}

	return fb, score, nil
}

// ── Mock fallback ─────────────────────────────────────────────────────────────

// MockGrader returns placeholder feedback. Used when no AI provider is configured.
type MockGrader struct{}

func NewMockGrader() *MockGrader { return &MockGrader{} }

func (g *MockGrader) Grade(_ context.Context, req GradeRequest) (*lab.Feedback, int, error) {
	return mockFeedback(req), mockScore(req), nil
}

func mockScore(req GradeRequest) int {
	score := 72
	score -= req.HintsUsed * 8
	if req.SessionType == lab.SessionTypeTerminal && len(req.Commands) == 0 {
		score = 20
	}
	if req.SessionType == lab.SessionTypeWritten && len(req.WrittenAnswer) < 50 {
		score = 15
	}
	if score < 0 {
		score = 0
	}
	return score
}

func mockFeedback(req GradeRequest) *lab.Feedback {
	return &lab.Feedback{
		Score:    mockScore(req),
		MaxScore: 100,
		WhatWasGood: []string{
			"Attempted the session",
		},
		WhatWasMissing: []string{
			"Configure an AI provider in Settings for real feedback",
		},
		IdealApproach:  "Add an AI provider API key in Settings → Configuration to receive detailed grading.",
		KeyCommands:    []string{},
		ConceptsToReview: []lab.ConceptNote{},
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
