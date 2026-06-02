import { api } from '@/core/api/client'
import type {
  TrackSummary, TrackDetail, LessonDetail,
  WeekDetail, CheckpointResult
} from './types'

export const tracksApi = {
  listTracks: () =>
    api.get<TrackSummary[]>('/api/v1/tracks'),

  getTrack: (id: string) =>
    api.get<TrackDetail>(`/api/v1/tracks/${id}`),

  enrollInTrack: (id: string) =>
    api.post<{ id: string }>(`/api/v1/tracks/${id}/enroll`, {}),

  getCurrentWeek: (trackId: string) =>
    api.get<WeekDetail>(`/api/v1/tracks/${trackId}/current-week`),

  getLesson: (id: string) =>
    api.get<LessonDetail>(`/api/v1/lessons/${id}`),

  completeLesson: (id: string) =>
    api.post<{ status: string }>(`/api/v1/lessons/${id}/complete`, {}),

  answerCheckpoint: (lessonId: string, checkpointId: string, answer: string) =>
    api.post<CheckpointResult>(
      `/api/v1/lessons/${lessonId}/checkpoints/${checkpointId}/answer`,
      { answer }
    ),
}
