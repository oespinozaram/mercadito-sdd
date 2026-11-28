import { Link } from 'react-router-dom'
import type { ShopPromoCardData } from '../api/listings'

/** Espacio aparte de los resultados para las promociones de tienda (FR-044). */
export function ShopPromoBox({ promos }: { promos: ShopPromoCardData[] }) {
  if (!promos || promos.length === 0) return null
  return (
    <aside aria-label="Promoción de tienda" className="rounded-xl border-2 border-amber-300 bg-amber-50 p-3">
      <p className="mb-2 text-xs font-bold uppercase tracking-wide text-amber-800">Promoción de tienda</p>
      <ul className="space-y-2">
        {promos.map((p) => (
          <li key={p.id}>
            <Link to={`/tienda/${p.shop.id}`} className="flex gap-3 rounded-lg bg-white p-2">
              {p.imageUrl && <img src={p.imageUrl} alt="" className="h-16 w-16 rounded-lg object-cover" />}
              <div className="min-w-0">
                <p className="font-semibold">{p.title}</p>
                <p className="line-clamp-2 text-sm text-slate-600">{p.description}</p>
                <p className="text-xs text-slate-500">🏪 {p.shop.businessName} · 📍 {p.shop.zone.name}</p>
              </div>
            </Link>
          </li>
        ))}
      </ul>
    </aside>
  )
}
