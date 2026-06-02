package knowledge

import "time"

// ReviewItem represents a skill that is due for review.
type ReviewItem struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	SkillID   string    `json:"skillId"`
	SkillName string    `json:"skillName"`
	Level     int       `json:"level"`
	DueAt     time.Time `json:"dueAt"`
	Urgency   string    `json:"urgency"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}
