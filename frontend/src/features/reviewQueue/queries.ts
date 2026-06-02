import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { reviewApi } from './api'
import { useUIStore } from '@/core/stores/uiStore'

export const REVIEW_KEYS = {
  due: ['reviews', 'due'] as const,
}

export function useReviewQueueQuery() {
  return useQuery({
    queryKey: REVIEW_KEYS.due,
    queryFn: reviewApi.listDue,
    staleTime: 60 * 1000,
  })
}

export function useResolveReviewMutation() {
  const qc = useQueryClient()
  const addToast = useUIStore((s) => s.addToast)
  return useMutation({
    mutationFn: (id: string) => reviewApi.resolve(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: REVIEW_KEYS.due })
      addToast('Marked as reviewed', 'success')
    },
    onError: () => addToast('Could not resolve', 'error'),
  })
}

export function useSnoozeReviewMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => reviewApi.snooze(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: REVIEW_KEYS.due }),
  })
}
