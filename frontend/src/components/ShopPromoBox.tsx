import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { ShopPromoCardData } from '../api/listings'

/** Espacio aparte de los resultados para las promociones de tienda (FR-044). */
export function ShopPromoBox({ promos }: { promos: ShopPromoCardData[] }) {
  const [selected, setSelected] = useState<ShopPromoCardData | null>(null)

  useEffect(() => {
    if (!selected) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setSelected(null)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [selected])

  if (!promos || promos.length === 0) return null
  const withImages = promos.filter((p) => p.imageUrl)

  return (
    <aside aria-label="Promoción de tienda" className="rounded-xl border-2 border-amber-300 bg-amber-50 p-3">
      <p className="mb-2 text-xs font-bold uppercase tracking-wide text-amber-800">Promoción de tienda</p>
      <ul className="space-y-2">
        {promos.map((p) => (
          <li key={p.id} className="flex gap-3 rounded-lg bg-white p-2">
            {p.imageUrl && (
              <button
                type="button"
                onClick={() => setSelected(p)}
                className="shrink-0 cursor-zoom-in overflow-hidden rounded-lg focus:outline-none focus:ring-2 focus:ring-amber-500"
              >
                <img src={p.imageUrl} alt={`Imagen de la promoción ${p.title}`} className="h-16 w-16 rounded-lg object-cover" />
              </button>
            )}
            <Link to={`/tienda/${p.shop.id}`} className="min-w-0 flex-1">
              <p className="font-semibold">{p.title}</p>
              <p className="line-clamp-2 text-sm text-slate-600">{p.description}</p>
              <p className="text-xs text-slate-500">🏪 {p.shop.businessName} · 📍 {p.shop.zone.name}</p>
            </Link>
          </li>
        ))}
      </ul>

      {selected && (
        <div
          role="dialog"
          aria-modal="true"
          aria-label={`Imagen de la promoción ${selected.title}`}
          onClick={() => setSelected(null)}
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
        >
          <div
            onClick={(e) => e.stopPropagation()}
            className="max-h-full max-w-3xl space-y-3 overflow-auto rounded-xl bg-white p-4 shadow-xl"
          >
            <div className="flex items-center justify-between gap-4">
              <p className="font-semibold text-slate-900">{selected.title}</p>
              <button
                type="button"
                onClick={() => setSelected(null)}
                aria-label="Cerrar"
                className="rounded-lg px-2.5 py-1 text-sm font-semibold text-slate-600 hover:bg-slate-100"
              >
                Cerrar
              </button>
            </div>
            <img
              src={selected.imageUrl}
              alt={selected.title}
              className="mx-auto max-h-[80vh] max-w-full rounded-lg"
            />
            {withImages.length > 1 && (
              <div className="flex gap-2 overflow-x-auto pt-1">
                {withImages.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    onClick={() => setSelected(p)}
                    aria-label={`Ver promoción ${p.title}`}
                    className={`h-14 w-14 shrink-0 overflow-hidden rounded-lg border-2 ${p.id === selected.id ? 'border-amber-500' : 'border-transparent opacity-70 hover:opacity-100'}`}
                  >
                    <img src={p.imageUrl} alt="" className="h-full w-full object-cover" />
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </aside>
  )
}
