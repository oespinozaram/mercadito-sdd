import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, get, post } from '../../api/client'
import type { Me } from '../../api/types'

/** Sesión actual (null si no hay). Se refresca cada 30 s o tras cada mutación propia. */
export function useSession() {
  const q = useQuery({
    queryKey: ['me'],
    queryFn: async () => {
      try {
        return await get<Me>('/auth/me')
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return null
        throw e
      }
    },
    staleTime: 30_000,
    retry: false,
  })
  return { me: q.data ?? null, loading: q.isLoading }
}

export function useLogout() {
  const qc = useQueryClient()
  return async () => {
    await post('/auth/logout')
    qc.clear()
    qc.setQueryData(['me'], null)
  }
}
