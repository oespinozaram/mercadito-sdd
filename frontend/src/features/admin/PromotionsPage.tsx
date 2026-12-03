import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { FormError } from '../../components/ui/FormError'
import { Select } from '../../components/ui/Select'
import { formatDate, formatMXN } from '../../lib/format'
import { PROMO_LABEL, type PromoItem } from '../promotions/MyPromotionsPage'

export function PromotionsPage() {
  const qc = useQueryClient()
  const [status, setStatus] = useState('pending')
  const [type, setType] = useState('')
  const q = useQuery({ queryKey: ['admin', 'promotions', status, type], queryFn: () => get<PromoItem[]>(`/admin/promotions?status=${status}&type=${type}`) })
  const review = useMutation({
    mutationFn: ({ p, action }: { p: PromoItem; action: 'activate' | 'reject' }) => post(`/admin/promotions/${p.type}/${p.id}/${action}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin', 'promotions'] }),
  })
  return (
    <section className="space-y-3">
      <div className="grid max-w-md grid-cols-2 gap-2">
        <Select label="Estado" value={status} onChange={(e) => setStatus(e.target.value)} options={[{ value: 'pending', label: 'Pendientes de pago' }, { value: 'active', label: 'Vigentes' }, { value: 'expired', label: 'Vencidas' }, { value: 'rejected', label: 'Rechazadas' }, { value: '', label: 'Todas' }]} />
        <Select label="Tipo" value={type} onChange={(e) => setType(e.target.value)} options={[{ value: '', label: 'Todas' }, { value: 'listing', label: 'Publicaciones' }, { value: 'shop', label: 'Tiendas' }]} />
      </div>
      <FormError error={review.error} />
      {q.data?.length === 0 && <EmptyState title="No hay promociones con ese filtro" />}
      <ul className="space-y-2">
        {q.data?.map((p) => (
          <li key={p.id} className="rounded-xl border border-slate-200 bg-white p-3 text-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
              {p.imageUrl && <img src={p.imageUrl} alt={`Imagen de la promoción ${p.title}`} className="h-16 w-16 shrink-0 rounded-lg object-cover" />}
              <div className="min-w-0 flex-1">
                <p className="font-semibold">{p.title}</p>
                <p className="text-slate-600">{p.owner} · {p.type === 'shop' ? `Tienda, ${p.months} ${p.months === 1 ? 'mes' : 'meses'}` : 'Publicación, 30 días'} · {formatMXN(p.totalCents)}</p>
                {p.endsAt && <p className="text-xs text-slate-500">Hasta el {formatDate(p.endsAt)}</p>}
              </div>
              <Badge tone={PROMO_LABEL[p.derivedStatus].tone}>{PROMO_LABEL[p.derivedStatus].text}</Badge>
            </div>
            {p.derivedStatus === 'pending' && (
              <div className="mt-2 flex gap-2">
                <Button onClick={() => review.mutate({ p, action: 'activate' })}>Confirmar pago y activar</Button>
                <Button variant="danger" onClick={() => review.mutate({ p, action: 'reject' })}>Rechazar</Button>
              </div>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
