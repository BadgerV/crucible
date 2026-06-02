package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/crucible/crucible/internal/domain/curriculum"
)

// CurriculumRepo persists curriculum data.
type CurriculumRepo struct {
	*DB
}

// NewCurriculumRepo creates a new CurriculumRepo.
func NewCurriculumRepo(db *DB) *CurriculumRepo {
	return &CurriculumRepo{db}
}

// ListTracks returns all active tracks for a given map.
func (r *CurriculumRepo) ListTracks(ctx context.Context, mapID string) ([]curriculum.Track, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, map_id, slug, name, description, total_weeks, is_active, sort_order, created_at
		FROM tracks WHERE map_id = $1 AND is_active = TRUE ORDER BY sort_order
	`, mapID)
	if err != nil {
		return nil, fmt.Errorf("list tracks: %w", err)
	}
	defer rows.Close()

	var tracks []curriculum.Track
	for rows.Next() {
		var t curriculum.Track
		if err := rows.Scan(&t.ID, &t.MapID, &t.Slug, &t.Name, &t.Description, &t.TotalWeeks, &t.IsActive, &t.SortOrder, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan track: %w", err)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// GetTrack returns a single track with all its weeks (no lessons loaded).
func (r *CurriculumRepo) GetTrack(ctx context.Context, trackID string) (*curriculum.Track, error) {
	t := &curriculum.Track{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, map_id, slug, name, description, total_weeks, is_active, sort_order, created_at
		FROM tracks WHERE id = $1
	`, trackID).Scan(&t.ID, &t.MapID, &t.Slug, &t.Name, &t.Description, &t.TotalWeeks, &t.IsActive, &t.SortOrder, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}

	rows, err := r.Pool.Query(ctx, `
		SELECT id, track_id, week_number, title, description
		FROM track_weeks WHERE track_id = $1 ORDER BY week_number
	`, trackID)
	if err != nil {
		return nil, fmt.Errorf("get track weeks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var w curriculum.Week
		if err := rows.Scan(&w.ID, &w.TrackID, &w.WeekNumber, &w.Title, &w.Description); err != nil {
			return nil, fmt.Errorf("scan week: %w", err)
		}
		t.Weeks = append(t.Weeks, w)
	}
	return t, rows.Err()
}

