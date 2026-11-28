import { useEffect } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { get } from '../../api/client'
import type { PublicUser } from '../../api/types'
import { connectRealtime } from '../../api/ws'

export interface Message {
  id: string
  conversationId: string
  senderId: string
  body: string
  createdAt: string
}

export interface Conversation {
  id: string
  listing: { id: string; title: string; priceCents: number; thumbUrl: string; status: string }
  counterpart: PublicUser
  lastMessage?: Message
  unread: boolean
  readOnly: boolean
}

/** Abre el canal de tiempo real mientras haya sesión. */
export function useRealtime(enabled: boolean) {
  const qc = useQueryClient()
  useEffect(() => (enabled ? connectRealtime(qc) : undefined), [enabled, qc])
}

export function useUnreadCount(enabled: boolean) {
  const q = useQuery({
    queryKey: ['unread'],
    queryFn: () => get<{ conversationsWithUnread: number }>('/me/unread-count'),
    enabled,
  })
  return q.data?.conversationsWithUnread ?? 0
}
