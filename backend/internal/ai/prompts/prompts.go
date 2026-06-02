package prompts

import (
	"fmt"
	"strings"

	"github.com/crucible/crucible/internal/domain/lab"
)

// GradingPromptInput is the data needed to build a grading prompt.
type GradingPromptInput struct {
	EnvironmentDescription string
	Objectives             []lab.Objective
	SessionType            lab.SessionType
	Commands               []lab.Command
	WrittenAnswer          string
	HintsUsed              int
	SkillName              string // optional — the skill being assessed
}

// BuildGradingSystem returns the system prompt for the grading model.
func BuildGradingSystem() string {
	return `You are a senior DevOps/SRE engineer evaluating a junior engineer's
diagnostic session. You are direct, specific, and technically accurate.

You MUST respond with ONLY valid JSON — no preamble, no explanation,
no markdown code fences. Just the raw JSON object.`
}

// BuildGradingPrompt builds the user message for the grading model.
func BuildGradingPrompt(input GradingPromptInput) string {
	var sb strings.Builder

	sb.WriteString("## Scenario\n")
	sb.WriteString(input.EnvironmentDescription)
	sb.WriteString("\n\n")

	sb.WriteString("## Objectives\n")
	for i, obj := range input.Objectives {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, obj.Text))
	}
	sb.WriteString("\n")

	if input.HintsUsed > 0 {
		sb.WriteString(fmt.Sprintf("## Hints Used: %d\n\n", input.HintsUsed))
	}

	switch input.SessionType {
	case lab.SessionTypeTerminal:
		sb.WriteString("## Commands Executed\n")
		if len(input.Commands) == 0 {
			sb.WriteString("(no commands entered)\n")
		} else {
			for _, cmd := range input.Commands {
				sb.WriteString(fmt.Sprintf("$ %s\n", cmd.Input))
			}
		}

	case lab.SessionTypeWritten:
		sb.WriteString("## Written Response\n")
		if input.WrittenAnswer == "" {
			sb.WriteString("(no response provided)\n")
		} else {
			sb.WriteString(input.WrittenAnswer)
		}
	}

	sb.WriteString(`

## Task

Evaluate this session and return a JSON object with this exact schema:

{
  "score": <integer 0-100>,
  "whatWasGood": ["<specific thing they did well>", ...],
  "whatWasMissing": ["<specific thing they missed or did wrong>", ...],
  "idealApproach": "<one paragraph describing the ideal diagnostic approach>",
  "keyCommands": ["<command they should have run>", ...],
  "conceptsToReview": [{"concept": "<name>", "why": "<why this matters>"}, ...]
}

Scoring guide:
- 90-100: Perfect diagnosis, all objectives met, efficient approach
- 75-89: Good diagnosis, most objectives met, minor gaps
- 55-74: Partial diagnosis, some objectives met, clear gaps
- 30-54: Attempted diagnosis but missed critical steps
- 0-29: No meaningful diagnostic work

For terminal sessions: evaluate the command sequence against what a senior
engineer would run. Focus on diagnostic efficiency, use of the right tools,
and whether the commands would actually reveal the cause.

For written sessions: evaluate the quality of reasoning, identification of
risks, clarity of recommendation, and specificity of mitigation steps.

Penalize hints: reduce score by 8 points per hint used.

Return ONLY the JSON object. No other text.`)

	return sb.String()
}