// GetWeekWithLessons returns a single week with all its lessons and checkpoints.
func (r *CurriculumRepo) GetWeekWithLessons(ctx context.Context, weekID string) (*curriculum.Week, error) {
	w := &curriculum.Week{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, track_id, week_number, title, description
		FROM track_weeks WHERE id = $1
	`, weekID).Scan(&w.ID, &w.TrackID, &w.WeekNumber, &w.Title, &w.Description)
	if err != nil {
		return nil, fmt.Errorf("get week: %w", err)
	}

	rows, err := r.Pool.Query(ctx, `
		SELECT id, track_week_id, skill_id, lesson_number, title, content, estimated_minutes
		FROM lessons WHERE track_week_id = $1 ORDER BY lesson_number
	`, weekID)
	if err != nil {
		return nil, fmt.Errorf("get week lessons: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var l curriculum.Lesson
		if err := rows.Scan(&l.ID, &l.TrackWeekID, &l.SkillID, &l.LessonNumber, &l.Title, &l.Content, &l.EstimatedMinutes); err != nil {
			return nil, fmt.Errorf("scan lesson: %w", err)
		}

		cpRows, err := r.Pool.Query(ctx, `
			SELECT id, lesson_id, order_index, question, question_type, options, correct_index, ideal_answer, explanation
			FROM lesson_checkpoints WHERE lesson_id = $1 ORDER BY order_index
		`, l.ID)
		if err != nil {
			return nil, fmt.Errorf("get checkpoints: %w", err)
		}

		for cpRows.Next() {
			var cp curriculum.Checkpoint
			var opts []byte
			if err := cpRows.Scan(&cp.ID, &cp.LessonID, &cp.OrderIndex, &cp.Question, &cp.QuestionType, &opts, &cp.CorrectIndex, &cp.IdealAnswer, &cp.Explanation); err != nil {
				cpRows.Close()
				return nil, fmt.Errorf("scan checkpoint: %w", err)
			}
			if opts != nil {
				json.Unmarshal(opts, &cp.Options)
			}
			l.Checkpoints = append(l.Checkpoints, cp)
		}
		cpRows.Close()
		if err := cpRows.Err(); err != nil {
			return nil, fmt.Errorf("checkpoint rows: %w", err)
		}

		w.Lessons = append(w.Lessons, l)
	}
	return w, rows.Err()
}

// GetLesson returns a single lesson with its checkpoints.
func (r *CurriculumRepo) GetLesson(ctx context.Context, lessonID string) (*curriculum.Lesson, error) {
	l := &curriculum.Lesson{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, track_week_id, skill_id, lesson_number, title, content, estimated_minutes
		FROM lessons WHERE id = $1
	`, lessonID).Scan(&l.ID, &l.TrackWeekID, &l.SkillID, &l.LessonNumber, &l.Title, &l.Content, &l.EstimatedMinutes)
	if err != nil {
		return nil, fmt.Errorf("get lesson: %w", err)
	}

	cpRows, err := r.Pool.Query(ctx, `
		SELECT id, lesson_id, order_index, question, question_type, options, correct_index, ideal_answer, explanation
		FROM lesson_checkpoints WHERE lesson_id = $1 ORDER BY order_index
	`, lessonID)
	if err != nil {
		return nil, fmt.Errorf("get lesson checkpoints: %w", err)
	}
	defer cpRows.Close()

	for cpRows.Next() {
		var cp curriculum.Checkpoint
		var opts []byte
		if err := cpRows.Scan(&cp.ID, &cp.LessonID, &cp.OrderIndex, &cp.Question, &cp.QuestionType, &opts, &cp.CorrectIndex, &cp.IdealAnswer, &cp.Explanation); err != nil {
			return nil, fmt.Errorf("scan checkpoint: %w", err)
		}
		if opts != nil {
			json.Unmarshal(opts, &cp.Options)
		}
		l.Checkpoints = append(l.Checkpoints, cp)
	}
	return l, cpRows.Err()
}

// GetEnrollment returns a user's enrollment in a specific track.
func (r *CurriculumRepo) GetEnrollment(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error) {
	e := &curriculum.Enrollment{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, user_id, track_id, current_week, status, enrolled_at, completed_at
		FROM user_track_enrollments WHERE user_id = $1 AND track_id = $2
	`, userID, trackID).Scan(&e.ID, &e.UserID, &e.TrackID, &e.CurrentWeek, &e.Status, &e.EnrolledAt, &e.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("get enrollment: %w", err)
	}
	return e, nil
}

// GetAllEnrollments returns all of a user's enrollments.
func (r *CurriculumRepo) GetAllEnrollments(ctx context.Context, userID string) ([]curriculum.Enrollment, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, user_id, track_id, current_week, status, enrolled_at, completed_at
		FROM user_track_enrollments WHERE user_id = $1 ORDER BY enrolled_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list enrollments: %w", err)
	}
	defer rows.Close()

	var enrollments []curriculum.Enrollment
	for rows.Next() {
		var e curriculum.Enrollment
		if err := rows.Scan(&e.ID, &e.UserID, &e.TrackID, &e.CurrentWeek, &e.Status, &e.EnrolledAt, &e.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan enrollment: %w", err)
		}
		enrollments = append(enrollments, e)
	}
	return enrollments, rows.Err()
}

// Enroll creates an enrollment. Returns ErrAlreadyCompleted if already enrolled.
func (r *CurriculumRepo) Enroll(ctx context.Context, userID, trackID string) (*curriculum.Enrollment, error) {
	// Check if already enrolled
	existing, err := r.GetEnrollment(ctx, userID, trackID)
	if err == nil && existing != nil {
		return existing, nil
	}

	e := &curriculum.Enrollment{}
	err = r.Pool.QueryRow(ctx, `
		INSERT INTO user_track_enrollments (user_id, track_id, current_week, status)
		VALUES ($1, $2, 1, 'active')
		RETURNING id, user_id, track_id, current_week, status, enrolled_at, completed_at
	`, userID, trackID).Scan(&e.ID, &e.UserID, &e.TrackID, &e.CurrentWeek, &e.Status, &e.EnrolledAt, &e.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("enroll: %w", err)
	}
	return e, nil
}

// MarkLessonComplete records lesson completion. Idempotent.
func (r *CurriculumRepo) MarkLessonComplete(ctx context.Context, userID, lessonID string) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO user_lesson_progress (user_id, lesson_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, lesson_id) DO NOTHING
	`, userID, lessonID)
	if err != nil {
		return fmt.Errorf("mark lesson complete: %w", err)
	}
	return nil
}

