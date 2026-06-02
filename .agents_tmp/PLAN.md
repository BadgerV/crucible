# 1. OBJECTIVE

Build the Lab Session System for Crucible — the core learning loop where users select a broken environment, run diagnostic commands (or write a response for judgment scenarios), and get AI-graded feedback. Includes PostgreSQL schema, domain models, repository, mock grader, app service, HTTP handlers, seed data (6 environments), and full frontend screens (environment browser, terminal session, written session, feedback screen).

# 2. CONTEXT SUMMARY

- **Project root:** `/workspace/project/`
- **Existing:** Auth system, PostgreSQL pool, migrations, middleware, seed data, competency map, dashboard, tracks, workshop, settings
- **Frozen files still in force:** Never modify `frontend/src/styles/` or `frontend/src/components/ui/`. Scoped `<style>` blocks inside component files permitted. No CSS files generated. No SVG path data generated.
- **New tables (2):** `lab_environments`, `lab_sessions`
- **New backend packages:** `internal/domain/lab/`, `internal/grader/`, `internal/app/lab/`, `internal/httpapi/lab/`
- **New frontend feature:** `src/features/lab/` with types, API, queries, screens (LabScreen with 3 modes: browser, session, feedback)
- **Note on grader:** The `MockGrader` returns plausible placeholder feedback. Real AI grading is wired in a subsequent prompt. The grader interface is defined in `internal/grader/grader.go` and the `SessionGrader` interface in `internal/app/lab/contracts.go` is intentionally separate to avoid import cycles.
- **Note on `WrittenSession` component:** The prompt specifies a dynamic import `import('../api')` inside the component that should be replaced with a top-level `import { useMutation } from '@tanstack/react-query'` and `import { labApi } from '../api'`.

# 3. APPROACH OVERVIEW

Ordered by dependency chain:
1. **Migration 006** — `lab_environments` and `lab_sessions` tables with JSONB columns and indexes
2. **Domain models** — `Environment`, `Session`, `Command`, `Feedback`, `Objective`, `ConceptNote` structs with constants and error sentinels
3. **PostgreSQL repository** — `LabRepo` with full CRUD: list/get environments, create/get session, append command, set written answer, increment hints, complete/abandon session, list user sessions
4. **Mock grader** — `Grader` interface + `MockGrader` implementation returning plausible placeholder feedback with score calculation based on hints used, commands entered, and written answer length
5. **Lab app service** — `LabStore` + `SessionGrader` interfaces, `Service` with `ListEnvironments`, `StartSession`, `RecordCommand`, `RevealHint`, `SubmitWritten`, `EndSession` (grades and finalises), `AbandonSession`, `GetSession`, `ListUserSessions`
6. **Lab HTTP handlers** — 7 endpoints: `GET /api/v1/labs`, `POST /api/v1/labs/{id}/start`, `GET /api/v1/lab-sessions/{id}`, `POST /api/v1/lab-sessions/{id}/commands`, `POST /api/v1/lab-sessions/{id}/hints`, `POST /api/v1/lab-sessions/{id}/written`, `POST /api/v1/lab-sessions/{id}/end`
7. **Seed data** — 6 lab environments (4 terminal, 2 written) across Linux, Docker, and Incident Response topics
8. **Wire everything** — update router.go (7 routes) and main.go (LabRepo, MockGrader, lab service, handler, seed)
9. **Frontend lab feature** — types, API client, React Query hooks (environments, session, start/record/reveal/end mutations)
10. **LabScreen** — 3-state component: environment browser grid, terminal session (text-input with history), written session (textarea with objectives sidebar), feedback screen (score hero, what-was-good/missing, ideal approach callout, key commands terminal, concepts to review)
11. **Wire in App.tsx** — add `PATHS.LAB` route to render `LabScreen`
12. **Build and API flow verification**

# 4. IMPLEMENTATION STEPS

## Step 1 — Migration 006: Lab Schema

**Goal:** Create the 2-table lab schema with JSONB columns and indexes.

