# 1. OBJECTIVE

Implement the remaining screens (ToastHost, Onboarding, Domain Builder, Exam Hub, Track Complete), add the `completeOnboarding` API method, wire them into the app router, and add a provider status dot to the sidebar. After this, all placeholder screens are replaced and the product is navigable end-to-end.

# 2. CONTEXT SUMMARY

### Current State
- **App.tsx**: Routes for Exam (`PATHS.EXAM`) and Domain Builder (`PATHS.DOMAIN_BUILDER`) render `<PlaceholderScreen>`. The `onboarding` auth status also shows a placeholder. No route handles `/tracks/:id/complete`.
- **AppShell.tsx**: Sidebar has 9 nav items and user info, but no provider connection dot.
- **uiStore.ts**: Toast interface uses `variant` field (`variant?: 'info' | 'success' | 'warning' | 'error'`). `addToast(message, type)` stores the second param as `variant`. `removeToast(id)` exists.
- **authStore.ts**: AuthUser includes `onboardingComplete: boolean`. `setUser` sets status to `authenticated`.
- **auth/api.ts**: Has `me`, `signup`, `login`, `logout` — no `completeOnboarding` method.
- **auth/types.ts**: Already has `onboardingComplete: boolean` on AuthUser.
- **Settings**: `settingsApi.listProviderKeys` exists at `GET /api/v1/settings/provider-keys` — can detect if user has a provider configured.
- **CSS classes**: All needed classes exist in frozen files: `fl-fade`, `fl-card--accent`, `fl-tile`, `lab-tabs`, `fl-diagram`, `fl-callout--*`, `pv-dot` (`.on`/`.off`), `fl-progress`, `t-h1`–`t-h3`, `t-display`, `t-body`, `t-small`, `t-label`, `mono`. No `gap-12` utility exists (only `gap-1` through `gap-6`).
- **Components**: `Progress` does NOT accept a `color` prop. `Callout` uses `kind` prop. `Icon` renders empty SVG (relies on CSS data-icon paths).
- **Query keys**: `keys.settings.keys()` = `['settings', 'provider-keys']`.

### Key Constraints
- **FROZEN FILE RULE**: Do not modify files in `frontend/src/styles/` or `frontend/src/components/ui/`.
- No CSS file generation allowed. Scoped `<style>` blocks inside component files permitted.
- No SVG path generation.

# 3. APPROACH OVERVIEW

A frontend-only implementation across 10 steps. The new screens use realistic placeholder data (no backend exam endpoints exist yet). The order follows dependencies: API method first, then ToastHost (needed by other screens), then the four screens, then router wiring, then sidebar enhancement.

