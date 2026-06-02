import { useState, useEffect, useRef } from 'react'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { Button, Badge, Callout } from '@/components/ui'

interface Props {
  trackName?: string
  solidSkills?: number
  skillsTotal?: number
  weakestArea?: string
  nextTrackName?: string
  nextTrackDesc?: string
}

const MASTERY_BADGES = [
  { label: 'Shell & Scripting', state: 'solid' as const },
  { label: 'Process Management', state: 'solid' as const },
  { label: 'File Systems', state: 'solid' as const },
  { label: 'Systemd & Services', state: 'shaky' as const },
  { label: 'Networking', state: 'shaky' as const },
  { label: 'Security Hardening', state: 'blind' as const },
]

export function TrackCompleteScreen({
  trackName = 'Linux Mastery',
  solidSkills = 18,
  skillsTotal = 24,
  weakestArea = 'Security Hardening',
  nextTrackName = 'Kubernetes Essentials',
  nextTrackDesc = 'Container orchestration: pods, deployments, services, networking, and cluster management.',
}: Props) {
  const [count, setCount] = useState(0)
  const [reveal, setReveal] = useState(false)
  const intervalRef = useRef<ReturnType<typeof setInterval>>()

  useEffect(() => {
    // Animate skill count 0 → N over 1200ms
    const steps = 30
    const increment = solidSkills / steps
    const duration = 1200 / steps
    let current = 0
    intervalRef.current = setInterval(() => {
      current++
      setCount(Math.min(Math.round(increment * current), solidSkills))
      if (current >= steps) {
        clearInterval(intervalRef.current)
        setReveal(true)
      }
    }, duration)
    return () => clearInterval(intervalRef.current)
  }, [solidSkills])

  const handleReturnHome = () => navigate(PATHS.HOME)
  const handleNextTrack = () => navigate(PATHS.TRACKS)

  return (
    <div className="fl-content fl-fade">
      {/* Hero */}
      <div style={{
        textAlign: 'center', padding: '48px 0 32px',
      }}>
        <div style={{
          width: 64, height: 64, borderRadius: '50%', margin: '0 auto 20px',
          display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
          background: 'var(--ember-500)', fontSize: 28,
        }}>
          🏆
        </div>
        <h1 className="t-display" style={{ fontSize: 32, marginBottom: 8 }}>
          {trackName} Complete
        </h1>
        <p className="t-body" style={{ color: 'var(--muted)', maxWidth: 400, margin: '0 auto' }}>
          You've worked through every lesson, lab, and checkpoint in this track.
          Here's what you've achieved.
        </p>
      </div>

      {/* Animated skill count */}
      <div style={{
        textAlign: 'center', padding: '24px 0 32px',
      }}>
        <div style={{
          fontFamily: 'var(--font-display)', fontSize: 56, fontWeight: 800,
          color: 'var(--heading)', lineHeight: 1,
        }}>
          {count}
        </div>
        <div className="t-small" style={{ color: 'var(--muted)', marginTop: 4 }}>
          of {skillsTotal} skills demonstrated
        </div>
      </div>

      {/* Mastery badges — reveal after count animation */}
      <div style={{
        display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 10,
        marginBottom: 32, opacity: reveal ? 1 : 0,
        transition: 'opacity 500ms ease 200ms',
      }}>
        {MASTERY_BADGES.map((m) => (
          <div key={m.label} className="fl-card" style={{
            padding: '14px 18px', display: 'flex', alignItems: 'center', gap: 10,
            borderLeft: `2px solid ${
              m.state === 'solid' ? 'var(--pass)' :
              m.state === 'shaky' ? 'var(--warning)' : 'var(--fail)'
            }`,
          }}>
            <span style={{
              width: 20, height: 20, borderRadius: '50%', flexShrink: 0,
              display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
              fontSize: 10, fontWeight: 700,
              background: m.state === 'solid' ? 'var(--pass)' :
                          m.state === 'shaky' ? 'var(--warning)' : 'var(--float)',
              color: m.state === 'solid' || m.state === 'shaky' ? '#fff' : 'var(--muted)',
            }}>
              {m.state === 'solid' ? '✓' : m.state === 'shaky' ? '〜' : '○'}
            </span>
            <span style={{
              fontFamily: 'var(--font-ui)', fontSize: 13, fontWeight: 500,
              color: m.state === 'solid' ? 'var(--heading)' : 'var(--body)',
            }}>
              {m.label}
            </span>
            <Badge variant={
              m.state === 'solid' ? 'pass' :
              m.state === 'shaky' ? 'warning' : 'fail'
            }>
              {m.state}
            </Badge>
          </div>
        ))}
      </div>

      {/* Gap callout */}
      <div style={{
        opacity: reveal ? 1 : 0, transition: 'opacity 500ms ease 500ms',
      }}>
        <Callout kind="warning" label="Biggest Gap">
          <strong>{weakestArea}</strong> — This area had the lowest diagnostic score
          across all sessions. Consider revisiting it in the lab or adding a custom
          domain to target it directly.
        </Callout>
      </div>

      {/* Next track card */}
      <div className="fl-card" style={{
        padding: 24, marginTop: 24, marginBottom: 32,
        opacity: reveal ? 1 : 0, transition: 'opacity 500ms ease 700ms',
      }}>
        <div className="row center gap-3" style={{ marginBottom: 12 }}>
          <span style={{ fontSize: 22 }}>📘</span>
          <div>
            <div className="t-label" style={{ marginBottom: 2 }}>Recommended Next</div>
            <h3 className="t-h3" style={{ margin: 0 }}>{nextTrackName}</h3>
          </div>
        </div>
        <p className="t-body" style={{ color: 'var(--muted)', marginBottom: 16 }}>
          {nextTrackDesc}
        </p>
        <div className="row gap-3">
          <Button variant="primary" onClick={handleNextTrack}>Enroll Now</Button>
          <Button variant="ghost" onClick={handleReturnHome}>Return Home</Button>
        </div>
      </div>
    </div>
  )
}
