import { useState, useEffect, useRef } from 'react'
import { Button, Badge, PageHead, Callout } from '@/components/ui'

const EXAMPLE_PRESETS = [
  { name: 'AWS Networking', prompt: 'VPC design, subnets, route tables, NAT gateways, VPN connections, and Transit Gateway architecture.' },
  { name: 'Database Administration', prompt: 'PostgreSQL administration: backup, restore, replication, indexing strategies, vacuum, and performance tuning.' },
  { name: 'Incident Response', prompt: 'Incident response process: detection, triage, containment, root cause analysis, blameless postmortems, and runbooks.' },
]

const CHECKLIST = [
  'Analyzing your request…',
  'Building skill hierarchy…',
  'Defining depth levels…',
  'Generating lab scenarios…',
]

type Phase = 'input' | 'generating' | 'done'

export function DomainBuilderScreen() {
  const [phase, setPhase] = useState<Phase>('input')
  const [prompt, setPrompt] = useState('')
  const [levels, setLevels] = useState(4)
  const [checkIdx, setCheckIdx] = useState(0)
  const timers = useRef<ReturnType<typeof setTimeout>[]>([])

  useEffect(() => {
    return () => timers.current.forEach(clearTimeout)
  }, [])

  const handleGenerate = () => {
    if (!prompt.trim()) return
    setPhase('generating')
    setCheckIdx(0)
    for (let i = 0; i < CHECKLIST.length; i++) {
      timers.current.push(setTimeout(() => setCheckIdx(i + 1), 850 * (i + 1)))
    }
    timers.current.push(setTimeout(() => setPhase('done'), 850 * CHECKLIST.length + 400))
  }

  const handleReset = () => {
    timers.current.forEach(clearTimeout)
    timers.current = []
    setPhase('input')
    setCheckIdx(0)
  }

  return (
    <div className="fl-content fl-fade">
      <PageHead
        eyebrow="Curriculum Authoring"
        title="Domain Builder"
        sub="Describe a skill domain and generate a structured competency map with depth levels and lab scenarios."
      />

      {phase === 'input' && (
        <>
          <Callout kind="info" label="How it works">
            Write a description of the domain you want to build. The AI will generate a competency map
            with skill categories, depth levels, and lab environments. You can then review and approve
            the result.
          </Callout>

          {/* Presets */}
          <div style={{ display: 'flex', gap: 8, marginTop: 20, marginBottom: 16 }}>
            {EXAMPLE_PRESETS.map((p) => (
              <button
                key={p.name}
                onClick={() => {
                  setPrompt(p.prompt)
                  // Scroll the textarea into view
                  document.getElementById('domain-textarea')?.focus()
                }}
                style={{
                  padding: '8px 14px', borderRadius: 8, border: '1px solid var(--border)',
                  background: 'var(--elevated)', cursor: 'pointer',
                  fontFamily: 'var(--font-ui)', fontSize: 12, color: 'var(--body)',
                  transition: 'all 120ms ease',
                }}
              >
                {p.name}
              </button>
            ))}
          </div>

          {/* Textarea */}
          <div style={{ position: 'relative' }}>
            <textarea
              id="domain-textarea"
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              placeholder="Describe the domain and its skills, concepts, tools, and practices…"
              rows={8}
              style={{
                width: '100%', padding: 16, borderRadius: 8,
                border: '1px solid var(--border)', background: 'var(--elevated)',
                color: 'var(--body)', fontFamily: 'var(--font-ui)', fontSize: 13,
                lineHeight: 1.6, resize: 'vertical',
              }}
            />
            <span style={{
              position: 'absolute', bottom: 12, right: 14,
              fontSize: 11, color: 'var(--muted)', fontFamily: 'var(--font-mono)',
            }}>
              {prompt.length} words
            </span>
          </div>

          {/* Level selector */}
          <div className="row center gap-3" style={{ marginTop: 16, marginBottom: 24 }}>
            <span className="t-label" style={{ marginBottom: 0 }}>Depth levels:</span>
            {[2, 3, 4, 5].map((n) => (
              <button
                key={n}
                onClick={() => setLevels(n)}
                style={{
                  padding: '6px 16px', borderRadius: 6,
                  border: '1px solid var(--border)',
                  background: levels === n ? 'var(--ember-500)' : 'var(--elevated)',
                  color: levels === n ? '#1a0e02' : 'var(--body)',
                  fontFamily: 'var(--font-ui)', fontSize: 13, fontWeight: 500,
                  cursor: 'pointer',
                }}
              >
                {n} levels
              </button>
            ))}
          </div>

          <div className="row gap-3">
            <Button variant="primary" onClick={handleGenerate} disabled={!prompt.trim()}>
              Generate Map
            </Button>
          </div>
        </>
      )}

      {phase === 'generating' && (
        <div style={{
          display: 'flex', flexDirection: 'column', alignItems: 'center',
          justifyContent: 'center', padding: '80px 0', gap: 32,
        }}>
          <div className="fl-spinner" style={{ width: 32, height: 32 }} />
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14, maxWidth: 380 }}>
            {CHECKLIST.map((item, i) => (
              <div key={i} className="row center gap-3" style={{
                opacity: i < checkIdx ? 1 : i === checkIdx ? 0.7 : 0.3,
                transition: 'opacity 300ms ease',
              }}>
                <span style={{
                  width: 18, height: 18, borderRadius: '50%', flexShrink: 0,
                  display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 10, fontWeight: 700,
                  background: i < checkIdx ? 'var(--pass)' : 'var(--float)',
                  color: i < checkIdx ? '#fff' : 'var(--muted)',
                }}>
                  {i < checkIdx ? '✓' : '○'}
                </span>
                <span style={{
                  fontFamily: 'var(--font-ui)', fontSize: 14,
                  color: i <= checkIdx ? 'var(--heading)' : 'var(--muted)',
                }}>
                  {item}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}

      {phase === 'done' && (
        <div className="fl-fade">
          <div className="fl-card" style={{
            padding: 32, borderLeft: '3px solid var(--pass)', marginBottom: 24,
          }}>
            <div className="row center gap-3" style={{ marginBottom: 16 }}>
              <Badge variant="pass">Map generated</Badge>
              <Badge variant="default">{levels} depth levels</Badge>
            </div>
            <h2 className="t-h2" style={{ marginBottom: 8 }}>{prompt.split(',').slice(0, 1)}</h2>
            <p className="t-body" style={{ color: 'var(--muted)', lineHeight: 1.5 }}>
              {prompt.length > 120 ? prompt.slice(0, 120) + '…' : prompt}
            </p>
          </div>

          {/* Diagram placeholder */}
          <div className="fl-card" style={{
            padding: '48px 24px', marginBottom: 24,
            display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 12,
          }}>
            <div className="fl-diagram" style={{
              width: '100%', maxWidth: 400, height: 200, borderRadius: 8,
              background: 'var(--float)', display: 'flex', alignItems: 'center',
              justifyContent: 'center', border: '1px dashed var(--border-2)',
            }}>
              <span style={{ color: 'var(--muted)', fontSize: 13 }}>
                Map diagram preview
              </span>
            </div>
            <span className="t-small" style={{ color: 'var(--muted)' }}>
              {levels} domains · {levels * 3} categories · {levels * 3 * 4} skills
            </span>
          </div>

          <div className="row gap-3">
            <Button variant="primary" icon="check">Approve Map</Button>
            <Button variant="secondary" onClick={handleReset}>Regenerate</Button>
            <Button variant="ghost" onClick={handleReset}>Cancel</Button>
          </div>
        </div>
      )}
    </div>
  )
}
