package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/crucible/crucible/internal/domain/lab"
)

// LabRepo implements lab environment and session persistence.
type LabRepo struct{ db *DB }

func NewLabRepo(db *DB) *LabRepo { return &LabRepo{db: db} }

// ListEnvironments returns all available lab environments ordered by sort_order.
func (r *LabRepo) ListEnvironments(ctx context.Context) ([]lab.Environment, error) {
	rows, err := r.db.Pool.Query(ctx,
		`SELECT id, slug, name, topic, difficulty, session_type, description,
		        objectives, hints, skill_id, is_available, sort_order, created_at
		 FROM lab_environments ORDER BY sort_order, name`)
	if err != nil {
		return nil, fmt.Errorf("lab_repo: list environments: %w", err)
	}
	defer rows.Close()

	var envs []lab.Environment
	for rows.Next() {
		e, err := r.scanEnvironment(rows)
		if err != nil {
			return nil, err
		}
		envs = append(envs, *e)
	}
	return envs, rows.Err()
}

// GetEnvironment returns a single lab environment by ID.
func (r *LabRepo) GetEnvironment(ctx context.Context, id string) (*lab.Environment, error) {
	row := r.db.Pool.QueryRow(ctx,
		`SELECT id, slug, name, topic, difficulty, session_type, description,
		        objectives, hints, skill_id, is_available, sort_order, created_at
		 FROM lab_environments WHERE id = $1`, id)
	e, err := r.scanEnvironment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, lab.ErrEnvironmentNotFound
	}
	return e, err
}

// GetEnvironmentBySlug returns a lab environment by slug.
func (r *LabRepo) GetEnvironmentBySlug(ctx context.Context, slug string) (*lab.Environment, error) {
	row := r.db.Pool.QueryRow(ctx,
		`SELECT id, slug, name, topic, difficulty, session_type, description,
		        objectives, hints, skill_id, is_available, sort_order, created_at
		 FROM lab_environments WHERE slug = $1`, slug)
	e, err := r.scanEnvironment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, lab.ErrEnvironmentNotFound
	}
	return e, err
}

