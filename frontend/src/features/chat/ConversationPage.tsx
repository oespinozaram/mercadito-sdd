import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { formatDateTime, formatMXN } from '../../lib/format'
import { RequireAuth } from '../auth/guards'
import { useSession } from '../auth/useSession'
import type { Conversation, Message } from './useChat'

function Thread() {
  const { id } = useParams()
  const qc = useQueryClient()
  const { me } = useSession()
  const [body, setBody] = useState('')
  const bottom = useRef<HTMLDivElement>(null)

  const conv = useQuery({ queryKey: ['conversation', id], queryFn: () => get<Conversation>(`/conversations/${id}`), retry: false })
  const msgs = useQuery({ queryKey: ['messages', id], queryFn: () => get<Message[]>(`/conversations/${id}/messages`) })

  const read = useMutation({
    mutationFn: () => post(`/conversations/${id}/read`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['unread'] }),
  })
  const lastId = msgs.data?.at(-1)?.id
  const { mutate: markRead } = read
  useEffect(() => {
    markRead()
    bottom.current?.scrollIntoView({ block: 'end' })
  }, [lastId, markRead])

  const send = useMutation({
    mutationFn: () => post<Message>(`/conversations/${id}/messages`, { body }),
    onSuccess: () => {
      setBody('')
      qc.invalidateQueries({ queryKey: ['messages', id] })
      qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })

  if (conv.isError) return <p className="p-4">No encontramos esta conversación.</p>
  const c = conv.data

  return (
    <div className="mx-auto flex max-w-2xl flex-col" style={{ minHeight: 'calc(100dvh - 11rem)' }}>
      {c && (
        <header className="mb-3 flex items-center gap-3 rounded-xl border border-slate-200 bg-white p-3">
          <div className="min-w-0 flex-1">
            <Link to={`/perfil/${c.counterpart.id}`} className="font-semibold">{c.counterpart.displayName}</Link>
            <Link to={`/publicacion/${c.listing.id}`} className="block truncate text-sm text-slate-600">
              {c.listing.title} · {formatMXN(c.listing.priceCents)}
            </Link>
          </div>
        </header>
      )}

      <ol className="flex-1 space-y-2" aria-live="polite">
        {msgs.data?.map((m) => {
          const mine = m.senderId === me?.id
          return (
            <li key={m.id} className={`flex ${mine ? 'justify-end' : 'justify-start'}`}>
              <div className={`max-w-[80%] rounded-2xl px-3 py-2 text-sm ${mine ? 'bg-brand-700 text-white' : 'bg-white text-slate-900 border border-slate-200'}`}>
                <p className="whitespace-pre-line break-words">{m.body}</p>
                <p className={`mt-1 text-[10px] ${mine ? 'text-brand-100' : 'text-slate-400'}`}>{formatDateTime(m.createdAt)}</p>
              </div>
            </li>
          )
        })}
        <div ref={bottom} />
      </ol>

      {c?.readOnly ? (
        <p role="status" className="mt-3 rounded-lg bg-slate-100 p-3 text-center text-sm text-slate-700">
          Esta publicación ya está cerrada. Puedes consultar la conversación, pero no enviar mensajes nuevos.
        </p>
      ) : (
        <form
          className="sticky bottom-16 mt-3 space-y-2 bg-slate-50 py-2 md:bottom-0"
          onSubmit={(e) => {
            e.preventDefault()
            if (body.trim()) send.mutate()
          }}
        >
          <FormError error={send.error} />
          <div className="flex gap-2">
            <input
              aria-label="Escribe un mensaje"
              value={body}
              onChange={(e) => setBody(e.target.value)}
              maxLength={2000}
              placeholder="Acuerda precio y lugar de entrega…"
              className="min-h-11 flex-1 rounded-lg border border-slate-300 bg-white px-3 text-base focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100"
            />
            <Button type="submit" disabled={send.isPending || !body.trim()}>Enviar</Button>
          </div>
        </form>
      )}
    </div>
  )
}

export function ConversationPage() {
  return <RequireAuth><Thread /></RequireAuth>
}
