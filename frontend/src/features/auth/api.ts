import { api } from '@/core/api/client'
import type { AuthUser, LoginRequest, SignupRequest } from './types'

export const authApi = {
  me: () => api.get<AuthUser>('/api/v1/auth/me'),

  signup: (data: SignupRequest) =>
    api.post<AuthUser>('/api/v1/auth/signup', data),

  login: (data: LoginRequest) =>
    api.post<AuthUser>('/api/v1/auth/login', data),

  logout: () => api.post<{ status: string }>('/api/v1/auth/logout'),

  completeOnboarding: () =>
    api.post<{ status: string }>('/api/v1/auth/onboarding/complete'),
}
