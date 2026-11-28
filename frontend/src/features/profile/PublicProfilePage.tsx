import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import type { PublicUser } from '../../api/types'
import { Badge } from '../../components/ui/Badge'
import { EmptyState } from '../../components/ui/EmptyState'
import { useSession } from '../auth/useSession'
import { EndorseButton } from '../trust/EndorseButton'
import { ReportButton } from '../reports/ReportButton'
import { ListingCard } from '../../components/ListingCard'
import type { ListingCardData } from '../../api/listings'

export function PublicProfilePage() {
  const { id } = useParams()
  const { me } = useSession()
  const q = useQuery({ queryKey: ['user', id], queryFn: () => get<PublicUser>(`/users/${id}`), retry: false })
  const history = useQuery({
    queryKey: ['listings', 'history', id],
    queryFn: () => get<{ items: ListingCardData[] }>(`/users/${id}/history`),
    enabled: q.data?.role === 'rider',
  })

  const ratings = useQuery({
    queryKey: ['ratings', id],
    queryFn: () => get<{ items: { stars: number; comment: string | null; raterName: string; createdAt: string }[] }>(`/users/${id}/ratings`),
    enabled: !!q.data,
  })

  if (q.isLoading) return <p className="text-slate-500">Cargando…</p>
  if (q.isError || !q.data) return <EmptyState title="No encontramos este perfil" />
  const u = q.data
  const isShop = u.role === 'shop'
  const img = isShop ? u.logoUrl : u.photoUrl

  return (
    <div className="mx-auto max-w-2xl space-y-4">
      <header className="flex items-center gap-4 rounded-xl border border-slate-200 bg-white p-4">
        {img ? (
          <img src={img} alt={`Foto de ${u.displayName}`} className="h-20 w-20 rounded-full object-cover" />
        ) : (
          <div aria-hidden className="flex h-20 w-20 items-center justify-center rounded-full bg-slate-200 text-3xl">
            {isShop ? '🏪' : '🚲'}
          </div>
        )}
        <div>
          <h1 className="text-xl font-bold">{u.displayName}</h1>
          <div className="mt-1 flex flex-wrap gap-1.5">
            {u.label && <Badge tone="brand">{u.label === 'mecanico' ? 'Mecánico' : 'Ciclista'}</Badge>}
            {isShop && <Badge tone="amber">Tienda</Badge>}
            <Badge>📍 {u.zone.name}</Badge>
          </div>
        </div>
      </header>

      {me && !isShop && me.id !== u.id && <EndorseButton userId={u.id} />}
      {me && me.id !== u.id && <ReportButton targetType="user" targetId={u.id} />}

      <section aria-label="Reputación" className="grid grid-cols-3 gap-2 text-center">
        <div className="rounded-xl border border-slate-200 bg-white p-3">
          <p className="text-xl font-bold">{u.ratingAvg ? `${u.ratingAvg} ★` : '—'}</p>
          <p className="text-xs text-slate-500">{u.ratingCount} calificaciones</p>
        </div>
        {!isShop && (
          <>
            <div className="rounded-xl border border-slate-200 bg-white p-3">
              <p className="text-xl font-bold">{u.endorsementCount ?? 0}</p>
              <p className="text-xs text-slate-500">avales</p>
            </div>
            <div className="rounded-xl border border-slate-200 bg-white p-3">
              <p className="text-xl font-bold">{u.salesCount ?? 0}</p>
              <p className="text-xs text-slate-500">ventas concretadas</p>
            </div>
          </>
        )}
      </section>

      {ratings.data && ratings.data.items.length > 0 && (
        <section aria-label="Comentarios">
          <h2 className="mb-2 font-semibold">Comentarios</h2>
          <ul className="space-y-2">
            {ratings.data.items.map((r, i) => (
              <li key={i} className="rounded-xl border border-slate-200 bg-white p-3 text-sm">
                <p className="font-semibold">
                  <span className="text-amber-500" aria-label={`${r.stars} estrellas`}>{'★'.repeat(r.stars)}</span> {r.raterName}
                </p>
                {r.comment && <p className="text-slate-700">{r.comment}</p>}
              </li>
            ))}
          </ul>
        </section>
      )}

      {!isShop && history.data && history.data.items.length > 0 && (
        <section aria-label="Publicaciones pasadas">
          <h2 className="mb-2 font-semibold">Publicaciones pasadas</h2>
          <p className="mb-2 text-xs text-slate-500">Solo lectura: el chat no está disponible en publicaciones cerradas.</p>
          <div className="grid grid-cols-2 gap-3 md:grid-cols-3">
            {history.data.items.map((l) => (
              <div key={l.id} className="relative">
                <ListingCard l={l} />
                <span className="absolute right-2 top-2"><Badge tone={l.status === 'sold' ? 'green' : 'slate'}>{l.status === 'sold' ? 'Vendida' : 'Cerrada'}</Badge></span>
              </div>
            ))}
          </div>
        </section>
      )}

      {isShop && (
        <section className="rounded-xl border border-slate-200 bg-white p-4 text-sm">
          <p>📍 {u.address}</p>
          <p>📞 {u.phone}</p>
        </section>
      )}
    </div>
  )
}
