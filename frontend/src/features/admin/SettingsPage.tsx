import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, put } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { TextArea } from '../../components/ui/TextArea'
import { TextField } from '../../components/ui/TextField'
import { pesosToCents } from '../../lib/format'

interface S {
  minEndorsements: number
  listingPromoPriceCents: number
  shopPromoMonthlyPriceCents: number
  paymentInstructions: string
}

function Form({ s }: { s: S }) {
  const qc = useQueryClient()
  const [f, setF] = useState({
    min: String(s.minEndorsements),
    listing: String(s.listingPromoPriceCents / 100),
    shop: String(s.shopPromoMonthlyPriceCents / 100),
    text: s.paymentInstructions,
  })
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })
  const save = useMutation({
    mutationFn: () => put<S>('/admin/settings', {
      minEndorsements: Number(f.min),
      listingPromoPriceCents: pesosToCents(f.listing),
      shopPromoMonthlyPriceCents: pesosToCents(f.shop),
      paymentInstructions: f.text,
    }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin', 'settings'] }),
  })
  return (
    <form
      className="max-w-lg space-y-3"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <TextField label="Avales necesarios para publicar" type="number" min={1} max={20} value={f.min} onChange={set('min')} error={fieldError(save.error, 'minEndorsements')} hint="Aplica a partir de ahora; no recalcula a quien ya está desbloqueado." />
      <TextField label="Promocionar una publicación (30 días), en MXN" inputMode="decimal" value={f.listing} onChange={set('listing')} error={fieldError(save.error, 'listingPromoPriceCents')} />
      <TextField label="Promoción de tienda, por mes, en MXN" inputMode="decimal" value={f.shop} onChange={set('shop')} error={fieldError(save.error, 'shopPromoMonthlyPriceCents')} />
      <TextArea label="Instrucciones de pago" value={f.text} onChange={set('text')} error={fieldError(save.error, 'paymentInstructions')} />
      <FormError error={save.error} />
      {save.isSuccess && <p role="status" className="text-sm text-green-700">Configuración guardada.</p>}
      <Button type="submit" disabled={save.isPending}>Guardar</Button>
    </form>
  )
}

export function SettingsPage() {
  const q = useQuery({ queryKey: ['admin', 'settings'], queryFn: () => get<S>('/admin/settings') })
  return q.data ? <Form key={JSON.stringify(q.data)} s={q.data} /> : <p className="text-slate-500">Cargando…</p>
}
