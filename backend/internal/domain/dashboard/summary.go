package dashboard

// Summary is the top-level dashboard view for a user.
type Summary struct {
	DayNumber       int    `json:"dayNumber"`
	TrackName       string `json:"trackName,omitempty"`
	WeekNumber      int    `json:"weekNumber,omitempty"`
	WeekTitle       string `json:"weekTitle,omitempty"`
	LessonsThisWeek int    `json:"lessonsThisWeek"`
	LessonsComplete int    `json:"lessonsComplete"`
	SkillsSolid     int    `json:"skillsSolid"`
	SkillsShaky     int    `json:"skillsShaky"`
	SkillsBlind     int    `json:"skillsBlind"`
	SkillsTotal     int    `json:"skillsTotal"`
	InterviewReady   int    `json:"interviewReady"`
	ReviewQueueSize int    `json:"reviewQueueSize"`
	HasProvider     bool   `json:"hasProvider"`
	IsFirstDay      bool   `json:"isFirstDay"`
}
