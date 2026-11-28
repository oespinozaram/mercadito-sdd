import { ApiError } from '../../api/client'

/** Muestra el mensaje general de un error de la API (los errores por campo van en cada campo). */
export function FormError({ error }: { error: unknown }) {
  if (!error) return null
  const msg = error instanceof ApiError ? error.message : 'Algo salió mal. Inténtalo de nuevo.'
  return (
    <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-700">
      {msg}
    </p>
  )
}

export function fieldError(error: unknown, field: string): string | undefined {
  return error instanceof ApiError ? error.fields[field] : undefined
}
