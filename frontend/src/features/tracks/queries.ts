import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { tracksApi } from './api'
import { keys } from '@/core/api/queryKeys'
import { useUIStore } from '@/core/stores/uiStore'

export function useTracksQuery() {
  return useQuery({
    queryKey: keys.tracks.all(),
    queryFn: tracksApi.listTracks,
    staleTime: 5 * 60 * 1000,
  })
}

export function useTrackQuery(id: string | null) {
  return useQuery({
    queryKey: keys.tracks.detail(id ?? ''),
    queryFn: () => tracksApi.getTrack(id!),
    enabled: !!id,
    staleTime: 2 * 60 * 1000,
  })
}

export function useCurrentWeekQuery(trackId: string | null) {
  return useQuery({
    queryKey: [...keys.tracks.detail(trackId ?? ''), 'current-week'],
    queryFn: () => tracksApi.getCurrentWeek(trackId!),
    enabled: !!trackId,
  })
}

export function useLessonQuery(id: string | null) {
  return useQuery({
    queryKey: keys.tracks.lesson(id ?? ''),
    queryFn: () => tracksApi.getLesson(id!),
    enabled: !!id,
  })
}

export function useEnrollMutation() {
  const qc = useQueryClient()
  const addToast = useUIStore((s) => s.addToast)
  return useMutation({
    mutationFn: (trackId: string) => tracksApi.enrollInTrack(trackId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.tracks.all() })
      addToast({ message: 'Enrolled successfully', variant: 'success' })
    },
    onError: (err: Error) => {
      addToast({ message: err.message || 'Enrollment failed', variant: 'error' })
    },
  })
}

export function useCompleteLessonMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (lessonId: string) => tracksApi.completeLesson(lessonId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.tracks.all() })
    },
  })
}

export function useAnswerCheckpointMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ lessonId, checkpointId, answer }: {
      lessonId: string; checkpointId: string; answer: string
    }) => tracksApi.answerCheckpoint(lessonId, checkpointId, answer),
    onSuccess: (_, { lessonId }) => {
      qc.invalidateQueries({ queryKey: keys.tracks.lesson(lessonId) })
    },
  })
}