// GetLessonProgress returns completed lesson IDs for a user in a given week.
func (r *CurriculumRepo) GetLessonProgress(ctx context.Context, userID, weekID string) ([]string, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT ulp.lesson_id
		FROM user_lesson_progress ulp
		JOIN lessons l ON l.id = ulp.lesson_id
		WHERE ulp.user_id = $1 AND l.track_week_id = $2
	`, userID, weekID)
	if err != nil {
		return nil, fmt.Errorf("get lesson progress: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan progress: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SaveCheckpointResponse upserts a checkpoint response.
func (r *CurriculumRepo) SaveCheckpointResponse(ctx context.Context, resp curriculum.CheckpointResponse) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO checkpoint_responses (user_id, checkpoint_id, answer, is_correct, attempt_count)
		VALUES ($1, $2, $3, $4, 1)
		ON CONFLICT (user_id, checkpoint_id) DO UPDATE SET
			answer = EXCLUDED.answer,
			is_correct = EXCLUDED.is_correct,
			attempt_count = checkpoint_responses.attempt_count + 1,
			responded_at = NOW()
	`, resp.UserID, resp.CheckpointID, resp.Answer, resp.IsCorrect)
	if err != nil {
		return fmt.Errorf("save checkpoint response: %w", err)
	}
	return nil
}

// GetCheckpointResponse returns a user's response to a specific checkpoint.
func (r *CurriculumRepo) GetCheckpointResponse(ctx context.Context, userID, checkpointID string) (*curriculum.CheckpointResponse, error) {
	resp := &curriculum.CheckpointResponse{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, user_id, checkpoint_id, answer, is_correct, attempt_count, responded_at
		FROM checkpoint_responses WHERE user_id = $1 AND checkpoint_id = $2
	`, userID, checkpointID).Scan(&resp.ID, &resp.UserID, &resp.CheckpointID, &resp.Answer, &resp.IsCorrect, &resp.AttemptCount, &resp.RespondedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get checkpoint response: %w", err)
	}
	return resp, nil
}

// GetWeekStatus returns a summary of a user's progress through a week.
func (r *CurriculumRepo) GetWeekStatus(ctx context.Context, userID, weekID string) (*curriculum.WeekStatus, error) {
	s := &curriculum.WeekStatus{}

	// Get week info
	var weekNumber int
	var title string
	err := r.Pool.QueryRow(ctx, `
		SELECT week_number, title FROM track_weeks WHERE id = $1
	`, weekID).Scan(&weekNumber, &title)
	if err != nil {
		return nil, fmt.Errorf("get week status info: %w", err)
	}
	s.WeekNumber = weekNumber
	s.Title = title

	// Total lessons in this week
	err = r.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM lessons WHERE track_week_id = $1
	`, weekID).Scan(&s.TotalLessons)
	if err != nil {
		return nil, fmt.Errorf("count week lessons: %w", err)
	}

	// Lessons completed by user in this week
	err = r.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM user_lesson_progress ulp
		JOIN lessons l ON l.id = ulp.lesson_id
		WHERE ulp.user_id = $1 AND l.track_week_id = $2
	`, userID, weekID).Scan(&s.LessonsCompleted)
	if err != nil {
		return nil, fmt.Errorf("count completed lessons: %w", err)
	}

	// Quiz taken?
	err = r.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM quiz_attempts qa
			JOIN quizzes q ON q.id = qa.quiz_id
			WHERE qa.user_id = $1 AND q.track_week_id = $2
		)
	`, userID, weekID).Scan(&s.QuizTaken)
	if err != nil {
		return nil, fmt.Errorf("check quiz taken: %w", err)
	}

	// Exam taken?
	err = r.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM exam_attempts ea
			JOIN exams e ON e.id = ea.exam_id
			WHERE ea.user_id = $1 AND e.track_week_id = $2
		)
	`, userID, weekID).Scan(&s.ExamTaken)
	if err != nil {
		return nil, fmt.Errorf("check exam taken: %w", err)
	}

	// Exam passed?
	if s.ExamTaken {
		err = r.Pool.QueryRow(ctx, `
			SELECT COALESCE(passed, FALSE) FROM exam_attempts ea
			JOIN exams e ON e.id = ea.exam_id
			WHERE ea.user_id = $1 AND e.track_week_id = $2
			ORDER BY ea.attempted_at DESC LIMIT 1
		`, userID, weekID).Scan(&s.ExamPassed)
		if err != nil {
			s.ExamPassed = false
		}
	}

	return s, nil
}

// GetQuizForWeek returns the quiz for a given week ID.
func (r *CurriculumRepo) GetQuizForWeek(ctx context.Context, weekID string) (*curriculum.Quiz, error) {
	q := &curriculum.Quiz{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, track_week_id, title FROM quizzes WHERE track_week_id = $1
	`, weekID).Scan(&q.ID, &q.TrackWeekID, &q.Title)
	if err != nil {
		return nil, fmt.Errorf("get quiz for week: %w", err)
	}

	rows, err := r.Pool.Query(ctx, `
		SELECT id, quiz_id, order_index, question, question_type, options, correct_index, ideal_answer, explanation
		FROM quiz_questions WHERE quiz_id = $1 ORDER BY order_index
	`, q.ID)
	if err != nil {
		return nil, fmt.Errorf("get quiz questions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var qq curriculum.QuizQuestion
		var opts []byte
		if err := rows.Scan(&qq.ID, &qq.QuizID, &qq.OrderIndex, &qq.Question, &qq.QuestionType, &opts, &qq.CorrectIndex, &qq.IdealAnswer, &qq.Explanation); err != nil {
			return nil, fmt.Errorf("scan quiz question: %w", err)
		}
		if opts != nil {
			json.Unmarshal(opts, &qq.Options)
		}
		q.Questions = append(q.Questions, qq)
	}
	return q, rows.Err()
}

