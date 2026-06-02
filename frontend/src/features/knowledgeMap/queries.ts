import { useQuery } from '@tanstack/react-query'
import { keys } from '@/core/api/queryKeys'
import { knowledgeMapApi } from './api'

export function useActiveMapQuery() {
  return useQuery({
    queryKey: keys.maps.active(),
    queryFn: knowledgeMapApi.getActiveMap,
    staleTime: 2 * 60 * 1000, // 2 minutes
  })
}

export function useSkillQuery(id?: string) {
  return useQuery({
    queryKey: keys.maps.skill(id ?? ''),
    queryFn: () => knowledgeMapApi.getSkill(id!),
    enabled: !!id,
  })
}
