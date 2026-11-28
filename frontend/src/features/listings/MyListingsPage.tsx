import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api, get } from '../../api/client'
import { STATUS_LABEL, type ListingCardData } from '../../api/listings'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { FormError } from '../../components/ui/FormError'
import { formatMXN } from '../../lib/format'
import { RequireAuth } from '../auth/guards'

const TABS = [
  { key: 'active,reserved', label: 'En venta' },
  { key: 'sold,closed', label: 'Historial' },
]

function List() {
  const qc = useQueryClient()
  const [tab, setTab] = useState(TABS[0].key)
  const q = useQuery({ queryKey: ['listings', 'mine', tab], queryFn: () => get<ListingCardData[]>(`/me/listings?status=${tab}`) })
  const [offerClose, setOfferClose] = useState<string | null>(null)

  const refresh = () => qc.invalidateQueries({ queryKey: ['listings'] })
  const remove = useMutation({
    mutationFn: (id: string) => api('DELETE', `/listings/${id}`),
    onSuccess: refresh,
    onError: (e, id) => {
      if (e instanceof ApiError && e.code === 'LISTING_HAS_CONVERSATIONS') setOfferClose(id)
    },
  })
  const close = useMutation({
    mutationFn: (id: string) => api('POST', `/listings/${id}/close`, {}),
    onSuccess: () => {
      setOfferClose(null)
      refresh()
    },
  })

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">Mis publicaciones</h1>
      <div role="tablist" className="flex gap-2">
        {TABS.map((t) => (
          <button key={t.key} role="tab" aria-selected={tab === t.key} onClick={() => setTab(t.key)} className={`rounded-full px-4 py-1.5 text-sm font-medium ${tab === t.key ? 'bg-brand-700 text-white' : 'border border-slate-300 bg-white'}`}>
            {t.label}
          </button>
        ))}
      </div>
      <FormError error={remove.error && !offerClose ? remove.error : close.error} />
      {q.data?.length === 0 && (
        <EmptyState title="Aquí no hay nada todavía">
          <Link to="/publicar" className="font-semibold text-brand-700">Publica tu primera pieza</Link>
        </EmptyState>
      )}
      <ul className="space-y-3">
        {q.data?.map((l) => (
          <li key={l.id} className="rounded-xl border border-slate-200 bg-white p-3">
            <div className="flex gap-3">
              {l.thumbUrl && <img src={l.thumbUrl} alt="" className="h-20 w-20 rounded-lg object-cover" />}
              <div className="min-w-0 flex-1">
                <Link to={`/publicacion/${l.id}`} className="block truncate font-semibold">{l.title}</Link>
                <p className="text-sm font-bold text-brand-700">{formatMXN(l.priceCents)}</p>
                <div className="mt-1 flex gap-1.5">
                  <Badge tone={l.status === 'active' ? 'green' : 'slate'}>{STATUS_LABEL[l.status ?? 'active']}</Badge>
                  {l.moderationHidden && <Badge tone="red">Oculta por moderación</Badge>}
                  {l.isPromoted && <Badge tone="amber">Promocionado</Badge>}
                </div>
              </div>
            </div>
            {(l.status === 'active' || l.status === 'reserved') && (
              <div className="mt-3 flex flex-wrap gap-2">
                <Link to={`/publicacion/${l.id}/editar`}><Button variant="secondary">Editar</Button></Link>
                <Button variant="danger" onClick={() => remove.mutate(l.id)}>Eliminar</Button>
              </div>
            )}
            {offerClose === l.id && (
              <div role="alert" className="mt-3 rounded-lg bg-amber-50 p-3 text-sm text-amber-900">
                Esta publicación ya tiene conversaciones, así que no se puede eliminar. ¿Quieres cerrarla para que quede en tu historial?
                <div className="mt-2 flex gap-2">
                  <Button onClick={() => close.mutate(l.id)}>Cerrar publicación</Button>
                  <Button variant="secondary" onClick={() => setOfferClose(null)}>Cancelar</Button>
                </div>
              </div>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}

export function MyListingsPage() {
  return <RequireAuth><List /></RequireAuth>
}