**Method — Create 1 file with exact SQL from the prompt:**
- `backend/migrations/006_labs.sql` — creates tables:
  - `lab_environments` (id, slug UNIQUE, name, topic, difficulty CHECK, session_type CHECK, description, objectives JSONB, hints JSONB, skill_id FK nullable, is_available, sort_order, created_at)
  - `lab_sessions` (id, user_id FK, environment_id FK, status CHECK, session_type, commands JSONB, written_answer, hints_used, score, max_score, feedback JSONB, started_at, ended_at)
  - 4 indexes on `lab_sessions` (user_id, env_id, status) and `lab_environments` (slug)

**Files to create:**
- `backend/migrations/006_labs.sql`

---

## Step 2 — Domain models

**Goal:** Define Go structs for lab environments, sessions, commands, feedback, and error sentinels.

**Method — Create 2 files with exact code from the prompt:**

### 2.1 — Session model
- `backend/internal/domain/lab/session.go` — Constants: `SessionType` (Terminal, Written), `SessionStatus` (Active, Completed, Abandoned). Structs: `Environment` (with Objectives, Hints, SkillID pointer), `Objective`, `Command` (Input, SeqNum, At), `Feedback` (Score, MaxScore, WhatWasGood, WhatWasMissing, IdealApproach, KeyCommands, ConceptsToReview), `ConceptNote` (Concept, Why), `Session` (with Commands, WrittenAnswer pointer, Score pointer, Feedback pointer). Helpers: `MarshalObjectives`, `UnmarshalObjectives`

### 2.2 — Error sentinels
- `backend/internal/domain/lab/errors.go` — `ErrEnvironmentNotFound`, `ErrSessionNotFound`, `ErrSessionNotActive`, `ErrSessionNotOwned`

**Files to create:**
- `backend/internal/domain/lab/session.go`
- `backend/internal/domain/lab/errors.go`

---

## Step 3 — PostgreSQL repository

**Goal:** Implement `LabRepo` with full CRUD for environments and sessions, including JSONB serialization/deserialization.

**Method — Create 1 file with exact code from the prompt:**
- `backend/internal/postgres/lab_repo.go` — `LabRepo` struct with methods:
  - `ListEnvironments()` — returns all available environments ordered by sort_order
  - `GetEnvironment()` — by ID
  - `GetEnvironmentBySlug()` — by slug
  - `CreateSession()` — inserts new active session with empty JSONB commands array
  - `GetSession()` — by ID with unmarshalled commands and feedback
  - `AppendCommand()` — uses `commands || $1::jsonb` to append to JSONB array
  - `SetWrittenAnswer()` — sets written_answer
  - `IncrementHints()` -- increments hints_used counter
  - `CompleteSession()` — sets status='completed', score, feedback JSONB, ended_at
  - `AbandonSession()` — sets status='abandoned', ended_at
  - `ListUserSessions()` — returns last 50 sessions for a user
  - Private helpers: `scanEnvironment` (with `scannable` interface for QueryRow compatibility), `scanSession`, `mustMarshal`

**Files to create:**
- `backend/internal/postgres/lab_repo.go`

---

## Step 4 — Mock grader

**Goal:** Create the grader interface and a mock implementation that returns plausible placeholder feedback.

**Method — Create 1 file with exact code from the prompt:**
- `backend/internal/grader/grader.go` — `GradeRequest` struct, `Grader` interface with `Grade(ctx, req)`, `MockGrader` struct that:
  - Returns score 72 baseline, minus 8 per hint used
  - Score 20 if terminal session with no commands entered
  - Score 15 if written session with < 50 characters in answer
  - Returns hardcoded placeholder feedback fields (WhatWasGood, WhatWasMissing, IdealApproach, KeyCommands, ConceptsToReview)

**Files to create:**
- `backend/internal/grader/grader.go`

---

## Step 5 — Lab app service

**Goal:** Define contracts and implement the lab service that orchestrates session lifecycle and grading.

**Method — Create 2 files with exact code from the prompt:**

