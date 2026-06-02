package curriculum

import "time"

// Track is a structured learning program tied to a competency map.
type Track struct {
	ID          string
	MapID       string
	Slug        string
	Name        string
	Description string
	TotalWeeks  int
	IsActive    bool
	SortOrder   int
	CreatedAt   time.Time
	Weeks       []Week
}

// Week is one learning week within a track.
type Week struct {
	ID          string
	TrackID     string
	WeekNumber  int
	Title       string
	Description string
	Lessons     []Lesson
	Quiz        *Quiz
	Exam        *Exam
}

// Lesson is a single content unit within a week.
type Lesson struct {
	ID               string
	TrackWeekID      string
	SkillID          *string
	LessonNumber     int
	Title            string
	Content          string
	EstimatedMinutes int
	Checkpoints      []Checkpoint
}

// Checkpoint is an inline question that blocks lesson progression.
type Checkpoint struct {
	ID           string
	LessonID     string
	OrderIndex   int
	Question     string
	QuestionType string
	Options      []string
	CorrectIndex *int
	IdealAnswer  *string
	Explanation  string
}

// Quiz is the daily knowledge check after all lessons in a week.
type Quiz struct {
	ID          string
	TrackWeekID string
	Title       string
	Questions   []QuizQuestion
}

// QuizQuestion is a single item in a quiz.
type QuizQuestion struct {
	ID           string
	QuizID       string
	OrderIndex   int
	Question     string
	QuestionType string
	Options      []string
	CorrectIndex *int
	IdealAnswer  *string
	Explanation  string
}

// Exam is the weekly assessment.
type Exam struct {
	ID            string
	TrackWeekID   string
	Title         string
	Description   string
	TimeLimitMins int
	PassingScore  int
}

// Enrollment tracks a user's progress through a track.
type Enrollment struct {
	ID          string
	UserID      string
	TrackID     string
	CurrentWeek int
	Status      string
	EnrolledAt  time.Time
	CompletedAt *time.Time
}

// LessonProgress records a user completing a lesson.
type LessonProgress struct {
	ID          string
	UserID      string
	LessonID    string
	CompletedAt time.Time
}

// CheckpointResponse records a user's answer to a checkpoint.
type CheckpointResponse struct {
	ID           string
	UserID       string
	CheckpointID string
	Answer       string
	IsCorrect    bool
	AttemptCount int
	RespondedAt  time.Time
}

// WeekStatus summarises a user's progress through a week.
type WeekStatus struct {
	WeekNumber       int
	Title            string
	LessonsCompleted int
	TotalLessons     int
	QuizTaken        bool
	ExamTaken        bool
	ExamPassed       bool
	IsCurrentWeek    bool
	IsLocked         bool
}
