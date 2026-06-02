package maps

import "github.com/crucible/crucible/internal/domain/knowledge"

// SkillStateDTO represents a skill state in API responses.
type SkillStateDTO struct {
	State             string   `json:"state"`
	DemonstratedLevel int      `json:"demonstratedLevel"`
	CorrectCount      int      `json:"correctCount"`
	TotalCount        int      `json:"totalCount"`
	ActivityTypes     []string `json:"activityTypes"`
	UnderPressure     bool     `json:"underPressure"`
	InterviewReady    bool     `json:"interviewReady"`
}

// SkillLevelDTO represents a skill level in API responses.
type SkillLevelDTO struct {
	Level       int    `json:"level"`
	Description string `json:"description"`
}

// SkillDTO represents a skill in API responses.
type SkillDTO struct {
	ID          string          `json:"id"`
	Slug        string          `json:"slug"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	SkillType   string          `json:"skillType"`
	SessionType string          `json:"sessionType"`
	MaxLevel    int             `json:"maxLevel"`
	SortOrder   int             `json:"sortOrder"`
	Levels      []SkillLevelDTO `json:"levels,omitempty"`
	State       *SkillStateDTO  `json:"state,omitempty"`
}

// CategoryDTO represents a skill category in API responses.
type CategoryDTO struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	SortOrder   int        `json:"sortOrder"`
	Skills      []SkillDTO `json:"skills,omitempty"`
}

// DomainDTO represents a domain in API responses.
type DomainDTO struct {
	ID          string        `json:"id"`
	Slug        string        `json:"slug"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	SortOrder   int           `json:"sortOrder"`
	Categories  []CategoryDTO `json:"categories,omitempty"`
}

// MapDetailDTO represents the full map detail response.
type MapDetailDTO struct {
	ID          string      `json:"id"`
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	MapType     string      `json:"mapType"`
	IsActive    bool        `json:"isActive"`
	Domains     []DomainDTO `json:"domains"`
}

// SkillDetailDTO represents the skill detail response.
type SkillDetailDTO struct {
	Skill SkillDTO       `json:"skill"`
	State *SkillStateDTO `json:"state"`
}

func stateToDTO(s *knowledge.SkillState) *SkillStateDTO {
	if s == nil {
		return nil
	}
	return &SkillStateDTO{
		State:             s.State,
		DemonstratedLevel: s.DemonstratedLevel,
		CorrectCount:      s.CorrectCount,
		TotalCount:        s.TotalCount,
		ActivityTypes:     s.ActivityTypes,
		UnderPressure:     s.UnderPressure,
		InterviewReady:    s.InterviewReady,
	}
}
