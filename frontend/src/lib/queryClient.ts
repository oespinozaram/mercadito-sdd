import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { notifyRateLimited } from './rateLimit'

/**
 * Manejo global de errores (research.md §16): solo el límite general (TOO_MANY_REQUESTS) se
 * muestra en el aviso global. Los RATE_LIMITED de login, recuperación y registro los muestra
 * FormError, para no duplicar el mensaje.
 */
export function handleApiError(e: unknown) {
  if (e instanceof ApiError && e.code === 'TOO_MANY_REQUESTS') {
    notifyRateLimited(e.message, e.retryAfter ?? 60)
  }
}

/** No se reintenta un 429: reintentar en automático empeora el problema. */
export function shouldRetry(failureCount: number, e: unknown): boolean {
  if (e instanceof ApiError && e.status === 429) return false
  return failureCount < 3
}

export function createQueryClient() {
  return new QueryClient({
    queryCache: new QueryCache({ onError: handleApiError }),
    mutationCache: new MutationCache({ onError: handleApiError }),
    defaultOptions: {
      queries: { staleTime: 30_000, refetchOnWindowFocus: false, retry: shouldRetry },
    },
  })
}
