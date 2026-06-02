-- Migration 006: Lab environments and sessions
-- DO NOT MODIFY after applied.

-- Pre-built broken environments available as lab scenarios
CREATE TABLE IF NOT EXISTS lab_environments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug          TEXT UNIQUE NOT NULL,
    name          TEXT NOT NULL,
    topic         TEXT NOT NULL,
    difficulty    TEXT NOT NULL DEFAULT 'mid'
                      CHECK (difficulty IN ('junior','mid','senior','staff')),
    session_type  TEXT NOT NULL DEFAULT 'terminal'
                      CHECK (session_type IN ('terminal','written')),
    description   TEXT NOT NULL DEFAULT '',
    objectives    JSONB NOT NULL DEFAULT '[]',
    hints         JSONB NOT NULL DEFAULT '[]',
    skill_id      UUID REFERENCES skills(id) ON DELETE SET NULL,
    is_available  BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order    INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Individual lab sessions (one per user attempt at an environment)
CREATE TABLE IF NOT EXISTS lab_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    environment_id  UUID NOT NULL REFERENCES lab_environments(id),
    status          TEXT NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active','completed','abandoned')),
    session_type    TEXT NOT NULL,
    commands        JSONB NOT NULL DEFAULT '[]',
    written_answer  TEXT,
    hints_used      INTEGER NOT NULL DEFAULT 0,
    score           INTEGER,
    max_score       INTEGER NOT NULL DEFAULT 100,
    feedback        JSONB,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_lab_sessions_user_id  ON lab_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_lab_sessions_env_id   ON lab_sessions(environment_id);
CREATE INDEX IF NOT EXISTS idx_lab_sessions_status   ON lab_sessions(user_id, status);
CREATE INDEX IF NOT EXISTS idx_lab_environments_slug ON lab_environments(slug);
