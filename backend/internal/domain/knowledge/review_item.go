package knowledge

import "time"

// ReviewItem is a skill flagged for spaced repetition review.
type ReviewItem struct {
	ID         string
	UserID     string
	SkillID    string
	SkillName  string
	SkillType  string
	DomainName string
	Urgency    string // high | medium | low
	Note       string
	DueAt      time.Time
	Resolved   bool
	CreatedAt  time.Time
}
