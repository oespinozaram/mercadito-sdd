import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import type { Me } from '../../api/types'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { STATUS_LABEL } from '../../api/listings'
import { formatDateTime, formatMXN } from '../../lib/format'
import { PROMO_LABEL } from '../promotions/MyPromotionsPage'
import type { Message } from '../chat/useChat'

interface L { id: string; title: string; priceCents: number; status: string; moderationHidden: boolean }
interface Detail {
  user: Me
  listings: L[]
  purchases: L[]
  sales: L[]
  endorsementsGiven: { id: string; name: string }[]
  endorsementsReceived: { id: string; name: string }[]
  ratings: { stars: number; comment: string | null; raterName: string }[]
  promotions: { id: string; type: string; title: string; status: string; derivedStatus: string; endsAt: string | null; totalCents: number }[]
}
interface Conv { id: string; listingTitle: string; buyerName: string; sellerName: string; messagesCount: number }

const ROLE: Record<string, string> = { rider: 'Ciclista/Mecánico', shop: 'Tienda', admin: 'Administrador' }
const USER_STATUS: Record<string, string> = { active: 'Activa', pending_review: 'En revisión', rejected: 'Rechazada', suspended: 'Suspendida' }
const UNLOCK: Record<string, string> = { locked: 'Bloqueado', endorsements: 'Desbloqueado por avales', admin: 'Desbloqueado por administrador', revoked: 'Revocado' }

const TABS = ['Publicaciones', 'Compras', 'Ventas', 'Avales', 'Calificaciones', 'Promociones', 'Conversaciones'] as const

function Viewer({ id }: { id: string }) {
  const q = useQuery({ queryKey: ['admin', 'messages', id], queryFn: () => get<Message[]>(`/admin/conversations/${id}/messages`) })
  return (
    <ol className="mt-2 space-y-1 rounded-lg bg-slate-50 p-2 text-sm">
      {q.data?.map((m) => (
        <li key={m.id}><span className="text-xs text-slate-400">{formatDateTime(m.createdAt)}</span> {m.body}</li>
      ))}
    </ol>
  )
}

export function UserDetailPage() {
  const { id } = useParams()
  const qc = useQueryClient()
  const [tab, setTab] = useState<(typeof TABS)[number]>('Publicaciones')
  const [open, setOpen] = useState<string | null>(null)
  const d = useQuery({ queryKey: ['admin', 'user', id], queryFn: () => get<Detail>(`/admin/users/${id}`) })
  const convs = useQuery({ queryKey: ['admin', 'user', id, 'convs'], queryFn: () => get<Conv[]>(`/admin/users/${id}/conversations`), enabled: tab === 'Conversaciones' })
  const act = useMutation({
    mutationFn: (path: string) => (path.startsWith('unlock:') ? post(`/admin/users/${id}/unlock`, { action: path.slice(7) }) : post(`/admin/users/${id}/${path}`)),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  if (!d.data) return <p className="text-slate-500">Cargando…</p>
  const u = d.data.user
  const p = u.profile ?? {}
  const rows = (ls: L[]) => (
    <ul className="space-y-2">
      {ls.length === 0 && <li className="text-sm text-slate-500">Sin registros.</li>}
      {ls.map((l) => (
        <li key={l.id} className="flex items-center justify-between rounded-lg border border-slate-200 bg-white p-2 text-sm">
          <Link to={`/publicacion/${l.id}`} className="font-medium">{l.title}</Link>
          <span>{formatMXN(l.priceCents)} <Badge>{STATUS_LABEL[l.status] ?? l.status}</Badge> {l.moderationHidden && <Badge tone="red">Oculta</Badge>}</span>
        </li>
      ))}
    </ul>
  )

  return (
    <div className="space-y-3">
      <Link to="/admin/usuarios" className="text-sm font-semibold text-brand-700">← Usuarios</Link>
      <header className="rounded-xl border border-slate-200 bg-white p-4">
        <h2 className="text-xl font-bold">{p.displayName ?? p.businessName ?? u.email}</h2>
        <p className="text-sm text-slate-600">{u.email} · 📞 {p.phone} · 📍 {u.zone?.name}</p>
        <div className="mt-1 flex gap-1.5"><Badge>{ROLE[u.role]}</Badge><Badge tone={u.status === 'active' ? 'green' : 'red'}>{USER_STATUS[u.status]}</Badge>{u.unlockStatus && <Badge tone="brand">{UNLOCK[u.unlockStatus]}</Badge>}</div>
        <div className="mt-3 flex flex-wrap gap-2">
          {u.status === 'suspended' ? <Button onClick={() => act.mutate('reactivate')}>Reactivar</Button> : u.role !== 'admin' && <Button variant="danger" onClick={() => act.mutate('suspend')}>Suspender</Button>}
          {u.role === 'rider' && (
            <>
              <Button variant="secondary" onClick={() => act.mutate('unlock:grant')}>Desbloquear</Button>
              <Button variant="secondary" onClick={() => act.mutate('unlock:revoke')}>Revocar</Button>
              <Button variant="ghost" onClick={() => act.mutate('unlock:reset')}>Restablecer</Button>
            </>
          )}
        </div>
        <FormError error={act.error} />
      </header>

      <div role="tablist" className="-mx-4 flex gap-2 overflow-x-auto px-4">
        {TABS.map((t) => (
          <button key={t} role="tab" aria-selected={tab === t} onClick={() => setTab(t)} className={`whitespace-nowrap rounded-full px-3 py-1.5 text-sm ${tab === t ? 'bg-brand-700 text-white' : 'border border-slate-300 bg-white'}`}>{t}</button>
        ))}
      </div>

      {tab === 'Publicaciones' && rows(d.data.listings)}
      {tab === 'Compras' && rows(d.data.purchases)}
      {tab === 'Ventas' && rows(d.data.sales)}
      {tab === 'Avales' && (
        <div className="grid gap-3 sm:grid-cols-2 text-sm">
          <div><h3 className="font-semibold">Recibidos ({d.data.endorsementsReceived.length})</h3>{d.data.endorsementsReceived.map((e) => <p key={e.id}>{e.name}</p>)}</div>
          <div><h3 className="font-semibold">Dados ({d.data.endorsementsGiven.length})</h3>{d.data.endorsementsGiven.map((e) => <p key={e.id}>{e.name}</p>)}</div>
        </div>
      )}
      {tab === 'Calificaciones' && (
        <ul className="space-y-1 text-sm">{d.data.ratings.map((r, i) => <li key={i}>{'★'.repeat(r.stars)} {r.raterName} {r.comment && `— ${r.comment}`}</li>)}</ul>
      )}
      {tab === 'Promociones' && (
        <ul className="space-y-1 text-sm">{d.data.promotions.map((x) => <li key={x.id}>{x.type === 'shop' ? 'Tienda' : 'Publicación'} · {x.title} · {formatMXN(x.totalCents)} · {PROMO_LABEL[x.derivedStatus]?.text ?? x.derivedStatus}</li>)}</ul>
      )}
      {tab === 'Conversaciones' && (
        <ul className="space-y-2">
          {convs.data?.map((c) => (
            <li key={c.id} className="rounded-lg border border-slate-200 bg-white p-2 text-sm">
              <button onClick={() => setOpen(open === c.id ? null : c.id)} className="w-full text-left">
                <span className="font-medium">{c.listingTitle}</span> — {c.buyerName} ↔ {c.sellerName} ({c.messagesCount} mensajes)
              </button>
              {open === c.id && <Viewer id={c.id} />}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
