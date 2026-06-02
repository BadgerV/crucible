import { useTracksQuery, useEnrollMutation } from '../queries'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'

export function TracksScreen() {
  const { data: tracks, isLoading } = useTracksQuery()
  const enrollMutation = useEnrollMutation()

  if (isLoading) {
    return (
      <div className="fl-content">
        <div className="fl-empty">
          <p>Loading tracks…</p>
        </div>
      </div>
    )
  }

  const enrolled = tracks?.filter((t) => t.enrolled) || []
  const available = tracks?.filter((t) => !t.enrolled) || []

  return (
    <div className="fl-content">
      <h1 className="t-h1" style={{ marginBottom: '1.5rem' }}>Tracks</h1>

      {/* Currently enrolled */}
      {enrolled.length > 0 && (
        <section style={{ marginBottom: '2rem' }}>
          <h2 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.75rem', color: 'var(--muted)' }}>
            Currently enrolled
          </h2>
          <div className="row gap-12">
            {enrolled.map((track) => (
              <div key={track.id} className="fl-card col" style={{ flex: '1 1 300px', padding: '1.25rem' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '0.5rem' }}>
                  <h3 style={{ fontSize: '1rem', fontWeight: 600 }}>{track.name}</h3>
                  <span className="fl-badge fl-badge--success">Active</span>
                </div>
                <p style={{ fontSize: '0.875rem', color: 'var(--muted)', marginBottom: '0.75rem', lineHeight: 1.5 }}>
                  {track.description}
                </p>
                <p style={{ fontSize: '0.75rem', color: 'var(--muted)', marginBottom: '0.75rem' }}>
                  Week {track.currentWeek || 1} of {track.totalWeeks}
                </p>
                <button
                  className="fl-btn fl-btn--primary"
                  style={{ width: '100%' }}
                  onClick={() => navigate(PATHS.WORKSHOP)}
                >
                  Continue
                </button>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Available tracks */}
      {available.length > 0 && (
        <section>
          <h2 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.75rem', color: 'var(--muted)' }}>
            {enrolled.length > 0 ? 'More tracks' : 'Available tracks'}
          </h2>
          <div className="row gap-12">
            {available.map((track) => (
              <div key={track.id} className="fl-card col" style={{ flex: '1 1 300px', padding: '1.25rem' }}>
                <h3 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.5rem' }}>{track.name}</h3>
                <p style={{ fontSize: '0.875rem', color: 'var(--muted)', marginBottom: '0.75rem', lineHeight: 1.5 }}>
                  {track.description}
                </p>
                <p style={{ fontSize: '0.75rem', color: 'var(--muted)', marginBottom: '0.75rem' }}>
                  {track.totalWeeks} weeks
                </p>
                <button
                  className="fl-btn fl-btn--primary"
                  style={{ width: '100%' }}
                  onClick={() => enrollMutation.mutate(track.id)}
                  disabled={enrollMutation.isPending}
                >
                  {enrollMutation.isPending && enrollMutation.variables === track.id ? 'Enrolling…' : 'Enroll'}
                </button>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Empty state */}
      {(!tracks || tracks.length === 0) && (
        <div className="fl-empty">
          <h2>No tracks available</h2>
          <p>Check back later for new learning tracks.</p>
        </div>
      )}
    </div>
  )
}