**Adjustments from prompt code:**
- ToastHost uses `toast.variant` (interface field is `variant`, not `type`)
- `Progress` component lacks `color` prop → ExamHubScreen uses inline bar with `.fl-progress` + ember `<span>`
- `authApi.completeOnboarding` must be added (doesn't exist yet)
- Existing CSS classes used instead of raw inline styles where possible

# 4. IMPLEMENTATION STEPS

## Step 1 — Add `completeOnboarding` to authApi

**Goal:** Provide the API endpoint so OnboardingScreen can call it.

**Method:** Edit `frontend/src/features/auth/api.ts` — add:
```typescript
completeOnboarding: () => api.post<{ status: string }>('/api/v1/auth/onboarding/complete'),
```

**Files:**
- `frontend/src/features/auth/api.ts` (edit)

---

## Step 2 — Create ToastHost component

**Goal:** Render the toast notification stack bottom-right. Toasts are already accumulated in uiStore state but never rendered.

**Method:** Create `frontend/src/app/components/ToastHost.tsx`:
- Read `toasts` and `removeToast` from `useUIStore`
- Use `toast.variant` to determine icon/color per toast (info→target/steel, success→check/green, error→x/red)
- Each toast: elevated card with left border accent, icon, message, close X button
- Click dismiss via `removeToast(toast.id)`
- Animate in with inline `fl-fade 220ms` style

**Key detail:** Use `toast.variant` (not `toast.type`) to match the actual Toast interface.

**Files:**
- `frontend/src/app/components/ToastHost.tsx` (create)

---

## Step 3 — Wire ToastHost into AppShell

**Goal:** Ensure ToastHost renders inside the app layout so all screens can show toasts.

**Method:** Edit `frontend/src/app/layouts/AppShell.tsx`:
- Add `import { ToastHost } from '../components/ToastHost'`
- Add `<ToastHost />` at the end of the JSX, just before the closing `</div>` of `.fl-app`

**Files:**
- `frontend/src/app/layouts/AppShell.tsx` (edit)

---

## Step 4 — Create OnboardingScreen

**Goal:** 3-step first-run wizard (Welcome → Role & Focus → Schedule) that calls `completeOnboarding` and navigates home.

**Method:** Create `frontend/src/features/auth/screens/OnboardingScreen.tsx`:
- Two-column layout: left rail (280px) with step indicators, right stage
- Step 1: Welcome with LogoMark, description, "Begin Setup" button
- Step 2: Role selector, level picker, topic tiles grid (3 cols)
- Step 3: AI provider info callout, limited-mode warning card, "Enter Crucible" button
- Final button calls `authApi.completeOnboarding()`, updates authStore user with `onboardingComplete: true`, navigates to `PATHS.HOME`

**Files:**
- `frontend/src/features/auth/screens/OnboardingScreen.tsx` (create)

---

## Step 5 — Create DomainBuilderScreen

**Goal:** Describe → Generate → Approve flow for creating custom competency maps.

**Method:** Create `frontend/src/features/domainBuilder/screens/DomainBuilderScreen.tsx`:
- Three internal phases: `'input'`, `'generating'`, `'done'`
- Input phase: textarea with word count, level buttons, example presets
- Generating phase: spinner + 4-step animated checklist (simulated with useEffect/850ms intervals)
- Done phase: preview card with "Map generated" badge, diagram placeholder, approve/regenerate/cancel buttons

**Files:**
- `frontend/src/features/domainBuilder/screens/DomainBuilderScreen.tsx` (create)

---

## Step 6 — Create ExamHubScreen

**Goal:** Show upcoming exam readiness with weak areas, plus submitted/past exams.

**Method:** Create `frontend/src/features/exam/screens/ExamHubScreen.tsx`:
- Two tabs: `'upcoming'` and `'submitted'`
- Upcoming: accent card with readiness score, countdown, weak areas list with severity dots, CTA
- **Adjustment:** Use `fl-progress` CSS class with ember `<span>` instead of `<Progress color="ember">` (Progress primitive doesn't accept `color` prop)
- Submitted tab: empty state (clock icon + message) until backend exam endpoints exist
- Past exams: conditional section (empty by default)

**Files:**
- `frontend/src/features/exam/screens/ExamHubScreen.tsx` (create)

---

## Step 7 — Create TrackCompleteScreen

**Goal:** Track completion moment with animated skill count and mastery progression.

**Method:** Create `frontend/src/features/tracks/screens/TrackCompleteScreen.tsx`:
- Accepts props with defaults (trackName, solidSkills, skillsTotal, weakestArea, etc.)
- Animated skill count from 0→N over 1200ms using setInterval
- Mastery badge progression display with reveal animation
- Solid skills list as pass-styled badges
- Gap callout using `fl-callout--warning` classes
- Recommended next track card with icon + reason + action buttons
- "Return Home" button

**Files:**
- `frontend/src/features/tracks/screens/TrackCompleteScreen.tsx` (create)

---

## Step 8 — Wire all screens into App.tsx

**Goal:** Replace all placeholder screens with real implementations.

**Method:** Edit `frontend/src/app/App.tsx`:
- Add imports for `OnboardingScreen`, `DomainBuilderScreen`, `ExamHubScreen`, `TrackCompleteScreen`
- Replace `status === 'onboarding'` placeholder → `<OnboardingScreen />`
- Replace `PATHS.EXAM` placeholder → `<ExamHubScreen />`
- Replace `PATHS.DOMAIN_BUILDER` placeholder → `<DomainBuilderScreen />`
- Add `/tracks/:id/complete` route handler: `if (currentRoute.startsWith('/tracks/') && currentRoute.endsWith('/complete'))`
- Keep `PlaceholderScreen` for the "Not Found" fallback only

**Files:**
- `frontend/src/app/App.tsx` (edit)

---

## Step 9 — Update AppShell sidebar with provider status dot

**Goal:** Show provider connection status in the sidebar via green/red dot.

**Method:** Edit `frontend/src/app/layouts/AppShell.tsx`:
- Import `useQuery`, `settingsApi`, `keys`
- Add query: `useQuery({ queryKey: keys.settings.keys(), queryFn: settingsApi.listProviderKeys, staleTime: 5 * 60 * 1000 })`
- In the side-bottom section, before/after the user info, add a provider row with:
  - A dot: `<span className={`pv-dot ${hasProvider ? 'on' : 'off'}`} />`
  - Label text
  - The `.pv-dot` CSS classes (`.on`/`.off`) already exist in `layout.css`

**Files:**
- `frontend/src/app/layouts/AppShell.tsx` (edit)

---

## Step 10 — Verification

Run in order:

```bash
cd frontend && npm run typecheck
cd frontend && npm run build
```

Then verify visually via `npm run dev`.

# 5. TESTING AND VALIDATION

### Build Validation
1. `cd frontend && npm run typecheck` — zero TypeScript errors
2. `cd frontend && npm run build` — zero build errors

### Visual Walkthrough
Open dev server and verify:

1. **Toast**: Log in, enroll in a track → success toast appears bottom-right with icon + message. Click to dismiss.
2. **Onboarding**: Create a new account → lands on OnboardingScreen with 3-step rail. Complete all 3 steps → navigates to Dashboard.
3. **Domain Builder**: Navigate to `/builder` → textarea + level buttons + example presets. Submit shows generation animation → preview card.
4. **Exam Hub**: Navigate to `/exam` → upcoming exam card with readiness bar + weak areas. "Just submitted" tab shows empty state.
5. **Track Complete**: Navigate to `/tracks/:id/complete` → animated skill count 0→N, mastery badges, skills list, weak area callout, next track recommendation.
6. **Knowledge Map**: Navigate to `/knowledge` → existing KnowledgeMapScreen renders (no regression).
7. **Review Queue**: Navigate to `/review` → existing ReviewQueueScreen renders (no regression).
8. **Settings**: Navigate to `/settings` → provider dot in sidebar goes green after saving a provider key.
9. **No broken routes**: Every nav item renders a real screen. No "PlaceholderScreen" messages except the "Not Found" fallback.

### File Change Summary
| File | Action |
|------|--------|
| `frontend/src/features/auth/api.ts` | Edit — add `completeOnboarding()` |
| `frontend/src/app/components/ToastHost.tsx` | **CREATE** |
| `frontend/src/app/layouts/AppShell.tsx` | Edit — add ToastHost + provider dot |
| `frontend/src/features/auth/screens/OnboardingScreen.tsx` | **CREATE** |
| `frontend/src/features/domainBuilder/screens/DomainBuilderScreen.tsx` | **CREATE** |
| `frontend/src/features/exam/screens/ExamHubScreen.tsx` | **CREATE** |
| `frontend/src/features/tracks/screens/TrackCompleteScreen.tsx` | **CREATE** |
| `frontend/src/app/App.tsx` | Edit — wire all new screens |

### Frozen Files (NOT modified)
- `frontend/src/styles/*.css` — all 8 files
- `frontend/src/components/ui/*` — all UI primitives


