package lab

import (
	"context"

	domlab "github.com/crucible/crucible/internal/domain/lab"
	"github.com/crucible/crucible/internal/domain/knowledge"
	"github.com/crucible/crucible/internal/grader"
)

// LabStore defines lab persistence operations.
type LabStore interface {
	ListEnvironments(ctx context.Context) ([]domlab.Environment, error)
	GetEnvironment(ctx context.Context, id string) (*domlab.Environment, error)
	CreateSession(ctx context.Context, userID, envID string, sessionType domlab.SessionType) (*domlab.Session, error)
	GetSession(ctx context.Context, sessionID string) (*domlab.Session, error)
	AppendCommand(ctx context.Context, sessionID string, cmd domlab.Command) error
	SetWrittenAnswer(ctx context.Context, sessionID, answer string) error
	IncrementHints(ctx context.Context, sessionID string) error
	CompleteSession(ctx context.Context, sessionID string, score int, feedback *domlab.Feedback) error
	AbandonSession(ctx context.Context, sessionID string) error
	ListUserSessions(ctx context.Context, userID string) ([]domlab.Session, error)
}

// SessionGrader grades a completed lab session.
type SessionGrader interface {
	Grade(ctx context.Context, req grader.GradeRequest) (*domlab.Feedback, int, error)
}

// KnowledgeUpdater updates skill states after a session.
type KnowledgeUpdater interface {
	GetSkillState(ctx context.Context, userID, skillID string) (*knowledge.SkillState, error)
	UpsertSkillState(ctx context.Context, s *knowledge.SkillState) error
}
