import type { QueryClient } from '@tanstack/react-query'

/**
 * Conexión de tiempo real (solo servidor→cliente). Reconecta con espera de 1 s hasta 30 s y,
 * al recibir eventos o reconectar, invalida los datos para ponerse al día por REST.
 */
export function connectRealtime(qc: QueryClient): () => void {
  let ws: WebSocket | null = null
  let stopped = false
  let delay = 1000
  let timer: ReturnType<typeof setTimeout> | undefined

  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['unread'] })
    qc.invalidateQueries({ queryKey: ['conversations'] })
    qc.invalidateQueries({ queryKey: ['messages'] })
    qc.invalidateQueries({ queryKey: ['conversation'] })
  }

  const open = () => {
    if (stopped) return
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${proto}://${location.host}/ws`)
    ws.onopen = () => {
      delay = 1000
      refresh()
    }
    ws.onmessage = (e) => {
      try {
        const ev = JSON.parse(e.data) as { type: string; data: { conversationsWithUnread?: number } }
        if (ev.type === 'unread.updated' && typeof ev.data.conversationsWithUnread === 'number') {
          qc.setQueryData(['unread'], { conversationsWithUnread: ev.data.conversationsWithUnread })
        }
      } catch {
        /* se ignora */
      }
      refresh()
    }
    ws.onclose = (e) => {
      ws = null
      if (stopped || e.code === 4001) return
      timer = setTimeout(open, delay)
      delay = Math.min(delay * 2, 30_000)
    }
  }
  open()

  return () => {
    stopped = true
    clearTimeout(timer)
    ws?.close()
  }
}
