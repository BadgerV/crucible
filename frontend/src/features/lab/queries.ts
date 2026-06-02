import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { labApi } from './api'
import { useUIStore } from '@/core/stores/uiStore'

const LAB_KEYS = {
  environments: ['labs', 'environments'] as const,
  session: (id: string) => ['labs', 'sessions', id] as const,
}

export function useLabEnvironmentsQuery() {
  return useQuery({
    queryKey: LAB_KEYS.environments,
    queryFn: labApi.listEnvironments,
    staleTime: 5 * 60 * 1000,
  })
}

export function useLabSessionQuery(sessionId: string | null) {
  return useQuery({
    queryKey: LAB_KEYS.session(sessionId ?? ''),
    queryFn: () => labApi.getSession(sessionId!),
    enabled: !!sessionId,
    refetchInterval: false,
  })
}

export function useStartSessionMutation() {
  const addToast = useUIStore((s) => s.addToast)
  return useMutation({
    mutationFn: (envId: string) => labApi.startSession(envId),
    onError: (err: Error) => addToast(err.message || 'Could not start session', 'error'),
  })
}

export function useRecordCommandMutation(sessionId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: string) => labApi.recordCommand(sessionId, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: LAB_KEYS.session(sessionId) }),
  })
}

export function useRevealHintMutation(sessionId: string) {
  return useMutation({
    mutationFn: () => labApi.revealHint(sessionId),
  })
}

export function useEndSessionMutation(sessionId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => labApi.endSession(sessionId),
    onSuccess: () => qc.invalidateQueries({ queryKey: LAB_KEYS.session(sessionId) }),
  })
}

