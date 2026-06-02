package dashboard

import (
	"context"

	"github.com/crucible/crucible/internal/domain/curriculum"
	"github.com/crucible/crucible/internal/domain/dashboard"
	"github.com/crucible/crucible/internal/domain/knowledge"
)

// Service computes the dashboard summary.
type Service struct {
	curriculum CurriculumReader
	knowledge  KnowledgeReader
	mapReader  MapReader
	provider   ProviderReader
	reviews    ReviewQueueReader
}

// NewService creates a new dashboard service.
func NewService(curriculum CurriculumReader, knowledge KnowledgeReader, mapReader MapReader, provider ProviderReader, reviews ReviewQueueReader) *Service {
	return &Service{
		curriculum: curriculum,
		knowledge:  knowledge,
		mapReader:  mapReader,
		provider:   provider,
		reviews:    reviews,
	}
}

// GetSummary computes the dashboard summary for a user.
func (s *Service) GetSummary(ctx context.Context, userID string) (*dashboard.Summary, error) {
	hasProvider, err := s.provider.HasActiveProvider(ctx, userID)
	if err != nil {
		hasProvider = false
	}

	// Count skill states
	states, err := s.knowledge.ListUserSkillStates(ctx, userID)
	if err != nil {
		states = nil
	}

	var solid, shaky, blind, interviewReady int
	for _, st := range states {
		switch st.State {
		case "solid":
			solid++
		case "shaky":
			shaky++
		case "blind":
			blind++
		default:
			blind++
		}
		if st.InterviewReady {
			interviewReady++
		}
	}
	totalSkills := solid + shaky + blind

	summary := &dashboard.Summary{
		HasProvider:    hasProvider,
		IsFirstDay:     totalSkills == 0,
		DayNumber:      1,
		SkillsSolid:    solid,
		SkillsShaky:    shaky,
		SkillsBlind:    blind,
		SkillsTotal:    totalSkills,
		InterviewReady: interviewReady,
	}

	// Review queue size
	reviewItems, err := s.reviews.GetDueReviewItems(ctx, userID)
	if err == nil {
		summary.ReviewQueueSize = len(reviewItems)
	}

	// Enrich with enrollment data only if the user has skill states
	// to avoid unnecessary queries on day 1.
	if totalSkills == 0 {
		return summary, nil
	}

	enrollments, err := s.curriculum.GetAllEnrollments(ctx, userID)
	if err != nil || len(enrollments) == 0 {
		return summary, nil
	}

	active := findActiveEnrollment(enrollments)
	if active == nil {
		return summary, nil
	}

	track, err := s.curriculum.GetTrack(ctx, active.TrackID)
	if err != nil {
		return summary, nil
	}

	summary.TrackName = track.Name
	summary.WeekNumber = active.CurrentWeek

	// Find the week matching the user's current week
	for _, w := range track.Weeks {
		if w.WeekNumber == active.CurrentWeek {
			summary.WeekTitle = w.Title

			status, err := s.curriculum.GetWeekStatus(ctx, userID, w.ID)
			if err == nil {
				summary.LessonsThisWeek = status.TotalLessons
				summary.LessonsComplete = status.LessonsCompleted
			}
			break
		}
	}

	summary.DayNumber = computeDayNumber(states)

	return summary, nil
}

// activeEnroll is a local view of enrollment data.
type activeEnroll struct {
	TrackID     string
	CurrentWeek int
	Status      string
}

func findActiveEnrollment(enrollments []curriculum.Enrollment) *activeEnroll {
	for _, e := range enrollments {
		if e.Status == "active" || e.Status == "" {
			return &activeEnroll{
				TrackID:     e.TrackID,
				CurrentWeek: e.CurrentWeek,
				Status:      e.Status,
			}
		}
	}
	if len(enrollments) > 0 {
		e := enrollments[0]
		return &activeEnroll{
			TrackID:     e.TrackID,
			CurrentWeek: e.CurrentWeek,
			Status:      e.Status,
		}
	}
	return nil
}

func computeDayNumber(states []knowledge.SkillState) int {
	// Rough day estimate: each distinct updated_at date is a session day.
	dates := make(map[string]bool)
	for _, st := range states {
		date := st.UpdatedAt.Format("2006-01-02")
		dates[date] = true
	}
	if len(dates) == 0 {
		return 1
	}
	return len(dates)
}
