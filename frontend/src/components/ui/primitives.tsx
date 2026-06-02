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
