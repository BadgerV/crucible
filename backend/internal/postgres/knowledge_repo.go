package postgres

import (
	"context"
	"fmt"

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
