import { api } from '@/core/api/client'
import type { ActiveMap, Skill } from './types'

export const knowledgeMapApi = {
  getActiveMap: () => api.get<ActiveMap>('/api/v1/maps/active'),

  getSkill: (id: string) => api.get<{ skill: Skill; state: Skill['state'] }>(`/api/v1/skills/${id}`),
}
