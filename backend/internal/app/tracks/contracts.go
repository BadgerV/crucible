package tracks

import (
	"context"

	"github.com/crucible/crucible/internal/domain/competency"
	"github.com/crucible/crucible/internal/domain/curriculum"
)

// CurriculumStore defines all curriculum persistence operations.
type CurriculumStore interface {
	ListTracks(ctx context.Context, mapID string) ([]curriculum.Track, error)
	GetTrack(ctx context.Context, trackID string) (*curriculum.Track, error)
	GetWeekWithLessons(ctx context.Context, weekID string) (*curriculum.Week, error)
	GetLesson(ctx context.Context, lessonID string) (*curriculum.Lesson, error)
	GetEnrollment(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error)
	GetAllEnrollments(ctx context.Context, userID string) ([]curriculum.Enrollment, error)
	Enroll(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error)
	MarkLessonComplete(ctx context.Context, userID, lessonID string) error
	GetLessonProgress(ctx context.Context, userID, weekID string) ([]string, error)
	SaveCheckpointResponse(ctx context.Context, resp curriculum.CheckpointResponse) error
	GetCheckpointResponse(ctx context.Context, userID, checkpointID string) (*curriculum.CheckpointResponse, error)
	GetWeekStatus(ctx context.Context, userID, weekID string) (*curriculum.WeekStatus, error)
	GetQuizForWeek(ctx context.Context, weekID string) (*curriculum.Quiz, error)
	GetExamForWeek(ctx context.Context, weekID string) (*curriculum.Exam, error)
	SaveQuizAttempt(ctx context.Context, userID, quizID string, score, maxScore int, passed bool, answers map[string]string) error
	UpdateEnrollmentWeek(ctx context.Context, userID, trackID string, newWeek int) error
}

// MapStore is the subset of map operations needed by the tracks service.
type MapStore interface {
	GetUserMap(ctx context.Context, userID string) (*competency.CompetencyMap, error)
}
