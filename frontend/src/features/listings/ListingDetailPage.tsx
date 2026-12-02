import { useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { CATEGORIES, STATUS_LABEL, type ListingDetailData } from '../../api/listings'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { FormError } from '../../components/ui/FormError'
import { formatDate, formatMXN } from '../../lib/format'
import { useSession } from '../auth/useSession'
import { ReportButton } from '../reports/ReportButton'
import { SellerActions } from './SellerActions'

export function ListingDetailPage() {
  const { id } = useParams()
  const nav = useNavigate()
  const loc = useLocation()
  const { me } = useSession()
  const q = useQuery({ queryKey: ['listing', id], queryFn: () => get<ListingDetailData>(`/listings/${id}`), retry: false })
  const [photo, setPhoto] = useState(0)

  const startChat = useMutation({
    mutationFn: () => post<{ id: string }>(`/listings/${id}/conversations`),
    onSuccess: (c) => nav(`/mensajes/${c.id}`),
  })

  if (q.isLoading) return <p className="text-slate-500">Cargando…</p>
  if (q.isError || !q.data) return <EmptyState title="Esta publicación ya no está disponible" />
  const d = q.data
  const seller = d.seller
  const closed = d.status === 'sold' || d.status === 'closed'

  function chatButton() {
    if (d.viewer.isSeller) return null
    if (!me) {
      return (
        <Button block onClick={() => nav(`/entrar?volver=${encodeURIComponent(loc.pathname)}`)}>
          Inicia sesión para escribir al vendedor
        </Button>
      )
    }
    if (!me.emailVerified) {
      return (
        <Button block onClick={() => nav('/verifica-tu-correo')}>
          Verifica tu correo para escribir al vendedor
        </Button>
      )
    }
    if (d.viewer.conversationId && !closed) {
      return <Button block onClick={() => nav(`/mensajes/${d.viewer.conversationId}`)}>Ir a mi conversación</Button>
    }
    if (d.viewer.canStartChat) {
      return (
        <Button block disabled={startChat.isPending} onClick={() => startChat.mutate()}>
          Escribir al vendedor
        </Button>
      )
    }
    return null
  }

  return (
    <article className="mx-auto max-w-3xl space-y-4">
      <div>
        <div className="overflow-hidden rounded-xl bg-slate-100">
          {d.photos[photo] && <img src={d.photos[photo].url} alt={`${d.title}, foto ${photo + 1}`} className="aspect-[4/3] w-full object-contain" />}
        </div>
        {d.photos.length > 1 && (
          <div className="mt-2 flex gap-2 overflow-x-auto pb-1">
            {d.photos.map((p, i) => (
              <button key={p.id} onClick={() => setPhoto(i)} aria-label={`Ver foto ${i + 1}`} className={`h-16 w-16 shrink-0 overflow-hidden rounded-lg border-2 ${i === photo ? 'border-brand-600' : 'border-transparent'}`}>
                <img src={p.thumbUrl} alt="" className="h-full w-full object-cover" />
              </button>
            ))}
          </div>
        )}
      </div>

      <header>
        <div className="flex flex-wrap items-center gap-1.5">
          {d.isPromoted && <Badge tone="amber">Promocionado</Badge>}
          {d.status !== 'active' && <Badge tone={d.status === 'reserved' ? 'amber' : 'slate'}>{d.status === 'reserved' ? 'Apartado' : STATUS_LABEL[d.status]}</Badge>}
          <Badge>{CATEGORIES.find((c) => c.value === d.category)?.label}</Badge>
          <Badge>{d.condition === 'nuevo' ? 'Nuevo' : 'Usado'}</Badge>
        </div>
        <h1 className="mt-2 text-2xl font-bold">{d.title}</h1>
        <p className="text-2xl font-bold text-brand-700">{formatMXN(d.priceCents)}</p>
        <p className="text-sm text-slate-500">📍 {d.zone.name} · Publicado el {formatDate(d.publishedAt)}</p>
      </header>

      {d.status === 'reserved' && !d.viewer.isSeller && (
        <p role="status" className="rounded-lg bg-amber-50 p-3 text-sm text-amber-900">
          Esta pieza está apartada: el vendedor ya la tiene tratada. No se pueden iniciar chats nuevos.
        </p>
      )}
      {closed && (
        <p role="status" className="rounded-lg bg-slate-100 p-3 text-sm text-slate-700">
          Esta publicación ya está cerrada y solo se puede consultar.
        </p>
      )}

      <p className="whitespace-pre-line text-slate-800">{d.description}</p>

      {seller && (
        <Link to={`/perfil/${seller.id}`} className="flex items-center gap-3 rounded-xl border border-slate-200 bg-white p-3">
          {seller.photoUrl ? <img src={seller.photoUrl} alt="" className="h-12 w-12 rounded-full object-cover" /> : <span aria-hidden className="flex h-12 w-12 items-center justify-center rounded-full bg-slate-200">🚲</span>}
          <div className="text-sm">
            <p className="font-semibold">{seller.displayName}</p>
            <p className="text-slate-600">
              {seller.endorsementCount ?? 0} avales · {seller.ratingAvg ? `${seller.ratingAvg} ★ (${seller.ratingCount})` : 'sin calificaciones'} · {seller.salesCount ?? 0} ventas
            </p>
          </div>
        </Link>
      )}

      <FormError error={startChat.error} />
      {chatButton()}
      {me && !d.viewer.isSeller && <ReportButton targetType="listing" targetId={d.id} />}
      {d.viewer.isSeller && <SellerActions listing={d} />}
      {d.viewer.isSeller && !closed && (
        <Link to={`/publicacion/${d.id}/editar`} className="block text-center text-sm font-semibold text-brand-700">Editar publicación</Link>
      )}
    </article>
  )
}
