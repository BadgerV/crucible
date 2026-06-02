BEGIN;

CREATE TABLE IF NOT EXISTS tracks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    map_id      UUID NOT NULL REFERENCES competency_maps(id) ON DELETE CASCADE,
    slug        TEXT UNIQUE NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    total_weeks INTEGER NOT NULL DEFAULT 8,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS track_weeks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id    UUID NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    week_number INTEGER NOT NULL,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    UNIQUE(track_id, week_number)
);

CREATE TABLE IF NOT EXISTS lessons (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_week_id    UUID NOT NULL REFERENCES track_weeks(id) ON DELETE CASCADE,
    skill_id         UUID REFERENCES skills(id) ON DELETE SET NULL,
    lesson_number    INTEGER NOT NULL,
    title            TEXT NOT NULL,
    content          TEXT NOT NULL DEFAULT '',
    estimated_minutes INTEGER NOT NULL DEFAULT 15,
    UNIQUE(track_week_id, lesson_number)
);

CREATE TABLE IF NOT EXISTS lesson_checkpoints (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id      UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    order_index    INTEGER NOT NULL,
    question       TEXT NOT NULL,
    question_type  TEXT NOT NULL DEFAULT 'mc'
                       CHECK (question_type IN ('mc','written')),
    options        JSONB,
    correct_index  INTEGER,
    ideal_answer   TEXT,
    explanation    TEXT NOT NULL DEFAULT '',
    UNIQUE(lesson_id, order_index)
);

CREATE TABLE IF NOT EXISTS quizzes (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_week_id UUID NOT NULL REFERENCES track_weeks(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    UNIQUE(track_week_id)
);

CREATE TABLE IF NOT EXISTS quiz_questions (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id        UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    order_index    INTEGER NOT NULL,
    question       TEXT NOT NULL,
    question_type  TEXT NOT NULL DEFAULT 'mc'
                       CHECK (question_type IN ('mc','written','command')),
    options        JSONB,
    correct_index  INTEGER,
    ideal_answer   TEXT,
    explanation    TEXT NOT NULL DEFAULT '',
    UNIQUE(quiz_id, order_index)
);

CREATE TABLE IF NOT EXISTS exams (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_week_id   UUID NOT NULL REFERENCES track_weeks(id) ON DELETE CASCADE,
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    time_limit_mins INTEGER NOT NULL DEFAULT 45,
    passing_score   INTEGER NOT NULL DEFAULT 70,
    UNIQUE(track_week_id)
);

CREATE TABLE IF NOT EXISTS user_track_enrollments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    track_id     UUID NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    current_week INTEGER NOT NULL DEFAULT 1,
    status       TEXT NOT NULL DEFAULT 'active'
                     CHECK (status IN ('active','paused','completed')),
    enrolled_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE(user_id, track_id)
);

CREATE TABLE IF NOT EXISTS user_lesson_progress (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lesson_id    UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, lesson_id)
);

CREATE TABLE IF NOT EXISTS checkpoint_responses (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    checkpoint_id UUID NOT NULL REFERENCES lesson_checkpoints(id) ON DELETE CASCADE,
    answer        TEXT NOT NULL,
    is_correct    BOOLEAN NOT NULL DEFAULT FALSE,
    attempt_count INTEGER NOT NULL DEFAULT 1,
    responded_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, checkpoint_id)
);

CREATE TABLE IF NOT EXISTS quiz_attempts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    quiz_id     UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    score       INTEGER NOT NULL DEFAULT 0,
    max_score   INTEGER NOT NULL DEFAULT 100,
    passed      BOOLEAN NOT NULL DEFAULT FALSE,
    answers     JSONB NOT NULL DEFAULT '{}',
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, quiz_id)
);

CREATE TABLE IF NOT EXISTS exam_attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exam_id      UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'in_progress'
                     CHECK (status IN ('in_progress','completed','abandoned')),
    score        INTEGER,
    max_score    INTEGER NOT NULL DEFAULT 100,
    passed       BOOLEAN,
    feedback     JSONB,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE(user_id, exam_id)
);

CREATE INDEX IF NOT EXISTS idx_track_weeks_track_id        ON track_weeks(track_id);
CREATE INDEX IF NOT EXISTS idx_lessons_track_week_id       ON lessons(track_week_id);
CREATE INDEX IF NOT EXISTS idx_lesson_checkpoints_lesson   ON lesson_checkpoints(lesson_id);
CREATE INDEX IF NOT EXISTS idx_quizzes_track_week_id       ON quizzes(track_week_id);
CREATE INDEX IF NOT EXISTS idx_quiz_questions_quiz_id      ON quiz_questions(quiz_id);
CREATE INDEX IF NOT EXISTS idx_exams_track_week_id         ON exams(track_week_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_user_id         ON user_track_enrollments(user_id);
CREATE INDEX IF NOT EXISTS idx_lesson_progress_user_id     ON user_lesson_progress(user_id);
CREATE INDEX IF NOT EXISTS idx_checkpoint_responses_user   ON checkpoint_responses(user_id);
CREATE INDEX IF NOT EXISTS idx_quiz_attempts_user_id       ON quiz_attempts(user_id);
CREATE INDEX IF NOT EXISTS idx_exam_attempts_user_id       ON exam_attempts(user_id);

COMMIT;
