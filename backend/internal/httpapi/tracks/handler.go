package tracks

import (
	"encoding/json"
	"errors"
	"net/http"

	apptracks "github.com/crucible/crucible/internal/app/tracks"
	"github.com/crucible/crucible/internal/domain/curriculum"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	"github.com/crucible/crucible/internal/httpapi/respond"
)

// Handler serves curriculum track endpoints.
type Handler struct {
	svc *apptracks.Service
}

// NewHandler creates a new tracks handler.
func NewHandler(svc *apptracks.Service) *Handler {
	return &Handler{svc: svc}
}

// ListTracks returns all tracks with enrollment status.
// GET /api/v1/tracks
func (h *Handler) ListTracks(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	tracks, enrollments, err := h.svc.ListTracksForUser(r.Context(), user.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "tracks_error", "Could not load tracks")
		return
	}

	enrollMap := make(map[string]curriculum.Enrollment)
	for _, e := range enrollments {
		enrollMap[e.TrackID] = e
	}

	dtos := make([]TrackSummaryDTO, len(tracks))
	for i, t := range tracks {
		dto := TrackSummaryDTO{
			ID: t.ID, Slug: t.Slug, Name: t.Name,
			Description: t.Description, TotalWeeks: t.TotalWeeks,
		}
		if e, ok := enrollMap[t.ID]; ok {
			dto.Enrolled = true
			dto.CurrentWeek = e.CurrentWeek
			dto.Status = e.Status
		}
		dtos[i] = dto
	}
	respond.OK(w, dtos)
}

// GetTrack returns track detail with week statuses.
// GET /api/v1/tracks/{id}
func (h *Handler) GetTrack(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	trackID := r.PathValue("id")
	if trackID == "" {
		respond.Error(w, http.StatusBadRequest, "missing_id", "Track ID required")
		return
	}

	track, statuses, err := h.svc.GetTrackDetail(r.Context(), user.ID, trackID)
	if errors.Is(err, curriculum.ErrTrackNotFound) {
		respond.Error(w, http.StatusNotFound, "track_not_found", "Track not found")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "track_error", "Could not load track")
		return
	}

	enrollment, _ := h.svc.GetEnrollmentForTrack(r.Context(), user.ID, track.ID)

	dto := TrackDetailDTO{
		ID: track.ID, Slug: track.Slug, Name: track.Name,
		Description: track.Description, TotalWeeks: track.TotalWeeks,
	}
	if enrollment != nil {
		dto.Enrolled = true
		dto.CurrentWeek = enrollment.CurrentWeek
	}

	// Set current week and locked status
	for i, s := range statuses {
		ws := WeekSummaryDTO{
			WeekNumber:       s.WeekNumber,
			Title:            s.Title,
			LessonsCompleted: s.LessonsCompleted,
			TotalLessons:     s.TotalLessons,
			QuizTaken:        s.QuizTaken,
			ExamTaken:        s.ExamTaken,
		}
		if enrollment != nil {
			ws.IsCurrentWeek = s.WeekNumber == enrollment.CurrentWeek
		}
		ws.IsLocked = !ws.IsCurrentWeek && !allPreviousComplete(statuses[:i])
		dto.Weeks = append(dto.Weeks, ws)
	}
	respond.OK(w, dto)
}

// EnrollInTrack enrolls the user in a track.
// POST /api/v1/tracks/{id}/enroll
func (h *Handler) EnrollInTrack(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	trackID := r.PathValue("id")
	enrollment, err := h.svc.EnrollUser(r.Context(), user.ID, trackID)
	if errors.Is(err, curriculum.ErrAlreadyCompleted) {
		respond.Error(w, http.StatusConflict, "already_enrolled", "Already enrolled in this track")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "enroll_error", "Could not enroll")
		return
	}
	respond.OK(w, enrollment)
}

