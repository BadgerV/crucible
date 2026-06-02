package tracks

// TrackSummaryDTO is returned in the track list.
type TrackSummaryDTO struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TotalWeeks  int    `json:"totalWeeks"`
	Enrolled    bool   `json:"enrolled"`
	CurrentWeek int    `json:"currentWeek,omitempty"`
	Status      string `json:"status,omitempty"`
}

// WeekSummaryDTO is a week shown in the track detail.
type WeekSummaryDTO struct {
	WeekNumber       int    `json:"weekNumber"`
	Title            string `json:"title"`
	LessonsCompleted int    `json:"lessonsCompleted"`
	TotalLessons     int    `json:"totalLessons"`
	QuizTaken        bool   `json:"quizTaken"`
	ExamTaken        bool   `json:"examTaken"`
	IsCurrentWeek    bool   `json:"isCurrentWeek"`
	IsLocked         bool   `json:"isLocked"`
}

// TrackDetailDTO is the full track with week statuses.
type TrackDetailDTO struct {
	ID          string           `json:"id"`
	Slug        string           `json:"slug"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	TotalWeeks  int              `json:"totalWeeks"`
	Enrolled    bool             `json:"enrolled"`
	CurrentWeek int              `json:"currentWeek"`
	Weeks       []WeekSummaryDTO `json:"weeks"`
}

// LessonDTO is a lesson without full content (for lists).
type LessonDTO struct {
	ID               string `json:"id"`
	LessonNumber     int    `json:"lessonNumber"`
	Title            string `json:"title"`
	EstimatedMinutes int    `json:"estimatedMinutes"`
	Completed        bool   `json:"completed"`
	IsCurrent        bool   `json:"isCurrent"`
	IsLocked         bool   `json:"isLocked"`
}

// LessonDetailDTO includes full content and checkpoints.
type LessonDetailDTO struct {
	ID               string          `json:"id"`
	LessonNumber     int             `json:"lessonNumber"`
	Title            string          `json:"title"`
	Content          string          `json:"content"`
	EstimatedMinutes int             `json:"estimatedMinutes"`
	Checkpoints      []CheckpointDTO `json:"checkpoints"`
	Completed        bool            `json:"completed"`
}

// CheckpointDTO is a checkpoint question.
type CheckpointDTO struct {
	ID                string   `json:"id"`
	OrderIndex        int      `json:"orderIndex"`
	Question          string   `json:"question"`
	QuestionType      string   `json:"questionType"`
	Options           []string `json:"options,omitempty"`
	Answered          bool     `json:"answered"`
	AnsweredCorrectly bool     `json:"answeredCorrectly"`
}

// WeekDetailDTO is a week with lesson list and status.
type WeekDetailDTO struct {
	ID           string      `json:"id"`
	WeekNumber   int         `json:"weekNumber"`
	Title        string      `json:"title"`
	Lessons      []LessonDTO `json:"lessons"`
	QuizTaken    bool        `json:"quizTaken"`
	QuizUnlocked bool        `json:"quizUnlocked"`
	ExamDay      string      `json:"examDay"`
}

// CheckpointAnswerRequest is the body for POST /checkpoints/:id/answer.
type CheckpointAnswerRequest struct {
	LessonID string `json:"lessonId"`
	Answer   string `json:"answer"`
}

// CheckpointResultDTO is returned after answering a checkpoint.
type CheckpointResultDTO struct {
	IsCorrect   bool   `json:"isCorrect"`
	Explanation string `json:"explanation"`
	CanContinue bool   `json:"canContinue"`
}
