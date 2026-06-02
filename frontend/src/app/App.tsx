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
import { KnowledgeMapScreen } from '@/features/knowledgeMap/screens/KnowledgeMapScreen'
import { SkillDetailScreen } from '@/features/knowledgeMap/screens/SkillDetailScreen'
import { LabScreen } from '@/features/lab/screens/LabScreen'
import { ReviewQueueScreen } from '@/features/reviewQueue/screens/ReviewQueueScreen'
import { SettingsScreen } from '@/features/settings/screens/SettingsScreen'
import { TracksScreen } from '@/features/tracks/screens/TracksScreen'
import { WorkshopScreen } from '@/features/workshop/screens/WorkshopScreen'
import { OnboardingScreen } from '@/features/auth/screens/OnboardingScreen'
import { DomainBuilderScreen } from '@/features/domainBuilder/screens/DomainBuilderScreen'
import { ExamHubScreen } from '@/features/exam/screens/ExamHubScreen'
import { TrackCompleteScreen } from '@/features/tracks/screens/TrackCompleteScreen'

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

  const renderScreen = () => {
    // Handle skill detail route: /knowledge/skills/:id
    if (currentRoute.startsWith('/knowledge/skills/')) {
      const skillId = currentRoute.replace('/knowledge/skills/', '')
      return <SkillDetailScreen skillId={skillId} />
    }

    // Handle track complete route: /tracks/:id/complete
    if (currentRoute.startsWith('/tracks/') && currentRoute.endsWith('/complete')) {
      return <TrackCompleteScreen />
    }

    switch (currentRoute) {
      case PATHS.HOME:           return <DashboardScreen />
      case PATHS.TRACKS:         return <TracksScreen />
      case PATHS.WORKSHOP:       return <WorkshopScreen />
      case PATHS.SETTINGS:       return <SettingsScreen />
      case PATHS.KNOWLEDGE_MAP:  return <KnowledgeMapScreen />
      case PATHS.REVIEW_QUEUE:   return <ReviewQueueScreen />
      case PATHS.EXAM:           return <ExamHubScreen />
      case PATHS.LAB:            return <LabScreen />
      case PATHS.DOMAIN_BUILDER: return <DomainBuilderScreen />
      default:
        if (currentRoute.startsWith('/tracks/')) return <TracksScreen />
        return <PlaceholderScreen name="Not Found" />
    }
  }

  return <>{renderScreen()}</>
}

function Router() {
  const { status, user } = useAuthStore()
  const [currentRoute, setCurrentRoute] = useState(getCurrentRoute())

  useEffect(() => {
    const onHashChange = () => setCurrentRoute(getCurrentRoute())
    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  if (status === 'loading') return <div className="fl-loading" />
  if (status === 'unauthenticated') return <AuthScreen />

  // Show onboarding when user is authenticated but hasn't completed onboarding
  if (user && !user.onboardingComplete) {
    return <OnboardingScreen />
  }

  if (currentRoute === PATHS.AUTH) return <AuthScreen />
  if (currentRoute === PATHS.ONBOARDING) return <OnboardingScreen />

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
