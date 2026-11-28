// Estado global mínimo del aviso de límite general (FR-017). Sin librerías: se lee con
// useSyncExternalStore desde RateLimitNotice.

export interface RateLimitNoticeState {
  message: string
  /** Momento (ms desde epoch) en que se puede volver a intentar. */
  until: number
}

let current: RateLimitNoticeState | null = null
const listeners = new Set<() => void>()

function emit() {
  listeners.forEach((l) => l())
}

/** Muestra el aviso; un nuevo 429 reinicia la cuenta regresiva. */
export function notifyRateLimited(message: string, retryAfter: number) {
  const seconds = Number.isFinite(retryAfter) && retryAfter > 0 ? retryAfter : 60
  current = { message, until: Date.now() + seconds * 1000 }
  emit()
}

export function clearRateLimited() {
  if (current === null) return
  current = null
  emit()
}

export function subscribe(fn: () => void): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function getSnapshot(): RateLimitNoticeState | null {
  return current
}
