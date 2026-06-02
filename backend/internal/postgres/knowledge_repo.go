package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/crucible/crucible/internal/domain/knowledge"
	"github.com/jackc/pgx/v5"
)

// KnowledgeRepo persists user skill states.
type KnowledgeRepo struct {
	*DB
}

// NewKnowledgeRepo creates a new KnowledgeRepo.
func NewKnowledgeRepo(db *DB) *KnowledgeRepo {
	return &KnowledgeRepo{db}
}

// GetSkillState returns the skill state for a user and skill.
// Returns a default Blind state with zero values if no record exists.
func (r *KnowledgeRepo) GetSkillState(ctx context.Context, userID, skillID string) (*knowledge.SkillState, error) {
	s := &knowledge.SkillState{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, user_id, skill_id, state, demonstrated_level, correct_count, total_count,
		       activity_types, under_pressure, interview_ready, started_at, mastered_at, updated_at
		FROM user_skill_states
		WHERE user_id = $1 AND skill_id = $2
	`, userID, skillID).Scan(
		&s.ID, &s.UserID, &s.SkillID, &s.State, &s.DemonstratedLevel,
		&s.CorrectCount, &s.TotalCount, &s.ActivityTypes, &s.UnderPressure,
		&s.InterviewReady, &s.StartedAt, &s.MasteredAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return &knowledge.SkillState{
				UserID:         userID,
				SkillID:        skillID,
				State:          knowledge.Blind,
				ActivityTypes:  []string{},
			}, nil
		}
		return nil, fmt.Errorf("get skill state: %w", err)
	}
	return s, nil
}

// ListUserSkillStates returns all skill states for a user.
func (r *KnowledgeRepo) ListUserSkillStates(ctx context.Context, userID string) ([]knowledge.SkillState, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, user_id, skill_id, state, demonstrated_level, correct_count, total_count,
		       activity_types, under_pressure, interview_ready, started_at, mastered_at, updated_at
		FROM user_skill_states
		WHERE user_id = $1
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list user skill states: %w", err)
	}
	defer rows.Close()

	var states []knowledge.SkillState
	for rows.Next() {
		var s knowledge.SkillState
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.SkillID, &s.State, &s.DemonstratedLevel,
			&s.CorrectCount, &s.TotalCount, &s.ActivityTypes, &s.UnderPressure,
			&s.InterviewReady, &s.StartedAt, &s.MasteredAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan skill state: %w", err)
		}
		states = append(states, s)
	}
	return states, rows.Err()
}

// UpsertSkillState inserts or updates a skill state.
func (r *KnowledgeRepo) UpsertSkillState(ctx context.Context, s *knowledge.SkillState) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO user_skill_states (user_id, skill_id, state, demonstrated_level, correct_count, total_count,
		                               activity_types, under_pressure, interview_ready, started_at, mastered_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			state = EXCLUDED.state,
			demonstrated_level = EXCLUDED.demonstrated_level,
			correct_count = EXCLUDED.correct_count,
			total_count = EXCLUDED.total_count,
			activity_types = EXCLUDED.activity_types,
			under_pressure = EXCLUDED.under_pressure,
			interview_ready = EXCLUDED.interview_ready,
			started_at = COALESCE(user_skill_states.started_at, EXCLUDED.started_at),
			mastered_at = CASE WHEN EXCLUDED.state = 'solid' AND user_skill_states.state != 'solid'
			                  THEN NOW() ELSE user_skill_states.mastered_at END,
			updated_at = NOW()
	`, s.UserID, s.SkillID, s.State, s.DemonstratedLevel, s.CorrectCount, s.TotalCount,
		s.ActivityTypes, s.UnderPressure, s.InterviewReady, s.StartedAt, s.MasteredAt)
	if err != nil {
		return fmt.Errorf("upsert skill state: %w", err)
	}
	return nil
}

