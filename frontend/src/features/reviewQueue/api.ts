import { api } from '@/core/api/client'
import type { ReviewItem } from './types'

export const reviewApi = {
  listDue: () =>
    api.get<ReviewItem[]>('/api/v1/reviews/due'),

  resolve: (id: string) =>
    api.post<{ status: string }>(`/api/v1/reviews/${id}/resolve`, {}),

  snooze: (id: string) =>
    api.post<{ status: string }>(`/api/v1/reviews/${id}/snooze`, {}),
}
