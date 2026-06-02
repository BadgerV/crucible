package competency

import "time"

// MapType constants.
const (
	Curated   = "curated"
	Generated = "generated"
)

// SkillType constants.
const (
	SkillCMD  = "CMD"
	SkillCONCEPT = "CONCEPT"
	SkillPATTERN = "PATTERN"
	SkillJUDGMENT = "JUDGMENT"
	SkillCOMM    = "COMM"
)

// SessionType constants.
const (
	SessionTerminal = "Terminal"
	SessionWritten  = "Written"
)

// CompetencyMap represents a curated or generated competency map.
type CompetencyMap struct {
	ID          string    `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	MapType     string    `json:"mapType"`
	IsActive    bool      `json:"isActive"`
	Domains     []Domain  `json:"domains,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Domain represents a domain within a competency map.
type Domain struct {
	ID          string     `json:"id"`
	MapID       string     `json:"mapId"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	SortOrder   int        `json:"sortOrder"`
	Categories  []Category `json:"categories,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// Category represents a skill category within a domain.
type Category struct {
	ID          string  `json:"id"`
	DomainID    string  `json:"domainId"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	SortOrder   int     `json:"sortOrder"`
	Skills      []Skill `json:"skills,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Skill represents a learnable skill within a category.
type Skill struct {
	ID          string         `json:"id"`
	CategoryID  string         `json:"categoryId"`
	Slug        string         `json:"slug"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	SkillType   string         `json:"skillType"`
	SessionType string         `json:"sessionType"`
	MaxLevel    int            `json:"maxLevel"`
	SortOrder   int            `json:"sortOrder"`
	Levels      []SkillLevel   `json:"levels,omitempty"`
	Prereqs     []Prerequisite `json:"prereqs,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
}

// SkillLevel represents a level description for a skill.
type SkillLevel struct {
	ID          string    `json:"id"`
	SkillID     string    `json:"skillId"`
	Level       int       `json:"level"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Prerequisite represents a prerequisite relationship between skills.
type Prerequisite struct {
	ID       string `json:"id"`
	SkillID  string `json:"skillId"`
	PrereqID string `json:"prereqId"`
	IsHard   bool   `json:"isHard"`
}