### 5.1 — Contracts
- `backend/internal/app/lab/contracts.go` — `LabStore` interface (all 10 persistence methods), `SessionGrader` interface with `Grade(ctx, GradeRequest)` (defined locally to avoid import cycle with grader package), `GradeRequest` struct (EnvironmentDescription, Objectives, SessionType, Commands, WrittenAnswer, HintsUsed)

### 5.2 — Service
- `backend/internal/app/lab/service.go` — `Service` struct with methods:
  - `ListEnvironments()` — delegates to store
  - `StartSession()` — gets environment, creates session
  - `RecordCommand()` — verifies ownership and active status, appends command with seqNum and timestamp
  - `RevealHint()` — verifies ownership and active status, increments hint counter
  - `SubmitWritten()` — verifies ownership and active status, sets written answer
  - `EndSession()` — gets environment, builds GradeRequest, calls grader, handles grading failure with fallback score, completes session
  - `AbandonSession()` — verifies ownership, abandons
  - `GetSession()` — verifies ownership, returns session + environment
  - `ListUserSessions()` — delegates to store

**Files to create:**
- `backend/internal/app/lab/contracts.go`
- `backend/internal/app/lab/service.go`

---

## Step 6 — HTTP handlers

**Goal:** Create 7 lab HTTP endpoints with DTOs and full error handling.

**Method — Create 2 files with exact code from the prompt:**

### 6.1 — DTOs
- `backend/internal/httpapi/lab/dto.go` — `EnvironmentDTO`, `SessionDTO`, `StartSessionRequest`, `RecordCommandRequest`, `SubmitWrittenRequest`, `FeedbackDTO`, `ConceptNoteDTO`

### 6.2 — Handler
- `backend/internal/httpapi/lab/handler.go` — `Handler` struct with methods:
  - `ListEnvironments()` — `GET /api/v1/labs`
  - `StartSession()` — `POST /api/v1/labs/{id}/start`, returns session + environment
  - `RecordCommand()` — `POST /api/v1/lab-sessions/{id}/commands`
  - `RevealHint()` — `POST /api/v1/lab-sessions/{id}/hints`
  - `SubmitWritten()` — `POST /api/v1/lab-sessions/{id}/written`
  - `EndSession()` — `POST /api/v1/lab-sessions/{id}/end`, returns `FeedbackDTO`
  - `GetSession()` — `GET /api/v1/lab-sessions/{id}`
  - Helper: `sessionToDTO()`
  - Error handling for: unauthenticated, env not found, session not active, session not owned, empty command, invalid JSON

**Files to create:**
- `backend/internal/httpapi/lab/dto.go`
- `backend/internal/httpapi/lab/handler.go`

---

## Step 7 — Seed lab environments

**Goal:** Create an idempotent seed function that populates 6 lab environments.

**Method — Update existing file:**
- Add `SeedLabEnvironments(ctx, pool)` function to `backend/internal/seed/devops_map.go` (or create `backend/internal/seed/lab_environments.go`)
- Uses `INSERT ... ON CONFLICT (slug) DO NOTHING` for idempotency
- Seeds 6 environments:
  1. `linux-oom-kill` — Container OOM Kill (terminal, senior)
  2. `linux-disk-full-ghost` — Disk Full du Shows Nothing (terminal, mid)
  3. `docker-network-isolation` — Containers Cannot Reach Each Other (terminal, mid)
  4. `linux-fd-exhaustion` — File Descriptor Exhaustion (terminal, senior)
  5. `incident-friday-deploy` — Friday Deploy Decision (written, senior)
  6. `incident-comms-outage` — Write an Incident Slack Message (written, mid)
- Each environment includes objectives (2-4 per env) and hints (0-3 per env)
- No hardcoded UUIDs

**Files to create/update:**
- `backend/internal/seed/lab_environments.go`

---

## Step 8 — Wire everything

**Goal:** Register lab routes and wire all dependencies in router.go and main.go.

**Method — Update 2 existing files:**

### 8.1 — router.go
- Add imports: `labhandler`
- Add `labH *labhandler.Handler` to `NewRouter` parameters
- Register 7 routes (all require auth)

