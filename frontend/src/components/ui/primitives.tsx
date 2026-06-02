import React from 'react'

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  size?: 'sm' | 'md' | 'lg'
  loading?: boolean
}

export function Button({
  variant = 'secondary',
  size = 'md',
  loading,
  disabled,
  children,
  className = '',
  ...props
}: ButtonProps) {
  const cls = [
    'cr-btn',
    `cr-btn--${variant}`,
    `cr-btn--${size}`,
    className,
  ].filter(Boolean).join(' ')
  return (
    <button className={cls} disabled={disabled || loading} {...props}>
      {loading && <span className="cr-spinner" />}
      {children}
    </button>
  )
}

interface BadgeProps {
  variant?: 'default' | 'success' | 'warning' | 'danger' | 'info'
  children?: React.ReactNode
  className?: string
}

export function Badge({ variant = 'default', children, className = '' }: BadgeProps) {
  const cls = [`cr-badge`, `cr-badge--${variant}`, className].filter(Boolean).join(' ')
  return <span className={cls}>{children}</span>
}

interface ProgressProps {
  value: number
  max?: number
  className?: string
}

export function Progress({ value, max = 100, className = '' }: ProgressProps) {
  const pct = Math.max(0, Math.min(100, (value / max) * 100))
  return (
    <div className={`cr-progress ${className}`}>
      <span className="cr-progress__bar" style={{ width: `${pct}%` }} />
    </div>
  )
}

// ─── ScoreNumber ───────────────────────────────────────────────────────────────

type ScoreTone = 'pass' | 'mid' | 'low' | 'ember'

function scoreTone(value: number, max: number): ScoreTone {
  const pct = value / max
  if (pct > 0.72) return 'pass'
  if (pct >= 0.48) return 'mid'
  return 'low'
}

interface ScoreNumberProps {
  value: number
  max: number
  size?: number
  tone?: ScoreTone
}

export function ScoreNumber({ value, max, size = 84, tone }: ScoreNumberProps) {
  const t = tone || scoreTone(value, max)
  return (
    <span className={`fl-score fl-score--${t}`} style={{ fontSize: size }}>
      {value}
      <span className="denom" style={{ fontSize: size * 0.42 }}>/{max}</span>
    </span>
  )
}

// ─── Terminal ──────────────────────────────────────────────────────────────────

interface TerminalProps {
  title?: string
  context?: boolean
  children?: React.ReactNode
  copy?: boolean
}

export function Terminal({
  title = 'context',
  context,
  children,
  copy = true,
}: TerminalProps) {
  const [copied, setCopied] = React.useState(false)
  const bodyRef = React.useRef<HTMLDivElement>(null)

  const doCopy = () => {
    const txt = bodyRef.current ? bodyRef.current.innerText : ''
    if (navigator.clipboard) navigator.clipboard.writeText(txt).catch(() => {})
    setCopied(true)
    setTimeout(() => setCopied(false), 1400)
  }

  return (
    <div className={'fl-terminal' + (context ? ' fl-terminal--context' : '')}>
      <div className="fl-term-head">
        <div className="row center gap-3">
          <div className="dots"><i /><i /><i /></div>
          {context
            ? <span className="fl-badge fl-badge--steel">Context</span>
            : <span className="fl-term-title">{title}</span>}
        </div>
        {copy && (
          <button className="fl-copy" onClick={doCopy}>
            {copied ? '✓ Copied' : 'Copy'}
          </button>
        )}
      </div>
      <div className="fl-term-body" ref={bodyRef}>
        {children}
      </div>
    </div>
  )
}

// ─── Callout ───────────────────────────────────────────────────────────────────

type CalloutKind = 'practice' | 'warning' | 'info'

interface CalloutProps {
  kind?: CalloutKind
  label?: string
  children?: React.ReactNode
}

export function Callout({ kind = 'practice', label, children }: CalloutProps) {
  const labels: Record<CalloutKind, string> = {
    practice: 'What This Means In Practice',
    warning: 'Watch out',
    info: 'Note',
  }
  return (
    <div className={`fl-callout fl-callout--${kind}`}>
      <div className="co-label">{label || labels[kind]}</div>
      <div className="co-body">{children}</div>
    </div>
  )
}

// ─── Locked ────────────────────────────────────────────────────────────────────

interface LockedProps {
  children?: React.ReactNode
  tip?: string
  badge?: boolean
}

export function Locked({
  children,
  tip = 'Coming in a future update',
  badge = true,
}: LockedProps) {
  return (
    <div className="fl-locked">
      <div className="fl-lock-icon">🔒</div>
      <div className="lock-inner">{children}</div>
      {badge && (
        <div className="fl-soon-overlay" style={{ pointerEvents: 'none' }}>
          <span className="fl-badge fl-badge--soon">Coming Soon</span>
        </div>
      )}
      <div className="fl-soon-tip">{tip}</div>
    </div>
  )
}

// ─── EmptyState ────────────────────────────────────────────────────────────────

interface EmptyStateProps {
  icon?: string
  title: string
  children?: React.ReactNode
  action?: React.ReactNode
}

export function EmptyState({ icon = 'flask', title, children, action }: EmptyStateProps) {
  return (
    <div className="fl-empty">
      <div className="em-icon">
        <span style={{ fontFamily: 'var(--font-mono)', fontSize: 20 }}>○</span>
      </div>
      <div className="em-title">{title}</div>
      {children && <div className="em-body">{children}</div>}
      {action && <div style={{ marginTop: 18 }}>{action}</div>}
    </div>
  )
}

// ─── PageHead ──────────────────────────────────────────────────────────────────

interface PageHeadProps {
  eyebrow?: string
  title: string
  sub?: string
  right?: React.ReactNode
}

export function PageHead({ eyebrow, title, sub, right }: PageHeadProps) {
  return (
    <div className="fl-topbar" style={{ marginBottom: 28, alignItems: 'flex-start' }}>
      <div>
        {eyebrow && (
          <div
            className="t-label"
            style={{ marginBottom: 8, color: 'var(--ember-500)' }}
          >
            {eyebrow}
          </div>
        )}
        <h1 className="t-h1">{title}</h1>
        {sub && (
          <p
            className="t-body"
            style={{ marginTop: 8, color: 'var(--muted)', maxWidth: 620 }}
          >
            {sub}
          </p>
        )}
      </div>
      {right && (
        <div className="row center gap-3" style={{ flexShrink: 0 }}>
          {right}
        </div>
      )}
    </div>
  )
}
