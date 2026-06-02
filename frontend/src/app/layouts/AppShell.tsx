import { useAuthStore } from '@/core/stores/authStore'
import { navigate, getCurrentRoute } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { LogoMark } from '@/components/ui/Logo'
import { Icon } from '@/components/ui/Icon'
import { ToastHost } from '../components/ToastHost'
import { useState, useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { keys } from '@/core/api/queryKeys'
import { settingsApi } from '@/features/settings/api'

const NAV_ITEMS = [
  { path: PATHS.HOME, label: 'Dashboard', icon: 'layout-dashboard' },
  { path: PATHS.TRACKS, label: 'Tracks', icon: 'graduation-cap' },
  { path: PATHS.WORKSHOP, label: 'Workshop', icon: 'terminal' },
  { path: PATHS.KNOWLEDGE_MAP, label: 'Knowledge Map', icon: 'map' },
  { path: PATHS.EXAM, label: 'Exam Room', icon: 'clipboard-check' },
  { path: PATHS.LAB, label: 'Lab', icon: 'flask' },
  { path: PATHS.REVIEW_QUEUE, label: 'Review Queue', icon: 'list-checks' },
  { path: PATHS.DOMAIN_BUILDER, label: 'Domain Builder', icon: 'puzzle' },
  { path: PATHS.SETTINGS, label: 'Settings', icon: 'settings' },
]

export function AppShell({ children }: { children: React.ReactNode }) {
  const { user, logout } = useAuthStore()
  const [activeRoute, setActiveRoute] = useState(getCurrentRoute())

  const { data: providerKeys } = useQuery({
    queryKey: keys.settings.keys(),
    queryFn: settingsApi.listProviderKeys,
    staleTime: 5 * 60 * 1000,
  })

  const hasProvider = (providerKeys ?? []).length > 0

  useEffect(() => {
    const handler = () => setActiveRoute(getCurrentRoute())
    window.addEventListener('hashchange', handler)
    return () => window.removeEventListener('hashchange', handler)
  }, [])

  const isActive = (path: string) => {
    if (path === PATHS.HOME) return activeRoute === '/'
    return activeRoute.startsWith(path)
  }

  return (
    <div className="fl-app">
      {/* Sidebar */}
      <aside className="fl-sidebar">
        <div className="fl-side-top">
          <a href="#/" className="fl-logo" onClick={(e) => { e.preventDefault(); navigate('/') }}>
            <LogoMark />
          </a>

          <nav className="fl-nav">
            {NAV_ITEMS.map((item) => (
              <a
                key={item.path}
                href={`#${item.path}`}
                className={`fl-nav-item${isActive(item.path) ? ' active' : ''}`}
                onClick={(e) => { e.preventDefault(); navigate(item.path) }}
              >
                <Icon name={item.icon} size={18} />
                <span>{item.label}</span>
              </a>
            ))}
          </nav>
        </div>

        <div className="fl-side-bottom">
          {/* Provider status dot */}
          <div className="row center gap-2" style={{
            padding: '8px 12px', marginBottom: 8, borderRadius: 6,
            background: 'var(--float)',
          }}>
            <span className={`pv-dot ${hasProvider ? 'on' : 'off'}`} />
            <span className="t-small" style={{ color: 'var(--muted)', flex: 1 }}>
              {hasProvider ? 'AI provider connected' : 'No AI provider'}
            </span>
          </div>

          <div className="fl-user">
            <div className="fl-user-avatar">
              {user?.name?.charAt(0)?.toUpperCase() || '?'}
            </div>
            <div className="fl-user-info">
              <div className="fl-user-name">{user?.name || 'User'}</div>
              <div className="fl-user-email">{user?.email || ''}</div>
            </div>
            <button className="fl-btn fl-btn--ghost" onClick={logout} title="Sign out">
              <Icon name="log-out" size={16} />
            </button>
          </div>
        </div>
      </aside>

      {/* Main content */}
      <main className="fl-main">
        {children}
      </main>

      <ToastHost />
    </div>
  )
}
