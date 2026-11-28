import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import type { SearchResultData } from '../../api/listings'
import type { Zone } from '../../api/types'
import { ListingCard } from '../../components/ListingCard'
import { ShopPromoBox } from '../../components/ShopPromoBox'
import { ZoneFilter } from '../../components/ZoneFilter'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { Pagination } from '../../components/ui/Pagination'
import { useSession } from '../auth/useSession'

export function ExplorePage() {
  const { me } = useSession()
  const [params, setParams] = useSearchParams()
  const zones = useQuery({ queryKey: ['zones'], queryFn: () => get<Zone[]>('/zones') })

  const q = params.get('q') ?? ''
  const page = Number(params.get('page') ?? '1') || 1
  const zonesParam = params.get('zones')
  const [draft, setDraft] = useState(q)

  // Zonas por defecto: la del usuario + sus vecinas; para un visitante, ninguna hasta que elija.
  const defaults = (() => {
    if (!me?.zone || !zones.data) return []
    const mine = zones.data.find((z) => z.id === me.zone!.id)
    return [me.zone.id, ...(mine?.neighborIds ?? [])]
  })()
  const selected = zonesParam !== null ? zonesParam.split(',').filter(Boolean).map(Number) : defaults

  const update = (next: Record<string, string | null>) => {
    const p = new URLSearchParams(params)
    for (const [k, v] of Object.entries(next)) {
      if (v) p.set(k, v)
      else p.delete(k)
    }
    setParams(p)
  }

  const results = useQuery({
    queryKey: ['listings', 'search', selected.join(','), q, page],
    queryFn: () => get<SearchResultData>(`/listings?zones=${selected.join(',')}&q=${encodeURIComponent(q)}&page=${page}`),
    enabled: selected.length > 0,
  })

  return (
    <div className="space-y-4">
      <form
        role="search"
        key={q}
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          update({ q: draft.trim() || null, page: null })
        }}
      >
        <input
          aria-label="Buscar piezas"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder="Busca una pieza: cadena, llanta, cambio…"
          className="min-h-11 flex-1 rounded-lg border border-slate-300 bg-white px-3 text-base focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100"
        />
        <Button type="submit">Buscar</Button>
      </form>

      {zones.data && (
        <ZoneFilter zones={zones.data.filter((z) => z.active || selected.includes(z.id))} selected={selected} onChange={(ids) => update({ zones: ids.join(','), page: null })} />
      )}

      {selected.length === 0 && (
        <EmptyState title="Elige tus zonas para ver publicaciones">
          Marca arriba el o los municipios donde quieres comprar.
        </EmptyState>
      )}

      {results.data && <ShopPromoBox promos={results.data.shopPromotions} />}

      {results.data && results.data.items.length === 0 && (
        <EmptyState title={q ? `Sin resultados para «${q}»` : 'Todavía no hay publicaciones en estas zonas'}>
          Prueba con otras palabras o agrega más zonas.
        </EmptyState>
      )}

      <div className="grid grid-cols-1 gap-3 min-[480px]:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        {results.data?.items.map((l) => <ListingCard key={l.id} l={l} />)}
      </div>

      {results.data && <Pagination page={results.data.page} pageSize={results.data.pageSize} total={results.data.total} onChange={(p) => update({ page: String(p) })} />}
    </div>
  )
}
