import { useState, useRef, useEffect } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Button, Badge } from '@/components/ui'
import { Icon } from '@/components/ui/Icon'
import {
  useLabEnvironmentsQuery, useStartSessionMutation,
  useRecordCommandMutation, useRevealHintMutation, useEndSessionMutation,
} from '../queries'
import { labApi } from '../api'
import type { LabEnvironment, LabSession, LabFeedback, LabCommand } from '../types'

type LabState = 'browser' | 'session' | 'feedback'

const TOPIC_LABEL: Record<string, string> = {
  linux: 'Linux', docker: 'Docker', kubernetes: 'Kubernetes',
  aws: 'AWS', incident: 'Incident Response', platform: 'Platform',
}

const DIFFICULTY_VARIANT: Record<string, string> = {
  junior: 'default', mid: 'steel', senior: 'warning', staff: 'fail',
}

/* ── Inline fallback components for missing UI exports ── */

function PageHead({ eyebrow, title, sub }: { eyebrow: string; title: string; sub: string }) {
  return (
    <div style={{ marginBottom: 24 }}>
      <div className="t-label" style={{ marginBottom: 8 }}>{eyebrow}</div>
      <h2 className="t-h1" style={{ marginBottom: 12 }}>{title}</h2>
      <p className="t-body" style={{ color: 'var(--body)', maxWidth: 640, lineHeight: 1.6 }}>{sub}</p>
    </div>
  )
}

function Locked({ tip, children }: { tip: string; children: React.ReactNode }) {
  return (
    <div style={{ position: 'relative', opacity: 0.55, pointerEvents: 'none' }}>
      {children}
      <div style={{
        position: 'absolute', inset: 0, display: 'flex', alignItems: 'center',
        justifyContent: 'center', background: 'rgba(0,0,0,0.1)', borderRadius: 'var(--r-card)',
      }}>
        <span className="t-small" style={{ color: 'var(--muted)', fontSize: 12 }}>{tip}</span>
      </div>
    </div>
  )
}

