import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import { EmptyState } from '../../components/ui/EmptyState'
import { formatRelative } from '../../lib/format'
import { RequireAuth } from '../auth/guards'
import type { Conversation } from './useChat'

function Inbox() {
  const q = useQuery({ queryKey: ['conversations'], queryFn: () => get<Conversation[]>('/conversations') })
  return (
    <div className="mx-auto max-w-2xl space-y-3">
      <h1 className="text-2xl font-bold">Mensajes</h1>
      {q.data?.length === 0 && (
        <EmptyState title="Todavía no tienes conversaciones">Abre una publicación y pulsa «Escribir al vendedor».</EmptyState>
      )}
      <ul className="space-y-2">
        {q.data?.map((c) => (
          <li key={c.id}>
            <Link to={`/mensajes/${c.id}`} className="flex gap-3 rounded-xl border border-slate-200 bg-white p-3">
              {c.listing.thumbUrl ? <img src={c.listing.thumbUrl} alt="" className="h-14 w-14 rounded-lg object-cover" /> : <div className="h-14 w-14 rounded-lg bg-slate-200" />}
              <div className="min-w-0 flex-1">
                <div className="flex items-center justify-between gap-2">
                  <p className={`truncate ${c.unread ? 'font-bold' : 'font-semibold'}`}>{c.counterpart.displayName}</p>
                  {c.unread && <span aria-label="Mensajes sin leer" className="h-2.5 w-2.5 shrink-0 rounded-full bg-red-600" />}
                </div>
                <p className="truncate text-sm text-slate-500">{c.listing.title}</p>
                <p className="truncate text-sm text-slate-700">{c.lastMessage?.body ?? 'Sin mensajes todavía'}</p>
                {c.lastMessage && <p className="text-xs text-slate-400">{formatRelative(c.lastMessage.createdAt)}</p>}
              </div>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function InboxPage() {
  return <RequireAuth><Inbox /></RequireAuth>
}
