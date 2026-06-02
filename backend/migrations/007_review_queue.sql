-- Migration 007: Spaced repetition review queue
-- DO NOT MODIFY after applied.

CREATE TABLE IF NOT EXISTS review_queue (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    skill_id   UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    urgency    TEXT NOT NULL DEFAULT 'medium'
                   CHECK (urgency IN ('high','medium','low')),
    note       TEXT NOT NULL DEFAULT '',
    due_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, skill_id)
);

CREATE INDEX IF NOT EXISTS idx_review_queue_user_id ON review_queue(user_id);
CREATE INDEX IF NOT EXISTS idx_review_queue_due_at  ON review_queue(user_id, due_at);
