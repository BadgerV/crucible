import { useUIStore } from '@/core/stores/uiStore'

const VARIANT_CONFIG: Record<string, { icon: string; border: string }> = {
  success: { icon: '✓', border: 'var(--pass)' },
  error:   { icon: '✕', border: 'var(--fail)' },
  info:    { icon: '→', border: 'var(--ember-500)' },
  warning: { icon: '!', border: 'var(--warning)' },
}

export function ToastHost() {
  const toasts = useUIStore((s) => s.toasts)
  const removeToast = useUIStore((s) => s.removeToast)

  if (toasts.length === 0) return null

  return (
    <div style={{
      position: 'fixed', bottom: 24, right: 24, zIndex: 9999,
      display: 'flex', flexDirection: 'column', gap: 8, maxWidth: 380,
    }}>
      {toasts.map((toast) => {
        const cfg = VARIANT_CONFIG[toast.variant ?? 'info'] ?? VARIANT_CONFIG.info
        return (
          <div
            key={toast.id}
            className="fl-fade"
            style={{
              background: 'var(--elevated)', border: '1px solid var(--border)',
              borderLeft: `3px solid ${cfg.border}`, borderRadius: 8,
              padding: '12px 14px', display: 'flex', alignItems: 'center',
              gap: 10, boxShadow: '0 4px 20px rgba(0,0,0,0.25)',
              animation: 'fl-fade 220ms ease',
            }}
          >
            <span style={{
              width: 20, height: 20, borderRadius: '50%', flexShrink: 0,
              display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
              fontSize: 11, fontWeight: 700, background: cfg.border, color: '#fff',
            }}>
              {cfg.icon}
            </span>
            <span style={{ flex: 1, fontSize: 13, lineHeight: 1.4, color: 'var(--body)' }}>
              {toast.message}
            </span>
            <button
              onClick={() => removeToast(toast.id)}
              style={{
                background: 'none', border: 'none', cursor: 'pointer',
                color: 'var(--muted)', fontSize: 16, lineHeight: 1, padding: 2,
              }}
              aria-label="Dismiss"
            >
              ✕
            </button>
          </div>
        )
      })}
    </div>
  )
}
