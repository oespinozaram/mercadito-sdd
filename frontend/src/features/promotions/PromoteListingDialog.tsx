import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { formatMXN } from '../../lib/format'

interface PaymentInfo {
  listingPromoPriceCents: number
  paymentInstructions: string
}

/** Solicita promocionar una publicación por 30 días; el pago se hace fuera de la app (FR-040). */
export function PromoteListingDialog({ listingId }: { listingId: string }) {
  const [open, setOpen] = useState(false)
  const info = useQuery({ queryKey: ['payment-info'], queryFn: () => get<PaymentInfo>('/payment-info'), enabled: open })
  const request = useMutation({ mutationFn: () => post(`/listings/${listingId}/promotion-requests`) })

  if (!open) return <Button variant="ghost" onClick={() => setOpen(true)}>⭐ Promocionar por 30 días</Button>
  return (
    <div role="dialog" aria-label="Promocionar publicación" className="space-y-2 rounded-lg bg-amber-50 p-3 text-sm">
      {request.isSuccess ? (
        <p role="status" className="text-green-800">Solicitud enviada. Queda “Pendiente de pago” hasta que el administrador confirme tu pago y la active.</p>
      ) : (
        <>
          <p>Tu publicación aparecerá primero en las búsquedas que coincidan, durante 30 días, sin renovación automática.</p>
          {info.data && (
            <>
              <p className="text-base font-bold">{formatMXN(info.data.listingPromoPriceCents)}</p>
              <p className="whitespace-pre-line text-slate-700">{info.data.paymentInstructions}</p>
            </>
          )}
          <FormError error={request.error} />
          <div className="flex gap-2">
            <Button disabled={request.isPending} onClick={() => request.mutate()}>Solicitar promoción</Button>
            <Button variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
          </div>
        </>
      )}
    </div>
  )
}
