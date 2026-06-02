package curriculum

import "errors"

var (
	ErrTrackNotFound      = errors.New("track not found")
	ErrNotEnrolled        = errors.New("user not enrolled in track")
	ErrLessonNotFound     = errors.New("lesson not found")
	ErrCheckpointNotFound = errors.New("checkpoint not found")
	ErrAlreadyCompleted   = errors.New("already completed")
	ErrExamAlreadyTaken   = errors.New("exam already attempted — one attempt only")
)
