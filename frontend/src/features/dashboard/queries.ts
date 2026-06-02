import { useQuery } from '@tanstack/react-query'
import { keys } from '@/core/api/queryKeys'
import { dashboardApi } from './api'

export function useDashboardQuery() {
  return useQuery({
    queryKey: keys.dashboard.summary(),
    queryFn: dashboardApi.getSummary,
    staleTime: 60 * 1000, // 1 minute
  })
}
