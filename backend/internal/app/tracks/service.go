package tracks

import (
	"context"
	"errors"
	"fmt"

	"github.com/crucible/crucible/internal/domain/curriculum"
)

// Service handles curriculum use cases.
type Service struct {
	curriculum CurriculumStore
	maps       MapStore
}

// NewService creates a new curriculum service.
func NewService(curriculum CurriculumStore, maps MapStore) *Service {
	return &Service{curriculum: curriculum, maps: maps}
}

// CheckpointResult is returned after a user answers a checkpoint.
type CheckpointResult struct {
	IsCorrect   bool
	Explanation string
	CanContinue bool
}

// ListTracksForUser returns all available tracks for the user's active map,
// annotated with enrollment status.
func (s *Service) ListTracksForUser(ctx context.Context, userID string) ([]curriculum.Track, []curriculum.Enrollment, error) {
	userMap, err := s.maps.GetUserMap(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("tracks service: get user map: %w", err)
	}

	tracks, err := s.curriculum.ListTracks(ctx, userMap.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("tracks service: list tracks: %w", err)
	}

	enrollments, err := s.curriculum.GetAllEnrollments(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("tracks service: get enrollments: %w", err)
	}

	return tracks, enrollments, nil
}

// GetTrackDetail returns a track with its weeks, annotated with week statuses.
func (s *Service) GetTrackDetail(ctx context.Context, userID, trackID string) (*curriculum.Track, []curriculum.WeekStatus, error) {
	track, err := s.curriculum.GetTrack(ctx, trackID)
	if err != nil {
		return nil, nil, err
	}

	var statuses []curriculum.WeekStatus
	for _, week := range track.Weeks {
		status, err := s.curriculum.GetWeekStatus(ctx, userID, week.ID)
		if err != nil {
			return nil, nil, err
		}
		status.IsCurrentWeek = false // determined by caller
		statuses = append(statuses, *status)
	}

	return track, statuses, nil
}

// EnrollUser enrolls a user in a track.
func (s *Service) EnrollUser(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error) {
	return s.curriculum.Enroll(ctx, userID, trackID)
}

// GetEnrollmentForTrack returns a user's enrollment in a specific track.
func (s *Service) GetEnrollmentForTrack(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error) {
	return s.curriculum.GetEnrollment(ctx, userID, trackID)
}

// GetCurrentWeek returns the user's current week for a track.
func (s *Service) GetCurrentWeek(ctx context.Context, userID, trackID string) (*curriculum.Week, *curriculum.WeekStatus, error) {
	enrollment, err := s.curriculum.GetEnrollment(ctx, userID, trackID)
	if errors.Is(err, curriculum.ErrTrackNotFound) {
		return nil, nil, curriculum.ErrNotEnrolled
	}
	if err != nil {
		return nil, nil, err
	}

	track, err := s.curriculum.GetTrack(ctx, trackID)
	if err != nil {
		return nil, nil, err
	}

	var targetWeek *curriculum.Week
	for i := range track.Weeks {
		if track.Weeks[i].WeekNumber == enrollment.CurrentWeek {
			targetWeek = &track.Weeks[i]
			break
		}
	}
	if targetWeek == nil {
		return nil, nil, fmt.Errorf("week %d not found in track", enrollment.CurrentWeek)
	}

	week, err := s.curriculum.GetWeekWithLessons(ctx, targetWeek.ID)
	if err != nil {
		return nil, nil, err
	}

	status, err := s.curriculum.GetWeekStatus(ctx, userID, week.ID)
	if err != nil {
		return nil, nil, err
	}
	status.IsCurrentWeek = true

	return week, status, nil
}

// CompleteLesson marks a lesson done.
func (s *Service) CompleteLesson(ctx context.Context, userID, lessonID string) error {
	return s.curriculum.MarkLessonComplete(ctx, userID, lessonID)
}

// GetLessonProgress returns completed lesson IDs for a user in a given week.
func (s *Service) GetLessonProgress(ctx context.Context, userID, weekID string) ([]string, error) {
	return s.curriculum.GetLessonProgress(ctx, userID, weekID)
}

// GetLessonDetail returns a lesson with its checkpoints and completion status.
func (s *Service) GetLessonDetail(ctx context.Context, userID, lessonID string) (*curriculum.Lesson, bool, error) {
	lesson, err := s.curriculum.GetLesson(ctx, lessonID)
	if err != nil {
		return nil, false, err
	}

	progress, _ := s.curriculum.GetLessonProgress(ctx, userID, lesson.TrackWeekID)
	completed := false
	for _, id := range progress {
		if id == lessonID {
			completed = true
			break
		}
	}

	return lesson, completed, nil
}

// GetCheckpointResponse returns a user's response to a specific checkpoint.
func (s *Service) GetCheckpointResponse(ctx context.Context, userID, checkpointID string) (*curriculum.CheckpointResponse, error) {
	return s.curriculum.GetCheckpointResponse(ctx, userID, checkpointID)
}

// AnswerCheckpoint evaluates a checkpoint answer and saves the response.
func (s *Service) AnswerCheckpoint(ctx context.Context, userID, lessonID, checkpointID, answer string) (*CheckpointResult, error) {
	lesson, _, err := s.GetLessonDetail(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}

	var checkpoint *curriculum.Checkpoint
	for i := range lesson.Checkpoints {
		if lesson.Checkpoints[i].ID == checkpointID {
			checkpoint = &lesson.Checkpoints[i]
			break
		}
	}
	if checkpoint == nil {
		return nil, curriculum.ErrCheckpointNotFound
	}

	isCorrect := false
	switch checkpoint.QuestionType {
	case "mc":
		if checkpoint.CorrectIndex != nil && answer == fmt.Sprintf("%d", *checkpoint.CorrectIndex) {
			isCorrect = true
		}
	case "written":
		isCorrect = true // AI grading wired in later
	}

	resp := curriculum.CheckpointResponse{
		UserID:       userID,
		CheckpointID: checkpointID,
		Answer:       answer,
		IsCorrect:    isCorrect,
	}
	if err := s.curriculum.SaveCheckpointResponse(ctx, resp); err != nil {
		return nil, fmt.Errorf("answer checkpoint: %w", err)
	}

	return &CheckpointResult{
		IsCorrect:   isCorrect,
		Explanation: checkpoint.Explanation,
		CanContinue: isCorrect,
	}, nil
}
