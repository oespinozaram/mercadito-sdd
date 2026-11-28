import { useEffect, useState, useSyncExternalStore } from 'react'
import { formatWait } from '../lib/format'
import {
  clearRateLimited,
  getSnapshot,
  subscribe,
  type RateLimitNoticeState,
} from '../lib/rateLimit'

/** Aviso único del límite general, con cuenta regresiva (FR-015, FR-017). */
export function RateLimitNotice() {
  const notice = useSyncExternalStore(subscribe, getSnapshot)
  if (!notice) return null
  // key: un nuevo 429 reinicia el componente y su cuenta regresiva.
  return <Countdown key={notice.until} notice={notice} />
}

function Countdown({ notice }: { notice: RateLimitNoticeState }) {
  const [now, setNow] = useState(() => Date.now())
  const remaining = Math.ceil((notice.until - now) / 1000)

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [])

  useEffect(() => {
    if (remaining <= 0) clearRateLimited()
  }, [remaining])

  if (remaining <= 0) return null
  return (
    <p
      role="status"
      className="sticky top-0 z-20 border-b border-amber-300 bg-amber-100 px-4 py-3 text-center text-sm font-medium text-amber-900"
    >
      {notice.message} Podrás continuar {formatWait(remaining)}.
    </p>
  )
}
