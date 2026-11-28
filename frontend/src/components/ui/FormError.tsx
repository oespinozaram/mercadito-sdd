import { ApiError } from '../../api/client'
import { formatWait } from '../../lib/format'

/** Mensaje general de un error de la API. Los límites de acciones sensibles muestran cuánto esperar. */
export function errorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) return 'Algo salió mal. Inténtalo de nuevo.'
  if (error.code === 'RATE_LIMITED' && error.retryAfter) {
    return `Demasiados intentos. Podrás intentarlo de nuevo ${formatWait(error.retryAfter)}.`
  }
  return error.message
}

/** Muestra el mensaje general de un error de la API (los errores por campo van en cada campo). */
export function FormError({ error }: { error: unknown }) {
  if (!error) return null
  // El límite general ya se muestra en el aviso global (RateLimitNotice): un solo aviso.
  if (error instanceof ApiError && error.code === 'TOO_MANY_REQUESTS') return null
  const msg = errorMessage(error)
  return (
    <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-700">
      {msg}
    </p>
  )
}

export function fieldError(error: unknown, field: string): string | undefined {
  return error instanceof ApiError ? error.fields[field] : undefined
}
