import { QueryClient } from '@tanstack/react-query'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 60 * 1000,
      retry: (failureCount, error) => {
        if (error instanceof Error && 'status' in error) {
          const apiErr = error as { status: number }
          if (apiErr.status === 401 || apiErr.status === 403) return false
        }
        return failureCount < 3
      },
    },
  },
})
