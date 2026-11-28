import { Link } from 'react-router-dom'
import type { ListingCardData } from '../api/listings'
import { formatMXN, formatRelative } from '../lib/format'
import { Badge } from './ui/Badge'

export function ListingCard({ l }: { l: ListingCardData }) {
  return (
    <Link to={`/publicacion/${l.id}`} className="block overflow-hidden rounded-xl border border-slate-200 bg-white transition-shadow hover:shadow-md">
      <div className="relative aspect-[4/3] bg-slate-100">
        {l.thumbUrl && <img src={l.thumbUrl} alt={l.title} loading="lazy" className="h-full w-full object-cover" />}
        {l.isPromoted && (
          <span className="absolute left-2 top-2"><Badge tone="amber">Promocionado</Badge></span>
        )}
      </div>
      <div className="p-3">
        <p className="truncate font-semibold">{l.title}</p>
        <p className="text-lg font-bold text-brand-700">{formatMXN(l.priceCents)}</p>
        <p className="mt-1 text-xs text-slate-500">📍 {l.zone.name} · {formatRelative(l.publishedAt)}</p>
      </div>
    </Link>
  )
}