// GetCurrentWeek returns the user's current week for a track.
// GET /api/v1/tracks/{id}/current-week
func (h *Handler) GetCurrentWeek(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	trackID := r.PathValue("id")
	week, status, err := h.svc.GetCurrentWeek(r.Context(), user.ID, trackID)
	if errors.Is(err, curriculum.ErrNotEnrolled) {
		respond.Error(w, http.StatusForbidden, "not_enrolled", "Not enrolled in this track")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "week_error", "Could not load week")
		return
	}

	completedIDs, _ := h.svc.GetLessonProgress(r.Context(), user.ID, week.ID)
	completedSet := make(map[string]bool)
	for _, id := range completedIDs {
		completedSet[id] = true
	}

	dto := WeekDetailDTO{
		ID:         week.ID,
		WeekNumber: week.WeekNumber,
		Title:      week.Title,
		QuizTaken:  status.QuizTaken,
		QuizUnlocked: status.LessonsCompleted >= status.TotalLessons,
	}
	for i, l := range week.Lessons {
		completed := completedSet[l.ID]
		isCurrent := !completed && (i == 0 || completedSet[week.Lessons[i-1].ID])
		dto.Lessons = append(dto.Lessons, LessonDTO{
			ID: l.ID, LessonNumber: l.LessonNumber,
			Title: l.Title, EstimatedMinutes: l.EstimatedMinutes,
			Completed: completed, IsCurrent: isCurrent,
			IsLocked: !completed && !isCurrent,
		})
	}
	respond.OK(w, dto)
}

// GetLesson returns full lesson content with checkpoints.
// GET /api/v1/lessons/{id}
func (h *Handler) GetLesson(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	lessonID := r.PathValue("id")
	lesson, completed, err := h.svc.GetLessonDetail(r.Context(), user.ID, lessonID)
	if errors.Is(err, curriculum.ErrLessonNotFound) {
		respond.Error(w, http.StatusNotFound, "lesson_not_found", "Lesson not found")
		return
	}
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "lesson_error", "Could not load lesson")
		return
	}

	dto := LessonDetailDTO{
		ID: lesson.ID, LessonNumber: lesson.LessonNumber,
		Title: lesson.Title, Content: lesson.Content,
		EstimatedMinutes: lesson.EstimatedMinutes,
		Completed:        completed,
	}
	for _, cp := range lesson.Checkpoints {
		cpDto := CheckpointDTO{
			ID: cp.ID, OrderIndex: cp.OrderIndex,
			Question: cp.Question, QuestionType: cp.QuestionType,
		}
		if cp.Options != nil {
			cpDto.Options = cp.Options
		}
		resp, _ := h.svc.GetCheckpointResponse(r.Context(), user.ID, cp.ID)
		if resp != nil {
			cpDto.Answered = true
			cpDto.AnsweredCorrectly = resp.IsCorrect
		}
		dto.Checkpoints = append(dto.Checkpoints, cpDto)
	}
	respond.OK(w, dto)
}

// CompleteLesson marks a lesson as done.
// POST /api/v1/lessons/{id}/complete
func (h *Handler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	lessonID := r.PathValue("id")
	if err := h.svc.CompleteLesson(r.Context(), user.ID, lessonID); err != nil {
		respond.Error(w, http.StatusInternalServerError, "complete_error", "Could not mark lesson complete")
		return
	}
	respond.OK(w, map[string]string{"status": "completed"})
}

// AnswerCheckpoint submits a checkpoint answer.
// POST /api/v1/lessons/{lessonId}/checkpoints/{checkpointId}/answer
func (h *Handler) AnswerCheckpoint(w http.ResponseWriter, r *http.Request) {
	user := middleware.AuthenticatedUser(r)
	if user == nil {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated", "Not authenticated")
		return
	}

	lessonID := r.PathValue("lessonId")
	checkpointID := r.PathValue("checkpointId")
	if lessonID == "" || checkpointID == "" {
		respond.Error(w, http.StatusBadRequest, "bad_path", "Invalid path")
		return
	}

	var req CheckpointAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	result, err := h.svc.AnswerCheckpoint(r.Context(), user.ID, lessonID, checkpointID, req.Answer)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "checkpoint_error", "Could not process answer")
		return
	}

	respond.OK(w, CheckpointResultDTO{
		IsCorrect:   result.IsCorrect,
		Explanation: result.Explanation,
		CanContinue: result.CanContinue,
	})
}

// --- helpers ---

func allPreviousComplete(statuses []curriculum.WeekStatus) bool {
	for _, s := range statuses {
		if s.LessonsCompleted < s.TotalLessons {
			return false
		}
	}
	return true
}
