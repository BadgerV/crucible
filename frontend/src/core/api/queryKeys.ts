export const keys = {
  auth: {
    me: ['auth', 'me'] as const,
  },
  user: {
    settings: (id: string) => ['user', id, 'settings'] as const,
  },
  dashboard: {
    stats: ['dashboard', 'stats'] as const,
    summary: () => ['dashboard', 'summary'] as const,
  },
  settings: {
    keys: () => ['settings', 'provider-keys'] as const,
  },
  maps: {
    all: ['maps'] as const,
    active: () => ['maps', 'active'] as const,
    detail: (id: string) => ['maps', id] as const,
    skill: (id: string) => ['maps', 'skills', id] as const,
  },
  tracks: {
    all: () => ['tracks'] as const,
    detail: (id: string) => ['tracks', id] as const,
    lesson: (id: string) => ['tracks', 'lessons', id] as const,
  },
  lab: {
    sessions: ['lab', 'sessions'] as const,
    detail: (id: string) => ['lab', id] as const,
  },
  exam: {
    all: ['exam'] as const,
    result: (id: string) => ['exam', id] as const,
  },
  review: {
    queue: ['review', 'queue'] as const,
  },
  workshop: {
    all: ['workshop'] as const,
  },
  domainBuilder: {
    domains: ['domain-builder', 'domains'] as const,
  },
}