// GetDueReviewItems returns unresolved review items due for a user,
// sorted by urgency (high first) then due_at.
func (r *KnowledgeRepo) GetDueReviewItems(ctx context.Context, userID string) ([]knowledge.ReviewItem, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT
			rq.id, rq.user_id, rq.skill_id,
			s.name        AS skill_name,
			s.skill_type  AS skill_type,
			COALESCE(md.name, '') AS domain_name,
			rq.urgency, rq.note, rq.due_at, rq.resolved, rq.created_at
		FROM review_queue rq
		JOIN skills s ON s.id = rq.skill_id
		LEFT JOIN skill_categories sc ON sc.id = s.category_id
		LEFT JOIN map_domains md ON md.id = sc.domain_id
		WHERE rq.user_id = $1 AND rq.resolved = FALSE AND rq.due_at <= NOW()
		ORDER BY
			CASE rq.urgency WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END,
			rq.due_at ASC
		LIMIT 20`, userID)
	if err != nil {
		return nil, fmt.Errorf("knowledge_repo: get due reviews: %w", err)
	}
	defer rows.Close()

	var items []knowledge.ReviewItem
	for rows.Next() {
		var item knowledge.ReviewItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.SkillID,
			&item.SkillName, &item.SkillType, &item.DomainName,
			&item.Urgency, &item.Note, &item.DueAt, &item.Resolved, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetReviewItem returns a single review queue item by ID.
func (r *KnowledgeRepo) GetReviewItem(ctx context.Context, itemID string) (*knowledge.ReviewItem, error) {
	var item knowledge.ReviewItem
	err := r.Pool.QueryRow(ctx,
		`SELECT id, user_id, skill_id, urgency, note, due_at, resolved, created_at
		 FROM review_queue WHERE id = $1`, itemID,
	).Scan(&item.ID, &item.UserID, &item.SkillID, &item.Urgency,
		&item.Note, &item.DueAt, &item.Resolved, &item.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// UpsertReviewItem creates or updates a review queue entry.
func (r *KnowledgeRepo) UpsertReviewItem(ctx context.Context, userID, skillID, urgency, note string, dueAt time.Time) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO review_queue (user_id, skill_id, urgency, note, due_at, resolved)
		VALUES ($1, $2, $3, $4, $5, FALSE)
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			urgency   = EXCLUDED.urgency,
			note      = EXCLUDED.note,
			due_at    = EXCLUDED.due_at,
			resolved  = FALSE`,
		userID, skillID, urgency, note, dueAt)
	return err
}

// ResolveReviewItem marks a review item as resolved.
func (r *KnowledgeRepo) ResolveReviewItem(ctx context.Context, userID, itemID string) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE review_queue SET resolved = TRUE
		 WHERE id = $1 AND user_id = $2`, itemID, userID)
	return err
}

// FlagFadingSkills finds skills that have not been practiced in the
// given number of days and creates review queue entries for them.
func (r *KnowledgeRepo) FlagFadingSkills(ctx context.Context, thresholdDays int) (int, error) {
	threshold := time.Now().AddDate(0, 0, -thresholdDays)

	result, err := r.Pool.Exec(ctx, `
		INSERT INTO review_queue (user_id, skill_id, urgency, note, due_at)
		SELECT
			uss.user_id,
			uss.skill_id,
			CASE
				WHEN uss.last_seen_at < NOW() - INTERVAL '14 days' THEN 'high'
				WHEN uss.last_seen_at < NOW() - INTERVAL '7 days'  THEN 'medium'
				ELSE 'low'
			END AS urgency,
			'Not practiced in ' || EXTRACT(DAY FROM (NOW() - uss.last_seen_at))::int || ' days.' AS note,
			NOW() AS due_at
		FROM user_skill_states uss
		WHERE uss.state IN ('solid','shaky')
		  AND (uss.last_seen_at IS NOT NULL AND uss.last_seen_at < $1)
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			urgency   = EXCLUDED.urgency,
			note      = EXCLUDED.note,
			due_at    = NOW(),
			resolved  = FALSE`,
		threshold)
	if err != nil {
		return 0, fmt.Errorf("knowledge_repo: flag fading: %w", err)
	}
	return int(result.RowsAffected()), nil
}