### 8.2 — main.go
- Add imports: `"github.com/crucible/crucible/internal/grader"`, `applab`, `labhandler`
- Create: `labRepo := postgres.NewLabRepo(db)`, `mockGrader := grader.NewMockGrader()`, `labSvc := applab.NewService(labRepo, mockGrader)`, `labH := labhandler.NewHandler(labSvc)`
- Add dev-only seed: `seed.SeedLabEnvironments(ctx, db.Pool)`
- Pass `labH` to `NewRouter`

**Files to update:**
- `backend/internal/httpapi/router.go`
- `backend/cmd/server/main.go`

---

## Step 9 — Frontend lab feature (types, API, queries)

**Goal:** Create the frontend lab types, API client, and React Query hooks.

**Method — Create 3 files:**

### 9.1 — Types
- `frontend/src/features/lab/types.ts` — `LabObjective`, `LabEnvironment`, `LabCommand`, `ConceptNote`, `LabFeedback`, `LabSession`, `StartSessionResponse` interfaces

### 9.2 — API
- `frontend/src/features/lab/api.ts` — `labApi` object with `listEnvironments()`, `startSession()`, `getSession()`, `recordCommand()`, `revealHint()`, `submitWritten()`, `endSession()` methods

### 9.3 — Queries
- `frontend/src/features/lab/queries.ts` — `useLabEnvironmentsQuery()` (staleTime 5min), `useLabSessionQuery(sessionId)` (enabled), `useStartSessionMutation()`, `useRecordCommandMutation(sessionId)` (invalidates session), `useRevealHintMutation(sessionId)`, `useEndSessionMutation(sessionId)` (invalidates session)

**Files to create:**
- `frontend/src/features/lab/types.ts`
- `frontend/src/features/lab/api.ts`
- `frontend/src/features/lab/queries.ts`

---

## Step 10 — LabScreen component

**Goal:** Create the main lab screen with 3 internal states: browser, session, feedback.

**Method — Create 1 large file with exact code from the prompt:**

- `frontend/src/features/lab/screens/LabScreen.tsx` — Contains 5 sub-components:
  1. **`EnvironmentBrowser`** — grid of lab environment cards with topic badge, difficulty badge, session type badge, name, description truncated to 2 lines, objectives count, Launch button; locked environments wrapped in `Locked` component
  2. **`TerminalSession`** — full-screen terminal layout with: top bar (topic badge, name, difficulty, hints count, Hints/End buttons), terminal body with `lab-term` scrolling output, command input with `root@{slug}:/# ` prompt, collapsible right panel (Hints & Objectives) with `.ex-tab`/`.ex-panel` styling, bottom bar (Back + Submit buttons), local state for optimistic command rendering
  3. **`WrittenSession`** — split layout: left side (judgment card with description + textarea with word count), right sticky sidebar (objectives list + Submit button, disabled < 20 words), uses `useMutation` for saving written answer before ending session
  4. **`FeedbackScreen`** — score hero with `ScoreNumber` component, 2-column grid (what worked vs what was missing), ideal approach callout, key commands terminal block, concepts to review list, Try Again + All Environments buttons
  5. **`LAB_STYLES`** — scoped `<style>` block with all class selectors from design reference (`.lab-session`, `.lab-bar`, `.lab-term`, `.lab-term-body`, `.lab-input`, `.lab-input-row`, `.ex-tab`, `.ex-panel`, `.lab-obj`, `.lab-hint`, `.lab-foot-bar`, `.lab-hint-head`, `.lab-hint-body`)
  6. **`LabScreen`** — main exported component with `labState` (browser|session|feedback), `activeSession`, `activeEnv`, `feedback` state; loads environments with `useLabEnvironmentsQuery()`; handles launch/end/abandon/retry lifecycle

**IMPORTANT:** The prompt specifies a fix for the `WrittenSession` component — replace the dynamic `import('../api')` with top-level imports `import { useMutation } from '@tanstack/react-query'` and `import { labApi } from '../api'`.

**Files to create:**
- `frontend/src/features/lab/screens/LabScreen.tsx`

---

## Step 11 — Wire Lab into App.tsx

