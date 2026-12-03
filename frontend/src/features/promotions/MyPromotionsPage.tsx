import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { EmptyState } from '../../components/ui/EmptyState'
import { formatDate, formatMXN } from '../../lib/format'
import { RequireAuth } from '../auth/guards'
import { useSession } from '../auth/useSession'

export interface PromoItem {
  id: string
  type: 'listing' | 'shop'
  title: string
  owner?: string
  status: string
  derivedStatus: 'pending' | 'active' | 'expired' | 'rejected'
  totalCents: number
  months: number
  activatedAt: string | null
  endsAt: string | null
  /** Solo las promociones de tienda traen imagen propia. */
  imageUrl?: string
}

export const PROMO_LABEL: Record<string, { text: string; tone: 'amber' | 'green' | 'slate' | 'red' }> = {
  pending: { text: 'Pendiente de pago', tone: 'amber' },
  active: { text: 'Vigente', tone: 'green' },
  expired: { text: 'Vencida', tone: 'slate' },
  rejected: { text: 'Rechazada', tone: 'red' },
}

function List() {
  const { me } = useSession()
  const q = useQuery({ queryKey: ['promotions', 'mine'], queryFn: () => get<PromoItem[]>('/me/promotions') })
  return (
    <div className="mx-auto max-w-2xl space-y-3">
      <h1 className="text-2xl font-bold">Mis promociones</h1>
      {me?.role === 'shop' && <Link to="/promociones/nueva" className="inline-block font-semibold text-brand-700">+ Solicitar una promoción de tienda</Link>}
      {q.data?.length === 0 && <EmptyState title="Todavía no tienes promociones">Promociona una de tus publicaciones desde su detalle.</EmptyState>}
      <ul className="space-y-2">
        {q.data?.map((p) => (
          <li key={p.id} className="flex gap-3 rounded-xl border border-slate-200 bg-white p-3 text-sm">
            {p.imageUrl && <img src={p.imageUrl} alt={`Imagen de la promoción ${p.title}`} className="h-16 w-16 shrink-0 rounded-lg object-cover" />}
            <div className="min-w-0 flex-1">
              <div className="flex items-center justify-between gap-2">
                <p className="font-semibold">{p.title}</p>
                <Badge tone={PROMO_LABEL[p.derivedStatus].tone}>{PROMO_LABEL[p.derivedStatus].text}</Badge>
              </div>
              <p className="text-slate-600">{p.type === 'shop' ? `Tienda · ${p.months} ${p.months === 1 ? 'mes' : 'meses'}` : 'Publicación · 30 días'} · {formatMXN(p.totalCents)}</p>
              {p.endsAt && <p className="text-xs text-slate-500">{p.derivedStatus === 'expired' ? 'Venció' : 'Vigente hasta'} el {formatDate(p.endsAt)}</p>}
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function MyPromotionsPage() {
  return <RequireAuth><List /></RequireAuth>
}
