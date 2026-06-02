import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { useDashboardQuery } from '../queries'

export function DashboardScreen() {
  const { data: summary, isLoading } = useDashboardQuery()

  if (isLoading) {
    return (
      <div className="fl-content">
        <div className="fl-empty">
          <p>Loading dashboard…</p>
        </div>
      </div>
    )
  }

  if (!summary) {
    return (
      <div className="fl-content">
        <div className="fl-empty">
          <h2>Welcome to Crucible</h2>
          <p>Could not load your dashboard.</p>
        </div>
      </div>
    )
  }

  // Day-1 empty state
  if (summary.isFirstDay) {
    return (
      <div className="fl-content">
        <div className="fl-empty" style={{ textAlign: 'center', paddingTop: '4rem' }}>
          <svg width="48" height="48" viewBox="0 0 32 32" fill="none" style={{ marginBottom: '1rem' }}>
            <rect x={1} y={1} width={30} height={30} rx={8} fill="#0C0F16" stroke="#1E2438" />
          </svg>
          <h1 className="t-h1">Day one.</h1>
          <p style={{ color: 'var(--muted)', maxWidth: 400, margin: '0.5rem auto 1.5rem' }}>
            You're all set up. Add an AI provider to begin your first lesson.
          </p>

          {!summary.hasProvider && (
            <div className="fl-badge fl-badge--warning" style={{ marginBottom: '1.5rem', display: 'inline-flex', gap: 8, alignItems: 'center' }}>
              <span>⚠</span> Add your AI provider first
            </div>
          )}

          <div style={{ display: 'flex', gap: 12, justifyContent: 'center', flexWrap: 'wrap' }}>
            <button
              className="fl-btn fl-btn--primary"
              onClick={() => navigate(PATHS.WORKSHOP)}
            >
              Start your first lesson
            </button>
            <button
              className="fl-btn fl-btn--secondary"
              onClick={() => navigate(PATHS.TRACKS)}
            >
              Browse tracks
            </button>
            <button
              className="fl-btn fl-btn--ghost"
              onClick={() => navigate(PATHS.SETTINGS)}
            >
              Configure provider
            </button>
          </div>
        </div>
      </div>
    )
  }

  // Normal state — stat cards
  return (
    <div className="fl-content">
      <h1 className="t-h1" style={{ marginBottom: '1.5rem' }}>Dashboard</h1>

      <div className="row gap-12" style={{ marginBottom: '1.5rem' }}>
        {/* Solid skills */}
        <div className="fl-card col" style={{ flex: 1, padding: '1.25rem' }}>
          <div className="fl-stat">
            <span className="fl-stat-value" style={{ color: 'var(--success)' }}>{summary.skillsSolid}</span>
            <span className="fl-stat-label">Solid</span>
          </div>
        </div>

        {/* Shaky skills */}
        <div className="fl-card col" style={{ flex: 1, padding: '1.25rem' }}>
          <div className="fl-stat">
            <span className="fl-stat-value" style={{ color: 'var(--warning)' }}>{summary.skillsShaky}</span>
            <span className="fl-stat-label">Shaky</span>
          </div>
        </div>

        {/* Blind spots */}
        <div className="fl-card col" style={{ flex: 1, padding: '1.25rem' }}>
          <div className="fl-stat">
            <span className="fl-stat-value" style={{ color: 'var(--muted)' }}>{summary.skillsBlind}</span>
            <span className="fl-stat-label">Blind spots</span>
          </div>
        </div>

        {/* This week */}
        <div className="fl-card col" style={{ flex: 1, padding: '1.25rem' }}>
          <div className="fl-stat">
            <span className="fl-stat-value">{summary.lessonsThisWeek - summary.lessonsComplete}</span>
            <span className="fl-stat-label">This week</span>
          </div>
        </div>
      </div>

      {/* Current week card */}
      {summary.trackName ? (
        <div className="fl-card" style={{ padding: '1.5rem' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <div>
              <h2 style={{ fontSize: '1.125rem', fontWeight: 600, marginBottom: '0.25rem' }}>
                {summary.weekTitle || `Week ${summary.weekNumber}`}
              </h2>
              <p style={{ color: 'var(--muted)', fontSize: '0.875rem' }}>
                {summary.trackName} — Day {summary.dayNumber}
              </p>
            </div>
            <button
              className="fl-btn fl-btn--primary"
              onClick={() => navigate(PATHS.WORKSHOP)}
            >
              Continue
            </button>
          </div>
          {summary.lessonsThisWeek > 0 && (
            <div style={{ marginTop: '1rem' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.75rem', marginBottom: '0.25rem' }}>
                <span>Progress</span>
                <span>{summary.lessonsComplete}/{summary.lessonsThisWeek}</span>
              </div>
              <div style={{ height: 6, background: 'var(--border)', borderRadius: 3, overflow: 'hidden' }}>
                <div style={{
                  height: '100%',
                  width: `${Math.round((summary.lessonsComplete / summary.lessonsThisWeek) * 100)}%`,
                  background: 'var(--accent)',
                  borderRadius: 3,
                  transition: 'width 0.3s ease',
                }} />
              </div>
            </div>
          )}
        </div>
      ) : (
        <div className="fl-card" style={{ padding: '1.5rem' }}>
          <p style={{ marginBottom: '0.75rem', color: 'var(--muted)' }}>
            No active track. Enroll in a track to get started.
          </p>
          <button
            className="fl-btn fl-btn--primary"
            onClick={() => navigate(PATHS.TRACKS)}
          >
            Browse Tracks
          </button>
        </div>
      )}
    </div>
  )
}