**Goal:** Add the Lab route to the app router.

**Method — Update 1 existing file:**
- `frontend/src/app/App.tsx` — Import `LabScreen` and add `case PATHS.LAB: return <LabScreen />` in the `AppRouter` switch

**Files to update:**
- `frontend/src/app/App.tsx`

---

## Step 12 — Build and API flow verification

**Goal:** Verify backend compiles, frontend builds, and the lab API flow works end-to-end.

**Method — Run in order:**
1. `cd backend && go build ./...` — zero errors, then `go mod tidy`
2. `cd frontend && npm run typecheck` — zero errors
3. `cd frontend && npm run build` — succeeds
4. Start backend with PostgreSQL, test full lab flow via curl

# 5. TESTING AND VALIDATION

### Check 1 — Backend compiles
```bash
cd backend && go build ./...
# Zero errors
```

### Check 2 — Frontend type-checks
```bash
cd frontend && npm run typecheck
# Zero errors
```

### Check 3 — Frontend builds
```bash
cd frontend && npm run build
```

### Check 4 — Migration and seed
```bash
docker compose up -d postgres && sleep 3
cd backend && APP_ENV=development \
  DATABASE_URL=postgres://crucible:crucible@localhost:5432/crucible?sslmode=disable \
  APP_SESSION_SECRET=dev-session-secret-change-in-production-32ch \
  APP_ENCRYPTION_KEY=0000000000000000000000000000000000000000000000000000000000000000 \
  go run ./cmd/server &
sleep 3
```

### Check 5 — Environments seeded
```bash
docker exec -it $(docker compose ps -q postgres) \
  psql -U crucible -c "SELECT slug, session_type FROM lab_environments;"
# Must show 6 environments (4 terminal, 2 written)
```

### Check 6 — Full lab API flow
```bash
# Signup
curl -s -c /tmp/cookies.txt -X POST http://localhost:8080/api/v1/auth/signup \
  -H 'Content-Type: application/json' \
  -d '{"name":"Test","email":"test6@example.com","password":"password123","confirmPassword":"password123"}'

# List environments
curl -s -b /tmp/cookies.txt http://localhost:8080/api/v1/labs

# Start session
ENV_ID=$(curl -s -b /tmp/cookies.txt http://localhost:8080/api/v1/labs | \
  python3 -c "import sys,json; print(json.load(sys.stdin)[0]['id'])")
SESSION=$(curl -s -b /tmp/cookies.txt -X POST \
  http://localhost:8080/api/v1/labs/$ENV_ID/start)
SESSION_ID=$(echo $SESSION | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['session']['id'])")

# Record a command
curl -s -b /tmp/cookies.txt -X POST \
  http://localhost:8080/api/v1/lab-sessions/$SESSION_ID/commands \
  -H 'Content-Type: application/json' \
  -d '{"input":"dmesg -T | grep -i killed"}'

# End session and get feedback
curl -s -b /tmp/cookies.txt -X POST \
  http://localhost:8080/api/v1/lab-sessions/$SESSION_ID/end
# Must return feedback JSON with score and whatWasGood
```

### Definition of Done
- [ ] `go build ./...` zero errors
- [ ] `npm run typecheck` zero errors
- [ ] `npm run build` succeeds
- [ ] Migration 006 applied: `lab_environments`, `lab_sessions` tables exist
- [ ] 6 lab environments seeded (4 terminal, 2 written)
- [ ] `GET /api/v1/labs` returns all 6 environments
- [ ] `POST /api/v1/labs/{id}/start` creates session
- [ ] `POST /api/v1/lab-sessions/{id}/commands` records commands
- [ ] `POST /api/v1/lab-sessions/{id}/end` returns mock feedback with score
- [ ] Frontend lab screen renders environment browser grid
- [ ] Launching an environment shows terminal or written session
- [ ] End session shows feedback screen with score and what-was-good/missing
- [ ] Lab screen wired in `App.tsx` via `PATHS.LAB`
- [ ] Frozen files untouched
- [ ] No CSS files generated (scoped style block in component permitted)
