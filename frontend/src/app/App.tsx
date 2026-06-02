import React, { useEffect, useState } from 'react'
import { QueryClientProvider } from '@tanstack/react-query'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { queryClient } from '@/core/api/queryClient'
import { GlobalErrorBoundary } from '@/app/error/GlobalErrorBoundary'
import { useAuthStore } from '@/core/stores/authStore'
import { PATHS } from '@/core/routing/paths'
import { getCurrentRoute } from '@/core/routing/navigation'
import { AuthScreen } from '@/features/auth/screens/AuthScreen'
import { AppShell } from '@/app/layouts/AppShell'
import { DashboardScreen } from '@/features/dashboard/screens/DashboardScreen'
import { TracksScreen } from '@/features/tracks/screens/TracksScreen'
import { WorkshopScreen } from '@/features/workshop/screens/WorkshopScreen'
import { LabScreen } from '@/features/lab/screens/LabScreen'
import { SettingsScreen } from '@/features/settings/screens/SettingsScreen'

function PlaceholderScreen({ name }: { name: string }) {
  return (
    <div style={{ padding: '2rem', textAlign: 'center' as const }}>
      <h1 style={{ color: 'var(--heading)' }}>{name}</h1>
    </div>
  )
}

function AppRouter() {
  const [currentRoute, setCurrentRoute] = useState(getCurrentRoute())

  useEffect(() => {
    const onHashChange = () => setCurrentRoute(getCurrentRoute())
    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  switch (currentRoute) {
    case PATHS.HOME:
      return <DashboardScreen />
    case PATHS.TRACKS:
      return <TracksScreen />
    case PATHS.WORKSHOP:
      return <WorkshopScreen />
    case PATHS.KNOWLEDGE_MAP:
      return <PlaceholderScreen name="Knowledge Map" />
    case PATHS.EXAM:
      return <PlaceholderScreen name="Exam Room" />
    case PATHS.LAB:
      return <LabScreen />
    case PATHS.REVIEW_QUEUE:
      return <PlaceholderScreen name="Review Queue" />
    case PATHS.DOMAIN_BUILDER:
      return <PlaceholderScreen name="Domain Builder" />
    case PATHS.SETTINGS:
      return <SettingsScreen />
    default:
      return <PlaceholderScreen name="Not Found" />
  }
}

function Router() {
  const { status } = useAuthStore()
  const [currentRoute, setCurrentRoute] = useState(getCurrentRoute())

  useEffect(() => {
    const onHashChange = () => setCurrentRoute(getCurrentRoute())
    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  if (status === 'loading') return <div className="fl-loading" />
  if (status === 'unauthenticated') return <AuthScreen />
  if (status === 'onboarding') return <PlaceholderScreen name="Onboarding" />

  if (currentRoute === PATHS.AUTH || currentRoute === PATHS.ONBOARDING) {
    return currentRoute === PATHS.AUTH ? <AuthScreen /> : <PlaceholderScreen name="Onboarding" />
  }

  return (
    <AppShell>
      <AppRouter />
    </AppShell>
  )
}

function Bootstrapper({ children }: { children: React.ReactNode }) {
  const { setStatus, setUser } = useAuthStore()

  useEffect(() => {
    fetch('/api/v1/auth/me', { credentials: 'include' })
      .then((res) => {
        if (!res.ok) throw new Error('unauthenticated')
        return res.json()
      })
      .then((user) => {
        setUser(user)
      })
      .catch(() => {
        setStatus('unauthenticated')
      })
  }, [setStatus, setUser])

  return <>{children}</>
}

export function App() {
  return (
    <GlobalErrorBoundary>
      <QueryClientProvider client={queryClient}>
        <Bootstrapper>
          <Router />
        </Bootstrapper>
        <ReactQueryDevtools initialIsOpen={false} />
      </QueryClientProvider>
    </GlobalErrorBoundary>
  )
}
