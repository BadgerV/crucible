import { useState } from 'react'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { Button, Badge, PageHead, Callout } from '@/components/ui'

const WEAK_AREAS = [
  { skill: 'Kubernetes Pod Networking', severity: 'high' as const },
  { skill: 'PostgreSQL Replication', severity: 'medium' as const },
  { skill: 'Terraform State Management', severity: 'low' as const },
]

const SEVERITY_DOT: Record<string, string> = {
  high: 'var(--fail)',
  medium: 'var(--warning)',
  low: 'var(--muted)',
}

export function ExamHubScreen() {
  const [tab, setTab] = useState<'upcoming' | 'submitted'>('upcoming')

  return (
    <div className="fl-content fl-fade">
      <PageHead
        eyebrow="Assessment"
        title="Exam Room"
        sub="Timed diagnostic exams that evaluate your skills under pressure."
      />

      {/* Tabs */}
      <div className="lab-tabs" style={{ marginBottom: 24 }}>
        {(['upcoming', 'submitted'] as const).map((t) => (
          <button
            key={t}
            className={'lab-tab' + (tab === t ? ' active' : '')}
            onClick={() => setTab(t)}
          >
            {t === 'upcoming' ? 'Upcoming Exam' : 'Past Submissions'}
          </button>
        ))}
      </div>

      {tab === 'upcoming' && (
        <div>
          {/* Readiness card */}
          <div className="fl-card fl-card--accent" style={{
            padding: 28, marginBottom: 24, borderLeft: '3px solid var(--ember-500)',
          }}>
            <div className="row between center" style={{ marginBottom: 16 }}>
              <div>
                <h2 className="t-h3" style={{ marginBottom: 4 }}>Senior SRE — Mock Exam</h2>
                <p className="t-small" style={{ color: 'var(--muted)' }}>
                  7 timed scenarios · 90 minutes · 6 diagnostic domains
                </p>
              </div>
              <Badge variant="warning">Available now</Badge>
            </div>

            {/* Progress bar (inline, no Progress component color prop needed) */}
            <div className="fl-progress" style={{ marginBottom: 12, height: 8, borderRadius: 4 }}>
              <span style={{
                display: 'block', height: '100%', width: '62%',
                borderRadius: 4, background: 'var(--ember-500)',
                transition: 'width 600ms ease',
              }} />
            </div>
            <div className="row between center" style={{ marginBottom: 20 }}>
              <span className="t-small" style={{ color: 'var(--muted)' }}>Readiness: 62%</span>
              <span className="t-small mono" style={{ color: 'var(--heading)' }}>Target: 80%</span>
            </div>

            <Callout kind="warning" label="Weak Areas to Review">
              <ul style={{ margin: '8px 0 0', paddingLeft: 0, listStyle: 'none' }}>
                {WEAK_AREAS.map((wa) => (
                  <li key={wa.skill} className="row center gap-3" style={{ marginBottom: 6 }}>
                    <span style={{
                      width: 8, height: 8, borderRadius: '50%', flexShrink: 0,
                      background: SEVERITY_DOT[wa.severity],
                    }} />
                    <span style={{ fontSize: 13, color: 'var(--body)' }}>{wa.skill}</span>
                    <span className="t-small" style={{ color: 'var(--muted)' }}>({wa.severity})</span>
                  </li>
                ))}
              </ul>
            </Callout>

            <div style={{ marginTop: 20 }}>
              <Button variant="primary" onClick={() => navigate(PATHS.LAB)}>
                Practice Weak Areas
              </Button>
            </div>
          </div>

          {/* Countdown info */}
          <div className="fl-card" style={{ padding: 20 }}>
            <div className="row between center">
              <div>
                <div className="t-label" style={{ marginBottom: 2 }}>Next scheduled exam</div>
                <span className="t-small" style={{ color: 'var(--muted)' }}>
                  Complete at least 80% of your current track to unlock the next exam.
                </span>
              </div>
              <Badge variant="steel">Track progress: 6/10 weeks</Badge>
            </div>
          </div>
        </div>
      )}

      {tab === 'submitted' && (
        <div style={{
          display: 'flex', flexDirection: 'column', alignItems: 'center',
          justifyContent: 'center', padding: '80px 0', gap: 16,
        }}>
          <span style={{ fontSize: 40, opacity: 0.4 }}>⏱</span>
          <h3 className="t-h3" style={{ color: 'var(--muted)' }}>No past submissions</h3>
          <p className="t-small" style={{ color: 'var(--muted)', textAlign: 'center', maxWidth: 320 }}>
            When you complete an exam, your results and scores will appear here. Focus on building your
            skills first.
          </p>
          <Button variant="ghost" onClick={() => navigate(PATHS.TRACKS)}>Browse Tracks</Button>
        </div>
      )}
    </div>
  )
}
