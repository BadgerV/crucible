import { create } from 'zustand'

export type AuthStatus = 'loading' | 'unauthenticated' | 'onboarding' | 'authenticated'

export interface AuthUser {
  id: string
  email: string
  name: string
  onboardingComplete?: boolean
}

interface AuthState {
  status: AuthStatus
  user: AuthUser | null
  setStatus: (status: AuthStatus) => void
  setUser: (user: AuthUser | null) => void
  logout: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  status: 'loading',
  user: null,
  setStatus: (status) => set({ status }),
  setUser: (user) => set({ user, status: user ? 'authenticated' : 'unauthenticated' }),
  logout: () => set({ user: null, status: 'unauthenticated' }),
}))