function ScoreNumber({ value, max, size = 48 }: { value: number; max: number; size?: number }) {
  const pct = max > 0 ? Math.round((value / max) * 100) : 0
  const color = pct >= 75 ? 'var(--pass)' : pct >= 45 ? 'var(--warning)' : 'var(--fail)'
  return (
    <div style={{ display: 'inline-flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
      <span style={{ fontSize: size, fontWeight: 700, fontFamily: 'var(--font-mono)', color, lineHeight: 1 }}>
        {pct}<span style={{ fontSize: size * 0.4, opacity: 0.5 }}>%</span>
      </span>
      <span className="t-small" style={{ color: 'var(--muted)' }}>{value}/{max}</span>
    </div>
  )
}

/* ── Environment Browser ── */
function EnvironmentBrowser({
  envs,
  onLaunch,
  isLaunching,
}: {
  envs: LabEnvironment[]
  onLaunch: (env: LabEnvironment) => void
  isLaunching: boolean
}) {
  return (
    <div className="fl-content fl-fade">
      <PageHead
        eyebrow="Lab"
        title="Environments"
        sub="Real broken scenarios drawn from production failures. No curriculum, no clock — diagnose at your own pace, then get graded against how a senior would respond."
      />
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2,1fr)', gap: 16 }}>
        {envs.map((e) => {
          const card = (
            <div className="fl-card fl-card--hover" style={{
              padding: 20, display: 'flex', flexDirection: 'column', height: '100%',
            }}>
              <div className="row center gap-2" style={{ marginBottom: 12 }}>
                <Badge variant="default">{TOPIC_LABEL[e.topic] ?? e.topic}</Badge>
                <Badge variant={DIFFICULTY_VARIANT[e.difficulty] ?? 'muted'}>
                  {e.difficulty}
                </Badge>
                <div style={{ flex: 1 }} />
                <Badge variant={e.sessionType === 'terminal' ? 'steel' : 'default'}>
                  {e.sessionType === 'terminal' ? 'Terminal' : 'Written'}
                </Badge>
              </div>
              <h3 className="t-h3" style={{ marginBottom: 8 }}>{e.name}</h3>
              <p className="t-small" style={{
                color: 'var(--body)', lineHeight: 1.55, marginBottom: 18, flex: 1,
              }}>
                {e.description}
              </p>
              <div className="row between center">
                <span className="t-small mono" style={{ fontSize: 11 }}>
                  {e.objectives.length} objectives
                </span>
                <Button variant="primary" size="sm" icon="zap"
                  loading={isLaunching} onClick={() => onLaunch(e)}>
                  Launch
                </Button>
              </div>
            </div>
          )

          if (!e.isAvailable) {
            return (
              <Locked key={e.id} tip="This environment is being prepared">
                {card}
              </Locked>
            )
          }
          return <div key={e.id}>{card}</div>
        })}
      </div>
    </div>
  )
}

/* ── Terminal Session ── */
function TerminalSession({
  env,
  session,
  onEnd,
  onAbandon,
}: {
  env: LabEnvironment
  session: LabSession
  onEnd: () => void
  onAbandon: () => void
}) {
  const [input, setInput] = useState('')
  const [panelOpen, setPanelOpen] = useState(false)
  const [localCmds, setLocalCmds] = useState<LabCommand[]>(session.commands)
  const [hintsShown, setHintsShown] = useState(session.hintsUsed)
  const bodyRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const recordCmd = useRecordCommandMutation(session.id)
  const revealHint = useRevealHintMutation(session.id)
  const endSession = useEndSessionMutation(session.id)

  useEffect(() => {
    if (bodyRef.current) {
      bodyRef.current.scrollTop = bodyRef.current.scrollHeight
    }
  }, [localCmds])

  const runCmd = () => {
    const cmd = input.trim()
    if (!cmd) return
    const newCmd: LabCommand = {
      input: cmd, seqNum: localCmds.length + 1,
      at: new Date().toISOString(),
    }
    setLocalCmds((prev) => [...prev, newCmd])
    setInput('')
    recordCmd.mutate(cmd)
    inputRef.current?.focus()
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') runCmd()
  }

  const handleEndSession = () => {
    endSession.mutate(undefined, { onSuccess: onEnd })
  }

  const handleRevealHint = (index: number) => {
    if (index === hintsShown) {
      revealHint.mutate()
      setHintsShown((n) => n + 1)
    }
  }

  return (
    <div className="lab-session fl-fade">
      <div className="lab-bar">
        <div className="row center gap-3">
          <Badge variant="ember">{TOPIC_LABEL[env.topic] ?? env.topic}</Badge>
          <h3 className="t-h3">{env.name}</h3>
          <Badge variant={DIFFICULTY_VARIANT[env.difficulty] ?? 'muted'}>{env.difficulty}</Badge>
        </div>
        <div className="row center gap-3">
          <span className="t-small mono" style={{ fontSize: 12 }}>
            Hints: {hintsShown}/{env.hintCount}
          </span>
          <Button variant="ghost" size="sm" icon="eye"
            onClick={() => setPanelOpen((o) => !o)}>
            Hints
          </Button>
          <Button variant="secondary" size="sm" icon="check"
            loading={endSession.isPending} onClick={handleEndSession}>
            End Session
          </Button>
        </div>
      </div>

      <div className="lab-session-body">
        <div className="lab-term">
          <div className="fl-term-head" style={{ borderRadius: 0 }}>
            <div className="row center gap-3">
              <div className="dots"><i /><i /><i /></div>
              <span className="fl-term-title">
                root@{env.slug}: /
              </span>
            </div>
            <span className="t-small mono" style={{ fontSize: 11 }}>
              Phase 1 session
            </span>
          </div>
          <div className="lab-term-body" ref={bodyRef} onClick={() => inputRef.current?.focus()}>
            <div className="cm"># {env.description}</div>
            <div className="cm"># Type your diagnostic commands below.</div>
            <div style={{ marginBottom: 8 }} />
            {localCmds.map((cmd) => (
              <div key={cmd.seqNum}>
                <span className="pr">root@{env.slug}:/# </span>{cmd.input}
              </div>
            ))}
            <div className="lab-input-row">
              <span className="pr">root@{env.slug}:/# </span>
              <input
                ref={inputRef}
                autoFocus
                className="lab-input"
                value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={handleKeyDown}
                spellCheck={false}
              />
            </div>
          </div>
        </div>
      </div>

      {/* Collapsible panel */}
      <button className="ex-tab" onClick={() => setPanelOpen((o) => !o)}>
        <span>Hints &amp; Objectives</span>
      </button>
      <div className={'ex-panel' + (panelOpen ? ' open' : '')}>
        <h3 className="t-h3" style={{ marginBottom: 14 }}>Objectives</h3>
        <div className="col gap-2" style={{ marginBottom: 22 }}>
          {env.objectives.map((o) => (
            <div key={o.id} className="lab-obj">
              <span className="lab-obj-box" />
              <span className="t-body" style={{ fontSize: 13.5, color: 'var(--body)' }}>
                {o.text}
              </span>
            </div>
          ))}
        </div>

        <div className="fl-divider" style={{ marginBottom: 16 }} />

        <h3 className="t-h3" style={{ marginBottom: 4 }}>Hints</h3>
        {env.hintCount > 0 && (
          <div className="t-small" style={{ color: 'var(--warning)', marginBottom: 14 }}>
            Using hints reduces your score.
          </div>
        )}
        {env.hintCount === 0 && (
          <p className="t-small">No hints available for this environment.</p>
        )}

        {Array.from({ length: env.hintCount }).map((_, i) => {
          const revealed = i < hintsShown
          return (
            <div key={i} className="lab-hint" style={{ marginBottom: 8 }}>
              <button
                className="lab-hint-head"
                onClick={() => handleRevealHint(i)}
                disabled={i !== hintsShown && !revealed}
              >
                <span style={{
                  fontFamily: 'var(--font-ui)', fontWeight: 600,
                  color: revealed ? 'var(--heading)' : 'var(--muted)', fontSize: 13,
                }}>Hint {i + 1}</span>
                {!revealed && (
                  <span className="t-small">
                    {i === hintsShown ? 'Reveal →' : 'Locked'}
                  </span>
                )}
              </button>
              {revealed && (
                <div className="lab-hint-body t-small" style={{ color: 'var(--body)' }}>
                  Hint revealed — check your session history for guidance.
                </div>
              )}
            </div>
          )
        })}
      </div>

      <div className="lab-foot-bar">
        <Button variant="ghost" size="sm" icon="chevL" onClick={onAbandon}>
          Back to environments
        </Button>
        <Button variant="primary" icon="target"
          loading={endSession.isPending} onClick={handleEndSession}>
          Submit for Evaluation
        </Button>
      </div>

      <LabStyles />
    </div>
  )
}

/* ── Written Session ── */
function WrittenSession({
  env,
  session,
  onEnd,
  onAbandon,
}: {
  env: LabEnvironment
  session: LabSession
  onEnd: () => void
  onAbandon: () => void
}) {
  const [answer, setAnswer] = useState(session.writtenAnswer ?? '')
  const endSession = useEndSessionMutation(session.id)
  const saveWritten = useMutation({
    mutationFn: (a: string) => labApi.submitWritten(session.id, a),
  })

  const words = answer.trim() ? answer.trim().split(/\s+/).length : 0

  const handleEnd = () => {
    saveWritten.mutate(answer, {
      onSuccess: () => endSession.mutate(undefined, { onSuccess: onEnd }),
    })
  }

  return (
    <div className="lab-session fl-fade">
      <div className="lab-bar">
        <div className="row center gap-3">
          <Badge variant="ember">{TOPIC_LABEL[env.topic] ?? env.topic}</Badge>
          <h3 className="t-h3">{env.name}</h3>
          <Badge variant={DIFFICULTY_VARIANT[env.difficulty] ?? 'muted'}>{env.difficulty}</Badge>
        </div>
        <Button variant="secondary" size="sm" icon="chevL" onClick={onAbandon}>
          End Session
        </Button>
      </div>

      <div style={{
        flex: 1, padding: '28px 32px', overflowY: 'auto',
        maxWidth: 1200, width: '100%', margin: '0 auto',
      }}>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 340px', gap: 20, alignItems: 'start' }}>
          <div>
            <div className="fl-card" style={{ padding: 24, marginBottom: 16 }}>
              <div className="row center gap-2" style={{ marginBottom: 14 }}>
                <Badge variant="steel">JUDGMENT</Badge>
              </div>
              <p className="t-body" style={{ color: 'var(--body)', marginBottom: 18 }}>
                {env.description}
              </p>
            </div>
            <div className="fl-card" style={{ padding: 24 }}>
              <div className="t-label" style={{ marginBottom: 12 }}>Your Response</div>
              <textarea
                className="fl-textarea"
                rows={10}
                value={answer}
                onChange={(e) => setAnswer(e.target.value)}
                placeholder="State your recommendation, your reasoning, the risks, what you'd verify first, and your mitigation."
                style={{ fontFamily: 'var(--font-read)', fontSize: 15 }}
              />
              <div className="t-small mono" style={{ textAlign: 'right', marginTop: 8 }}>
                {words} words
              </div>
            </div>
          </div>

          <aside style={{ position: 'sticky', top: 20 }}>
            <div className="fl-card" style={{ padding: 20, marginBottom: 16 }}>
              <div className="t-label" style={{ marginBottom: 14 }}>Objectives</div>
              <div className="col gap-3">
                {env.objectives.map((o) => (
                  <div key={o.id} className="row gap-3" style={{ alignItems: 'flex-start' }}>
                    <span className="lab-obj-box" style={{ marginTop: 1 }} />
                    <span className="t-small" style={{ color: 'var(--body)', fontSize: 13 }}>
                      {o.text}
                    </span>
                  </div>
                ))}
              </div>
            </div>
            <Button variant="primary" block size="lg" icon="target"
              loading={endSession.isPending}
              disabled={words < 20}
              onClick={handleEnd}>
              Submit for Evaluation
            </Button>
            {words < 20 && (
              <p className="t-small" style={{ textAlign: 'center', marginTop: 8, color: 'var(--muted)' }}>
                Write at least a few sentences before submitting.
              </p>
            )}
          </aside>
        </div>
      </div>

      <LabStyles />
    </div>
  )
}

/* ── Feedback Screen ── */
function FeedbackScreen({
  feedback,
  onRetry,
  onBrowse,
}: {
  feedback: LabFeedback
  onRetry: () => void
  onBrowse: () => void
}) {
  return (
    <div className="fl-content fl-fade">
      {/* Score hero */}
      <div className="fl-card" style={{
        padding: '40px 36px', textAlign: 'center', marginBottom: 20,
        position: 'relative', overflow: 'hidden',
      }}>
        <div style={{
          position: 'absolute', top: -60, right: -40, width: 200, height: 200,
          background: 'radial-gradient(circle, var(--ember-glow), transparent 70%)',
          pointerEvents: 'none',
        }} />
        <div className="t-label" style={{ marginBottom: 16 }}>Session Complete</div>
        <ScoreNumber value={feedback.score} max={feedback.maxScore} size={96} />
        {feedback.hintsUsed > 0 && (
          <p className="t-small" style={{ marginTop: 12, color: 'var(--warning)' }}>
            {feedback.hintsUsed} hint{feedback.hintsUsed > 1 ? 's' : ''} used
          </p>
        )}
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 20 }}>
        {/* What was good */}
        <div className="fl-card" style={{ padding: 22 }}>
          <h3 className="t-h3" style={{ marginBottom: 14, color: 'var(--pass)' }}>
            What worked
          </h3>
          <ul style={{ margin: 0, paddingLeft: 18 }}>
            {(feedback.whatWasGood ?? []).map((item, i) => (
              <li key={i} className="t-body" style={{ marginBottom: 8 }}>{item}</li>
            ))}
          </ul>
        </div>

        {/* What was missing */}
        <div className="fl-card" style={{ padding: 22 }}>
          <h3 className="t-h3" style={{ marginBottom: 14, color: 'var(--warning)' }}>
            What was missing
          </h3>
          <ul style={{ margin: 0, paddingLeft: 18 }}>
            {(feedback.whatWasMissing ?? []).map((item, i) => (
              <li key={i} className="t-body" style={{ marginBottom: 8 }}>{item}</li>
            ))}
          </ul>
        </div>
      </div>

      {/* Ideal approach */}
      {feedback.idealApproach && (
        <div className="fl-callout fl-callout--practice" style={{ marginBottom: 16 }}>
          <div className="co-label"><Icon name="zap" size={13} />Ideal approach</div>
          <div className="co-body">{feedback.idealApproach}</div>
        </div>
      )}

      {/* Key commands */}
      {feedback.keyCommands?.length > 0 && (
        <div className="fl-card" style={{ padding: 22, marginBottom: 16 }}>
          <h3 className="t-h3" style={{ marginBottom: 14 }}>Commands you should have used</h3>
          <div className="fl-terminal">
            <div className="fl-term-head">
              <div className="row center gap-3"><div className="dots"><i/><i/><i/></div></div>
            </div>
            <div className="fl-term-body">
              {feedback.keyCommands.map((cmd, i) => (
                <div key={i}>
                  <span className="pr">$ </span>{cmd}
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Concepts to review */}
      {feedback.conceptsToReview?.length > 0 && (
        <div className="fl-card" style={{ padding: 22, marginBottom: 20 }}>
          <h3 className="t-h3" style={{ marginBottom: 14 }}>Concepts to review</h3>
          <div className="col gap-3">
            {feedback.conceptsToReview.map((c, i) => (
              <div key={i}>
                <div style={{ fontFamily: 'var(--font-ui)', fontWeight: 600, color: 'var(--heading)', marginBottom: 4 }}>
                  {c.concept}
                </div>
                <div className="t-small" style={{ color: 'var(--body)' }}>{c.why}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="row gap-3">
        <Button variant="secondary" icon="refresh" onClick={onRetry}>Try Again</Button>
        <Button variant="ghost" icon="chevL" onClick={onBrowse}>All Environments</Button>
      </div>

      <LabStyles />
    </div>
  )
}

/* ── Scoped styles from design reference ── */
function LabStyles() {
  return (
    <style>{`
      .lab-session { display:flex; flex-direction:column; min-height:100vh; }
      .lab-bar { display:flex; align-items:center; justify-content:space-between; gap:16px; padding:16px 32px; border-bottom:1px solid var(--border); background:var(--base); }
      .lab-session-body { flex:1; display:flex; min-height:0; padding:24px 32px; }
      .lab-term { flex:1; display:flex; flex-direction:column; background:#060810; border:1px solid var(--border); border-radius:var(--r-card); overflow:hidden; min-height:520px; }
      .lab-term-body { flex:1; overflow-y:auto; padding:16px 18px; font-family:var(--font-mono); font-size:14px; line-height:1.7; color:var(--body); cursor:text; }
      .lab-term-body .pr { color:var(--ember-400); user-select:none; }
      .lab-term-body .cm { color:var(--muted); }
      .lab-term-body .ok { color:var(--pass); }
      .lab-term-body .wn { color:var(--warning); }
      .lab-term-body .er { color:var(--fail); }
      .lab-input-row { display:flex; align-items:center; gap:8px; }
      .lab-input { flex:1; background:transparent; border:none; outline:none; color:var(--heading); font-family:var(--font-mono); font-size:14px; caret-color:var(--ember-400); }
      .lab-foot-bar { display:flex; align-items:center; justify-content:space-between; padding:12px 32px; border-top:1px solid var(--border); background:var(--base); }
      .ex-tab { position:fixed; right:0; top:50%; transform:translateY(-50%); writing-mode:vertical-rl; background:var(--float); border:1px solid var(--border); border-right:none; border-radius:6px 0 0 6px; color:var(--body); cursor:pointer; padding:16px 8px; font-family:var(--font-ui); font-size:12px; font-weight:600; letter-spacing:0.06em; z-index:55; transition:color 150ms var(--ease); }
      .ex-tab:hover { color:var(--heading); }
      .ex-panel { position:fixed; right:0; top:0; bottom:0; width:300px; background:var(--base); border-left:1px solid var(--border); padding:24px 20px; transform:translateX(100%); transition:transform 300ms var(--ease); z-index:54; overflow-y:auto; }
      .ex-panel.open { transform:none; }
      .lab-obj { display:flex; align-items:flex-start; gap:10px; width:100%; text-align:left; background:transparent; border:none; cursor:default; padding:0; }
      .lab-obj-box { width:16px; height:16px; border:1.5px solid var(--border-2); border-radius:4px; flex-shrink:0; display:inline-flex; align-items:center; justify-content:center; }
      .lab-obj-box.on { background:var(--pass); border-color:var(--pass); }
      .lab-hint { border:1px solid var(--border); border-radius:6px; background:var(--elevated); overflow:hidden; margin-bottom:8px; }
      .lab-hint-head { width:100%; display:flex; align-items:center; justify-content:space-between; padding:11px 14px; background:transparent; border:none; cursor:pointer; }
      .lab-hint-head[disabled] { cursor:not-allowed; }
      .lab-hint-body { padding:0 14px 12px; line-height:1.5; }
    `}</style>
  )
}

/* ── Main LabScreen ── */
export function LabScreen() {
  const [labState, setLabState] = useState<LabState>('browser')
  const [activeSession, setActiveSession] = useState<LabSession | null>(null)
  const [activeEnv, setActiveEnv] = useState<LabEnvironment | null>(null)
  const [feedback, setFeedback] = useState<LabFeedback | null>(null)

  const { data: envs, isLoading } = useLabEnvironmentsQuery()
  const startMutation = useStartSessionMutation()
  const endMutation = useEndSessionMutation(activeSession?.id ?? '')

  const handleLaunch = (env: LabEnvironment) => {
    startMutation.mutate(env.id, {
      onSuccess: (res) => {
        setActiveSession(res.session)
        setActiveEnv(res.environment)
        setLabState('session')
      },
    })
  }

  const handleEndSession = () => {
    if (!activeSession) return
    endMutation.mutate(undefined, {
      onSuccess: (fb) => {
        setFeedback(fb)
        setLabState('feedback')
      },
    })
  }

  const handleAbandon = () => {
    setLabState('browser')
    setActiveSession(null)
    setActiveEnv(null)
  }

  const handleRetry = () => {
    if (activeEnv) handleLaunch(activeEnv)
    else setLabState('browser')
  }

  if (isLoading) {
    return (
      <div className="fl-content fl-fade" style={{
        display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 400,
      }}>
        <div className="fl-spinner" style={{ width: 24, height: 24 }} />
      </div>
    )
  }

  if (labState === 'browser') {
    return (
      <EnvironmentBrowser
        envs={envs ?? []}
        onLaunch={handleLaunch}
        isLaunching={startMutation.isPending}
      />
    )
  }

  if (labState === 'session' && activeSession && activeEnv) {
    if (activeEnv.sessionType === 'written') {
      return (
        <WrittenSession
          env={activeEnv}
          session={activeSession}
          onEnd={handleEndSession}
          onAbandon={handleAbandon}
        />
      )
    }
    return (
      <TerminalSession
        env={activeEnv}
        session={activeSession}
        onEnd={handleEndSession}
        onAbandon={handleAbandon}
      />
    )
  }

  if (labState === 'feedback' && feedback) {
    return (
      <FeedbackScreen
        feedback={feedback}
        onRetry={handleRetry}
        onBrowse={() => setLabState('browser')}
      />
    )
  }

  return null
}
