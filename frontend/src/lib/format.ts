// Formato mexicano para dinero y fechas (Principio II; SC-011).
const mxn = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' })

/** 125000 centavos → "$1,250.00 MXN" */
export function formatMXN(cents: number): string {
  return `${mxn.format(cents / 100)} MXN`
}

/** "1250" o "1,250.50" pesos → centavos (NaN si no es un número). */
export function pesosToCents(input: string): number {
  const n = Number(input.replace(/[,\s$]/g, ''))
  return Number.isFinite(n) ? Math.round(n * 100) : NaN
}

const TZ = 'America/Mexico_City'
const dateFmt = new Intl.DateTimeFormat('es-MX', { dateStyle: 'medium', timeZone: TZ })
const dateTimeFmt = new Intl.DateTimeFormat('es-MX', {
  dateStyle: 'medium',
  timeStyle: 'short',
  timeZone: TZ,
})

export const formatDate = (iso: string) => dateFmt.format(new Date(iso))
export const formatDateTime = (iso: string) => dateTimeFmt.format(new Date(iso))

/** Tiempo de espera de un límite: "en 45 segundos", "en 12 minutos" (contracts/rate-limits.md). */
export function formatWait(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return 'en unos momentos'
  if (seconds < 60) {
    const s = Math.ceil(seconds)
    return s === 1 ? 'en 1 segundo' : `en ${s} segundos`
  }
  if (seconds > 3600) return `en ${Math.ceil(seconds / 3600)} horas`
  const m = Math.ceil(seconds / 60)
  return m === 1 ? 'en 1 minuto' : `en ${m} minutos`
}

/** Mismo texto que la API (spec 003, FR-002). */
export const PASSWORD_MISMATCH = 'Las contraseñas no coinciden.'

const rtf = new Intl.RelativeTimeFormat('es-MX', { numeric: 'auto' })

/** "hace 3 horas", "ayer"… */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const diff = (new Date(iso).getTime() - now.getTime()) / 1000
  const abs = Math.abs(diff)
  if (abs < 60) return 'hace un momento'
  if (abs < 3600) return rtf.format(Math.round(diff / 60), 'minute')
  if (abs < 86400) return rtf.format(Math.round(diff / 3600), 'hour')
  if (abs < 86400 * 30) return rtf.format(Math.round(diff / 86400), 'day')
  return formatDate(iso)
}