// GetExamForWeek returns the exam for a given week ID.
func (r *CurriculumRepo) GetExamForWeek(ctx context.Context, weekID string) (*curriculum.Exam, error) {
	e := &curriculum.Exam{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, track_week_id, title, description, time_limit_mins, passing_score
		FROM exams WHERE track_week_id = $1
	`, weekID).Scan(&e.ID, &e.TrackWeekID, &e.Title, &e.Description, &e.TimeLimitMins, &e.PassingScore)
	if err != nil {
		return nil, fmt.Errorf("get exam for week: %w", err)
	}
	return e, nil
}

// SaveQuizAttempt records a quiz attempt.
func (r *CurriculumRepo) SaveQuizAttempt(ctx context.Context, userID, quizID string, score, maxScore int, passed bool, answers map[string]string) error {
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return fmt.Errorf("marshal quiz answers: %w", err)
	}

	_, err = r.Pool.Exec(ctx, `
		INSERT INTO quiz_attempts (user_id, quiz_id, score, max_score, passed, answers)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, quiz_id) DO UPDATE SET
			score = EXCLUDED.score,
			max_score = EXCLUDED.max_score,
			passed = EXCLUDED.passed,
			answers = EXCLUDED.answers,
			attempted_at = NOW()
	`, userID, quizID, score, maxScore, passed, answersJSON)
	if err != nil {
		return fmt.Errorf("save quiz attempt: %w", err)
	}
	return nil
}

// UpdateEnrollmentWeek advances the user's current week in a track.
func (r *CurriculumRepo) UpdateEnrollmentWeek(ctx context.Context, userID, trackID string, newWeek int) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE user_track_enrollments SET current_week = $1 WHERE user_id = $2 AND track_id = $3
	`, newWeek, userID, trackID)
	if err != nil {
		return fmt.Errorf("update enrollment week: %w", err)
	}
	return nil
}
