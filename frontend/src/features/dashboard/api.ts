import { api } from '@/core/api/client'

export interface DashboardSummary {
  dayNumber: number
  trackName?: string
  weekNumber?: number
  weekTitle?: string
  lessonsThisWeek: number
  lessonsComplete: number
  skillsSolid: number
  skillsShaky: number
  skillsBlind: number
  skillsTotal: number
  interviewReady: number
  reviewQueueSize: number
  hasProvider: boolean
  isFirstDay: boolean
}

export const dashboardApi = {
  getSummary: () => api.get<DashboardSummary>('/api/v1/dashboard'),
}
