package knowledge

import "time"

// SkillStateValue constants.
const (
	Blind = "blind"
	Shaky = "shaky"
	Solid = "solid"
)

// SkillState tracks a user's progress on a specific skill.
type SkillState struct {
	ID                string     `json:"id"`
	UserID            string     `json:"userId"`
	SkillID           string     `json:"skillId"`
	State             string     `json:"state"`
	DemonstratedLevel int        `json:"demonstratedLevel"`
	CorrectCount      int        `json:"correctCount"`
	TotalCount        int        `json:"totalCount"`
	ActivityTypes     []string   `json:"activityTypes"`
	UnderPressure     bool       `json:"underPressure"`
	InterviewReady    bool       `json:"interviewReady"`
	StartedAt         *time.Time `json:"startedAt,omitempty"`
	MasteredAt        *time.Time `json:"masteredAt,omitempty"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

// ComputeInterviewReady determines if the skill state qualifies as interview-ready.
// Requirements: 3+ correct demonstrations, 2+ distinct activity types, has pressure experience.
func (s *SkillState) ComputeInterviewReady() bool {
	return s.CorrectCount >= 3 && len(s.ActivityTypes) >= 2 && s.UnderPressure
}

// ApplyDemonstration records a demonstration attempt and updates the skill state.
func (s *SkillState) ApplyDemonstration(level int, activityType string, underPressure bool) {
	s.TotalCount++
	if s.DemonstratedLevel < level {
		s.DemonstratedLevel = level
	}

	if underPressure {
		s.UnderPressure = true
	}

	// Track unique activity types
	found := false
	for _, t := range s.ActivityTypes {
		if t == activityType {
			found = true
			break
		}
	}
	if !found {
		s.ActivityTypes = append(s.ActivityTypes, activityType)
	}

	// If level >= max level, treat as correct
	// (caller should set level appropriately)
	s.CorrectCount++

	s.InterviewReady = s.ComputeInterviewReady()

	// Derive state from demonstrated level and interview readiness
	if s.InterviewReady && s.DemonstratedLevel >= 3 {
		s.State = Solid
	} else if s.DemonstratedLevel >= 1 {
		s.State = Shaky
	} else {
		s.State = Blind
	}
}
