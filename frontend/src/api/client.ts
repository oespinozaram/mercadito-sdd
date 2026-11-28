// Cliente HTTP: misma-origen, con cookie de sesión y la cabecera anti-CSRF.
export class ApiError extends Error {
  status: number
  code: string
  fields: Record<string, string>
  /** Segundos que faltan para poder reintentar, solo en los 429 (contracts/rate-limits.md). */
  retryAfter?: number
  constructor(
    status: number,
    code: string,
    message: string,
    fields: Record<string, string> = {},
    retryAfter?: number,
  ) {
    super(message)
    this.status = status
    this.code = code
    this.fields = fields
    this.retryAfter = retryAfter
  }
}

const BASE = '/api/v1'

async function parse<T>(res: Response): Promise<T> {
  if (res.status === 204 || res.status === 202) return undefined as T
  const text = await res.text()
  const data = text ? JSON.parse(text) : undefined
  if (!res.ok) {
    const e = data?.error
    throw new ApiError(
      res.status,
      e?.code ?? 'INTERNAL',
      e?.message ?? 'Algo salió mal. Inténtalo de nuevo.',
      e?.fields ?? {},
      typeof e?.retryAfter === 'number' ? e.retryAfter : undefined,
    )
  }
  return data as T
}

export async function api<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method,
    credentials: 'same-origin',
    headers: {
      'X-Requested-With': 'mercadito',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  return parse<T>(res)
}

export async function apiForm<T>(method: string, path: string, form: FormData): Promise<T> {
  const res = await fetch(BASE + path, {
    method,
    credentials: 'same-origin',
    headers: { 'X-Requested-With': 'mercadito' },
    body: form,
  })
  return parse<T>(res)
}

export const get = <T>(path: string) => api<T>('GET', path)
export const post = <T>(path: string, body?: unknown) => api<T>('POST', path, body ?? {})
export const patch = <T>(path: string, body: unknown) => api<T>('PATCH', path, body)
export const put = <T>(path: string, body: unknown) => api<T>('PUT', path, body)
export const del = <T>(path: string) => api<T>('DELETE', path)
