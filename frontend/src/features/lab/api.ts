import { api } from '@/core/api/client'
import type { LabEnvironment, LabSession, LabFeedback, StartSessionResponse } from './types'

export const labApi = {
  listEnvironments: () =>
    api.get<LabEnvironment[]>('/api/v1/labs'),

  startSession: (envId: string) =>
    api.post<StartSessionResponse>(`/api/v1/labs/${envId}/start`, {}),

  getSession: (sessionId: string) =>
    api.get<LabSession>(`/api/v1/lab-sessions/${sessionId}`),

  recordCommand: (sessionId: string, input: string) =>
    api.post<{ status: string }>(`/api/v1/lab-sessions/${sessionId}/commands`, { input }),

  revealHint: (sessionId: string) =>
    api.post<{ status: string }>(`/api/v1/lab-sessions/${sessionId}/hints`, {}),

  submitWritten: (sessionId: string, answer: string) =>
    api.post<{ status: string }>(`/api/v1/lab-sessions/${sessionId}/written`, { answer }),

  endSession: (sessionId: string) =>
    api.post<LabFeedback>(`/api/v1/lab-sessions/${sessionId}/end`, {}),
}