// CreateSession creates a new active lab session.
func (r *LabRepo) CreateSession(ctx context.Context, userID, envID string, sessionType lab.SessionType) (*lab.Session, error) {
	var s lab.Session
	emptyCommands, _ := json.Marshal([]lab.Command{})
	err := r.db.Pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (user_id, environment_id, session_type, commands)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, environment_id, status, session_type,
		           commands, written_answer, hints_used, score, max_score,
		           feedback, started_at, ended_at`,
		userID, envID, string(sessionType), string(emptyCommands),
	).Scan(
		&s.ID, &s.UserID, &s.EnvironmentID, &s.Status, &s.SessionType,
		new(json.RawMessage), &s.WrittenAnswer, &s.HintsUsed, &s.Score, &s.MaxScore,
		new(json.RawMessage), &s.StartedAt, &s.EndedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("lab_repo: create session: %w", err)
	}
	s.Commands = []lab.Command{}
	return &s, nil
}

// GetSession returns a session by ID.
func (r *LabRepo) GetSession(ctx context.Context, sessionID string) (*lab.Session, error) {
	return r.scanSession(r.db.Pool.QueryRow(ctx,
		`SELECT id, user_id, environment_id, status, session_type,
		        commands, written_answer, hints_used, score, max_score,
		        feedback, started_at, ended_at
		 FROM lab_sessions WHERE id = $1`, sessionID))
}

// AppendCommand adds a command to the session history.
func (r *LabRepo) AppendCommand(ctx context.Context, sessionID string, cmd lab.Command) error {
	_, err := r.db.Pool.Exec(ctx,
		`UPDATE lab_sessions
		 SET commands = commands || $1::jsonb
		 WHERE id = $2 AND status = 'active'`,
		mustMarshal([]lab.Command{cmd}), sessionID)
	return err
}

// SetWrittenAnswer stores the written response for a written session.
func (r *LabRepo) SetWrittenAnswer(ctx context.Context, sessionID, answer string) error {
	_, err := r.db.Pool.Exec(ctx,
		`UPDATE lab_sessions SET written_answer = $1 WHERE id = $2 AND status = 'active'`,
		answer, sessionID)
	return err
}

// IncrementHints increments the hints_used counter.
func (r *LabRepo) IncrementHints(ctx context.Context, sessionID string) error {
	_, err := r.db.Pool.Exec(ctx,
		`UPDATE lab_sessions SET hints_used = hints_used + 1
		 WHERE id = $1 AND status = 'active'`, sessionID)
	return err
}

// CompleteSession marks a session as completed with score and feedback.
func (r *LabRepo) CompleteSession(ctx context.Context, sessionID string, score int, feedback *lab.Feedback) error {
	fbJSON, err := json.Marshal(feedback)
	if err != nil {
		return err
	}
	now := time.Now()
	_, err = r.db.Pool.Exec(ctx,
		`UPDATE lab_sessions
		 SET status = 'completed', score = $1, feedback = $2, ended_at = $3
		 WHERE id = $4`,
		score, string(fbJSON), now, sessionID)
	return err
}

// AbandonSession marks a session as abandoned.
func (r *LabRepo) AbandonSession(ctx context.Context, sessionID string) error {
	now := time.Now()
	_, err := r.db.Pool.Exec(ctx,
		`UPDATE lab_sessions SET status = 'abandoned', ended_at = $1 WHERE id = $2`,
		now, sessionID)
	return err
}

// ListUserSessions returns all sessions for a user (most recent first).
func (r *LabRepo) ListUserSessions(ctx context.Context, userID string) ([]lab.Session, error) {
	rows, err := r.db.Pool.Query(ctx,
		`SELECT id, user_id, environment_id, status, session_type,
		        commands, written_answer, hints_used, score, max_score,
		        feedback, started_at, ended_at
		 FROM lab_sessions WHERE user_id = $1
		 ORDER BY started_at DESC LIMIT 50`, userID)
	if err != nil {
		return nil, fmt.Errorf("lab_repo: list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []lab.Session
	for rows.Next() {
		s, err := r.scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *s)
	}
	return sessions, rows.Err()
}

// scanEnvironment is a type-safe scanner for environment rows.
type scannable interface {
	Scan(dest ...any) error
}

func (r *LabRepo) scanEnvironment(row scannable) (*lab.Environment, error) {
	var e lab.Environment
	var objJSON, hintsJSON []byte
	err := row.Scan(
		&e.ID, &e.Slug, &e.Name, &e.Topic, &e.Difficulty, &e.SessionType,
		&e.Description, &objJSON, &hintsJSON, &e.SkillID,
		&e.IsAvailable, &e.SortOrder, &e.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("lab_repo: scan environment: %w", err)
	}
	if len(objJSON) > 0 {
		if err := json.Unmarshal(objJSON, &e.Objectives); err != nil {
			return nil, fmt.Errorf("lab_repo: unmarshal objectives: %w", err)
		}
	}
	if len(hintsJSON) > 0 {
		if err := json.Unmarshal(hintsJSON, &e.Hints); err != nil {
			return nil, fmt.Errorf("lab_repo: unmarshal hints: %w", err)
		}
	}
	return &e, nil
}

func (r *LabRepo) scanSession(row scannable) (*lab.Session, error) {
	var s lab.Session
	var cmdsJSON, fbJSON []byte
	err := row.Scan(
		&s.ID, &s.UserID, &s.EnvironmentID, &s.Status, &s.SessionType,
		&cmdsJSON, &s.WrittenAnswer, &s.HintsUsed, &s.Score, &s.MaxScore,
		&fbJSON, &s.StartedAt, &s.EndedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, lab.ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lab_repo: scan session: %w", err)
	}
	if len(cmdsJSON) > 0 {
		_ = json.Unmarshal(cmdsJSON, &s.Commands)
	}
	if len(fbJSON) > 0 {
		s.Feedback = &lab.Feedback{}
		_ = json.Unmarshal(fbJSON, s.Feedback)
	}
	return &s, nil
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
