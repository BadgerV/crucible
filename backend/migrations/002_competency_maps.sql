BEGIN;

CREATE TABLE competency_maps (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    map_type    TEXT NOT NULL CHECK (map_type IN ('curated', 'generated')),
    is_active   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE map_domains (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    map_id      UUID NOT NULL REFERENCES competency_maps(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(map_id, slug)
);

CREATE TABLE skill_categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id   UUID NOT NULL REFERENCES map_domains(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(domain_id, slug)
);

CREATE TABLE skills (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES skill_categories(id) ON DELETE CASCADE,
    slug        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    skill_type  TEXT NOT NULL CHECK (skill_type IN ('CMD', 'CONCEPT', 'PATTERN', 'JUDGMENT', 'COMM')),
    session_type TEXT NOT NULL CHECK (session_type IN ('Terminal', 'Written')),
    max_level   INT NOT NULL CHECK (max_level BETWEEN 1 AND 4),
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(category_id, slug)
);

CREATE TABLE skill_levels (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    skill_id    UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    level       INT NOT NULL CHECK (level BETWEEN 1 AND 4),
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(skill_id, level)
);

CREATE TABLE skill_prerequisites (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    skill_id  UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    prereq_id UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    is_hard   BOOLEAN NOT NULL DEFAULT TRUE,
    CHECK (skill_id != prereq_id),
    UNIQUE(skill_id, prereq_id)
);

CREATE TABLE user_maps (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    map_id     UUID NOT NULL REFERENCES competency_maps(id) ON DELETE CASCADE,
    version    INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_id, map_id)
);

CREATE TABLE user_skill_states (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    skill_id          UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    state             TEXT NOT NULL DEFAULT 'blind' CHECK (state IN ('blind', 'shaky', 'solid')),
    demonstrated_level INT NOT NULL DEFAULT 0,
    correct_count     INT NOT NULL DEFAULT 0,
    total_count       INT NOT NULL DEFAULT 0,
    activity_types    TEXT[] NOT NULL DEFAULT '{}',
    under_pressure    BOOLEAN NOT NULL DEFAULT FALSE,
    interview_ready   BOOLEAN NOT NULL DEFAULT FALSE,
    started_at        TIMESTAMPTZ,
    mastered_at       TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_id, skill_id)
);

CREATE INDEX idx_map_domains_map_id ON map_domains(map_id);
CREATE INDEX idx_skill_categories_domain_id ON skill_categories(domain_id);
CREATE INDEX idx_skills_category_id ON skills(category_id);
CREATE INDEX idx_skills_skill_type ON skills(skill_type);
CREATE INDEX idx_skill_levels_skill_id ON skill_levels(skill_id);
CREATE INDEX idx_skill_prereqs_skill_id ON skill_prerequisites(skill_id);
CREATE INDEX idx_skill_prereqs_prereq_id ON skill_prerequisites(prereq_id);
CREATE INDEX idx_user_maps_user_id ON user_maps(user_id);
CREATE INDEX idx_user_skill_states_user_id ON user_skill_states(user_id);

COMMIT;
