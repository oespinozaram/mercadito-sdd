import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, get } from '../../api/client'
import type { ListingDetailData } from '../../api/listings'
import type { PublicUser } from '../../api/types'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { PromoteListingDialog } from '../promotions/PromoteListingDialog'

interface Conv {
  id: string
  counterpart: PublicUser
}

/** Apartar, reactivar, vender y cerrar (FR-019, FR-020), más promocionar (FR-040). */
export function SellerActions({ listing }: { listing: ListingDetailData }) {
  const qc = useQueryClient()
  const [selling, setSelling] = useState(false)
  const [buyer, setBuyer] = useState('')
  const open = listing.status === 'active' || listing.status === 'reserved'

  const convs = useQuery({
    queryKey: ['conversations', 'listing', listing.id],
    queryFn: () => get<Conv[]>(`/conversations?listingId=${listing.id}`),
    enabled: open,
  })

  const done = (d: ListingDetailData) => {
    qc.setQueryData(['listing', listing.id], d)
    qc.invalidateQueries({ queryKey: ['listings'] })
    qc.invalidateQueries({ queryKey: ['conversations'] })
    setSelling(false)
  }
  const act = useMutation({
    mutationFn: (path: string) => api<ListingDetailData>('POST', `/listings/${listing.id}/${path}`, {}),
    onSuccess: done,
  })
  const sell = useMutation({
    mutationFn: () => api<ListingDetailData>('POST', `/listings/${listing.id}/sell`, { buyerId: buyer }),
    onSuccess: done,
  })

  if (!open) return null
  return (
    <section aria-label="Acciones del vendedor" className="space-y-2 rounded-xl border border-slate-200 bg-white p-3">
      <h2 className="font-semibold">Administra tu publicación</h2>
      <div className="flex flex-wrap gap-2">
        {listing.status === 'active' ? (
          <Button variant="secondary" onClick={() => act.mutate('reserve')}>Apartar</Button>
        ) : (
          <Button variant="secondary" onClick={() => act.mutate('reactivate')}>Reactivar</Button>
        )}
        <Button onClick={() => setSelling(true)}>Marcar vendida</Button>
        <Button variant="secondary" onClick={() => act.mutate('close')}>Cerrar sin venta</Button>
      </div>
      {listing.status === 'active' && <PromoteListingDialog listingId={listing.id} />}

      {selling && (
        <div role="dialog" aria-label="Marcar vendida" className="space-y-2 rounded-lg bg-slate-50 p-3">
          {convs.data && convs.data.length === 0 ? (
            <p className="text-sm text-slate-600">Nadie te ha escrito por esta publicación. Si la vendiste por fuera, ciérrala sin venta.</p>
          ) : (
            <>
              <label className="block text-sm font-medium" htmlFor="buyer">¿Quién la compró?</label>
              <select id="buyer" value={buyer} onChange={(e) => setBuyer(e.target.value)} className="min-h-11 w-full rounded-lg border border-slate-300 bg-white px-3">
                <option value="">Elige al comprador</option>
                {convs.data?.map((c) => (
                  <option key={c.counterpart.id} value={c.counterpart.id}>{c.counterpart.displayName}</option>
                ))}
              </select>
              <div className="flex gap-2">
                <Button disabled={!buyer || sell.isPending} onClick={() => sell.mutate()}>Confirmar venta</Button>
                <Button variant="secondary" onClick={() => setSelling(false)}>Cancelar</Button>
              </div>
            </>
          )}
        </div>
      )}
      <FormError error={act.error ?? sell.error} />
    </section>
  )
}
