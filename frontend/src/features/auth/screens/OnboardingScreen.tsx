import { useState } from 'react'
import { useAuthStore } from '@/core/stores/authStore'
import { authApi } from '../api'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { Button, Callout } from '@/components/ui'
import { LogoMark } from '@/components/ui/Logo'

const STEPS = ['Welcome', 'Role & Focus', 'Schedule']

const ROLES = [
  { id: 'sre', label: 'SRE' },
  { id: 'devops', label: 'DevOps' },
  { id: 'platform', label: 'Platform Engineer' },
  { id: 'backend', label: 'Backend Engineer' },
  { id: 'infra', label: 'Infrastructure' },
  { id: 'security', label: 'Security' },
]

const LEVELS = ['Junior', 'Mid', 'Senior', 'Staff+']

const TOPICS = [
  'Linux', 'Networking', 'Kubernetes', 'CI/CD',
  'Monitoring', 'Security', 'Cloud', 'Scripting',
]

const DAYS = ['Mon–Wed–Fri', 'Tue–Thu', 'Weekends', 'Daily']

export function OnboardingScreen() {
  const { user, setUser } = useAuthStore()
  const [step, setStep] = useState(1)
  const [role, setRole] = useState('')
  const [level, setLevel] = useState('')
  const [topics, setTopics] = useState<string[]>([])
  const [schedule, setSchedule] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const toggleTopic = (t: string) => {
    setTopics((prev) => prev.includes(t) ? prev.filter((x) => x !== t) : [...prev, t])
  }

  const handleComplete = async () => {
    setSubmitting(true)
    try {
      await authApi.completeOnboarding()
      if (user) {
        setUser({ ...user, onboardingComplete: true })
      }
      navigate(PATHS.HOME)
    } catch {
      // If the API fails, navigate anyway for dev flow
      if (user) {
        setUser({ ...user, onboardingComplete: true })
      }
      navigate(PATHS.HOME)
    }
  }

  return (
    <div style={{
      display: 'flex', minHeight: '100vh',
      background: 'var(--bg)', color: 'var(--body)',
    }}>
      {/* Left rail */}
      <div style={{
        width: 280, flexShrink: 0, borderRight: '1px solid var(--border)',
        padding: '48px 32px', display: 'flex', flexDirection: 'column',
        background: 'var(--elevated)',
      }}>
        <div style={{ marginBottom: 48 }}>
          <LogoMark />
        </div>

        <nav style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {STEPS.map((label, i) => {
            const num = i + 1
            const done = num < step
            const active = num === step
            return (
              <button
                key={num}
                disabled
                style={{
                  display: 'flex', alignItems: 'center', gap: 12, padding: '10px 14px',
                  borderRadius: 8, border: 'none', cursor: 'default',
                  background: active ? 'var(--float)' : done ? 'rgba(230, 119, 0, 0.08)' : 'transparent',
                  color: done ? 'var(--ember-400)' : active ? 'var(--heading)' : 'var(--muted)',
                  fontFamily: 'var(--font-ui)', fontSize: 13, fontWeight: active ? 600 : 400,
                  textAlign: 'left',
                }}
              >
                <span style={{
                  width: 24, height: 24, borderRadius: '50%', flexShrink: 0,
                  display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 11, fontWeight: 700,
                  background: done ? 'var(--ember-500)' : active ? 'var(--ember-500)' : 'var(--float)',
                  color: done || active ? '#1a0e02' : 'var(--muted)',
                  border: done || active ? 'none' : '1.5px solid var(--border-2)',
                }}>
                  {done ? '✓' : num}
                </span>
                <span>{label}</span>
              </button>
            )
          })}
        </nav>
      </div>

      {/* Right stage */}
      <div style={{ flex: 1, padding: '48px 64px', maxWidth: 720 }}>
        {step === 1 && (
          <div className="fl-fade">
            <div style={{
              fontFamily: 'var(--font-display)', fontSize: 32, fontWeight: 700,
              color: 'var(--heading)', marginBottom: 8, lineHeight: 1.15,
            }}>
              Welcome to Crucible
            </div>
            <p className="t-body" style={{ color: 'var(--muted)', marginBottom: 32, maxWidth: 480 }}>
              A hands-on platform for DevOps and SRE skill development. You'll diagnose real
              incidents, practice with live environments, and track your mastery over time.
            </p>
            <div style={{
              background: 'var(--float)', borderRadius: 12, padding: 24, marginBottom: 32,
              border: '1px solid var(--border)',
            }}>
              <p className="t-small" style={{ color: 'var(--body)', lineHeight: 1.6 }}>
                <strong style={{ color: 'var(--heading)' }}>What to expect:</strong><br />
                • Interactive lab environments built on real infrastructure<br />
                • AI-powered grading that evaluates your diagnostic approach<br />
                • A competency map that tracks every skill you demonstrate<br />
                • Spaced repetition reviews to reinforce what you've learned
              </p>
            </div>
            <Button variant="primary" onClick={() => setStep(2)}>
              Begin Setup →
            </Button>
          </div>
        )}

        {step === 2 && (
          <div className="fl-fade">
            <div style={{
              fontFamily: 'var(--font-display)', fontSize: 26, fontWeight: 700,
              color: 'var(--heading)', marginBottom: 24,
            }}>
              Role & Focus
            </div>

            <div className="t-label" style={{ marginBottom: 8 }}>Your Role</div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3,1fr)', gap: 8, marginBottom: 24 }}>
              {ROLES.map((r) => (
                <button
                  key={r.id}
                  onClick={() => setRole(r.id)}
                  style={{
                    padding: '10px 14px', borderRadius: 8, border: '1px solid var(--border)',
                    background: role === r.id ? 'var(--ember-500)' : 'var(--elevated)',
                    color: role === r.id ? '#1a0e02' : 'var(--body)',
                    fontFamily: 'var(--font-ui)', fontSize: 13, fontWeight: 500,
                    cursor: 'pointer', textAlign: 'center',
                    transition: 'all 120ms ease',
                  }}
                >
                  {r.label}
                </button>
              ))}
            </div>

            <div className="t-label" style={{ marginBottom: 8 }}>Experience Level</div>
            <div style={{ display: 'flex', gap: 8, marginBottom: 24 }}>
              {LEVELS.map((l) => (
                <button
                  key={l}
                  onClick={() => setLevel(l)}
                  style={{
                    padding: '8px 18px', borderRadius: 8, border: '1px solid var(--border)',
                    background: level === l ? 'var(--ember-500)' : 'var(--elevated)',
                    color: level === l ? '#1a0e02' : 'var(--body)',
                    fontFamily: 'var(--font-ui)', fontSize: 13, fontWeight: 500,
                    cursor: 'pointer', transition: 'all 120ms ease',
                  }}
                >
                  {l}
                </button>
              ))}
            </div>

            <div className="t-label" style={{ marginBottom: 8 }}>Topics You Want to Focus On</div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4,1fr)', gap: 8, marginBottom: 32 }}>
              {TOPICS.map((t) => {
                const selected = topics.includes(t)
                return (
                  <button
                    key={t}
                    onClick={() => toggleTopic(t)}
                    style={{
                      padding: '10px 14px', borderRadius: 8,
                      border: selected ? '1px solid var(--ember-500)' : '1px solid var(--border)',
                      background: selected ? 'rgba(230, 119, 0, 0.1)' : 'var(--elevated)',
                      color: selected ? 'var(--ember-400)' : 'var(--body)',
                      fontFamily: 'var(--font-ui)', fontSize: 13,
                      cursor: 'pointer', transition: 'all 120ms ease',
                    }}
                  >
                    {t}
                  </button>
                )
              })}
            </div>

            <div className="row gap-3">
              <Button variant="primary" onClick={() => setStep(3)} disabled={!role || !level}>
                Continue →
              </Button>
              <Button variant="ghost" onClick={() => setStep(1)}>Back</Button>
            </div>
          </div>
        )}

        {step === 3 && (
          <div className="fl-fade">
            <div style={{
              fontFamily: 'var(--font-display)', fontSize: 26, fontWeight: 700,
              color: 'var(--heading)', marginBottom: 24,
            }}>
              Almost Ready
            </div>

            <div className="t-label" style={{ marginBottom: 8 }}>Preferred Practice Schedule</div>
            <div style={{ display: 'flex', gap: 8, marginBottom: 32 }}>
              {DAYS.map((d) => (
                <button
                  key={d}
                  onClick={() => setSchedule(d)}
                  style={{
                    padding: '8px 18px', borderRadius: 8, border: '1px solid var(--border)',
                    background: schedule === d ? 'var(--ember-500)' : 'var(--elevated)',
                    color: schedule === d ? '#1a0e02' : 'var(--body)',
                    fontFamily: 'var(--font-ui)', fontSize: 13,
                    cursor: 'pointer', transition: 'all 120ms ease',
                  }}
                >
                  {d}
                </button>
              ))}
            </div>

            <Callout kind="info" label="AI Provider">
              To get the most out of Crucible, configure an AI provider key in Settings.
              Without one, grading will use simulated feedback.
            </Callout>

            <div style={{
              marginTop: 24, background: 'var(--float)', borderRadius: 12,
              padding: 20, border: '1px solid var(--border-2)',
              display: 'flex', alignItems: 'center', gap: 16,
            }}>
              <span style={{ fontSize: 22 }}>⚡</span>
              <div>
                <div style={{ fontWeight: 600, color: 'var(--heading)', fontSize: 14, marginBottom: 2 }}>
                  Limited mode active
                </div>
                <p className="t-small" style={{ color: 'var(--muted)' }}>
                  Without a provider key, all lab sessions use mock grading. You can still complete
                  labs and build your skill map.
                </p>
              </div>
            </div>

            <div style={{ marginTop: 32 }}>
              <Button variant="primary" onClick={handleComplete} loading={submitting}>
                Enter Crucible
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
