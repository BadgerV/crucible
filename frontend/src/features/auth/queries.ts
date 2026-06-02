import { useMutation, useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/core/stores/authStore'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { queryClient } from '@/core/api/queryClient'
import { authApi } from './api'
import type { LoginRequest, SignupRequest } from './types'

export function useMe() {
  return useQuery({
    queryKey: ['auth', 'me'],
    queryFn: authApi.me,
    retry: false,
  })
}

export function useLogin() {
  const setUser = useAuthStore((s) => s.setUser)

  return useMutation({
    mutationFn: (data: LoginRequest) => authApi.login(data),
    onSuccess: (user) => {
      setUser(user)
      queryClient.invalidateQueries({ queryKey: ['auth', 'me'] })
      navigate(PATHS.HOME)
    },
  })
}

export function useSignup() {
  const setUser = useAuthStore((s) => s.setUser)

  return useMutation({
    mutationFn: (data: SignupRequest) => authApi.signup(data),
    onSuccess: (user) => {
      setUser(user)
      queryClient.invalidateQueries({ queryKey: ['auth', 'me'] })
      navigate(user.onboardingComplete ? PATHS.HOME : PATHS.ONBOARDING)
    },
  })
}

export function useLogout() {
  const logout = useAuthStore((s) => s.logout)

  return useMutation({
    mutationFn: () => authApi.logout(),
    onSuccess: () => {
      logout()
      queryClient.clear()
      navigate(PATHS.AUTH)
    },
  })
}
