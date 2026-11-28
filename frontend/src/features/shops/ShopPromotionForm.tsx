import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiForm, get } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { ImagePicker } from '../../components/ui/ImagePicker'
import { Select } from '../../components/ui/Select'
import { TextArea } from '../../components/ui/TextArea'
import { TextField } from '../../components/ui/TextField'
import { formatMXN } from '../../lib/format'
import { RequireAuth } from '../auth/guards'

interface Info {
  shopPromoMonthlyPriceCents: number
  paymentInstructions: string
}

function Form() {
  const nav = useNavigate()
  const qc = useQueryClient()
  const info = useQuery({ queryKey: ['payment-info'], queryFn: () => get<Info>('/payment-info') })
  const [f, setF] = useState({ title: '', description: '', keywords: '', months: '1' })
  const [image, setImage] = useState<File[]>([])
  const [sent, setSent] = useState(false)
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })
  const total = (info.data?.shopPromoMonthlyPriceCents ?? 0) * Number(f.months)

  const send = useMutation({
    mutationFn: () => {
      const form = new FormData()
      Object.entries(f).forEach(([k, v]) => form.append(k, v))
      if (image[0]) form.append('image', image[0])
      return apiForm('POST', '/shop/promotions', form)
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['promotions'] })
      setSent(true)
    },
  })
  const err = send.error

  if (sent) {
    return (
      <div className="mx-auto max-w-lg space-y-3">
        <p role="status" className="rounded-lg bg-green-50 p-4 text-sm text-green-800">
          Solicitud enviada por {formatMXN(total)}. Queda «Pendiente de pago» hasta que el administrador confirme tu pago.
        </p>
        <p className="whitespace-pre-line rounded-lg bg-amber-50 p-3 text-sm">{info.data?.paymentInstructions}</p>
        <Button onClick={() => nav('/promociones')}>Ver mis promociones</Button>
      </div>
    )
  }
  return (
    <div className="mx-auto max-w-lg space-y-3">
      <h1 className="text-2xl font-bold">Promociona tus servicios</h1>
      <p className="text-sm text-slate-600">Tu promoción aparece aparte de los resultados cuando alguien busca una de tus palabras clave en tu zona.</p>
      <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); send.mutate() }}>
        <TextField label="Título" value={f.title} onChange={set('title')} error={fieldError(err, 'title')} />
        <TextArea label="Descripción" value={f.description} onChange={set('description')} error={fieldError(err, 'description')} />
        <TextField label="Palabras clave" value={f.keywords} onChange={set('keywords')} error={fieldError(err, 'keywords')} hint="Separadas por comas, por ejemplo: cadena, ajuste, transmisión" />
        <ImagePicker label="Imagen" files={image} onChange={setImage} max={1} error={fieldError(err, 'image')} />
        <Select label="Meses a contratar" value={f.months} onChange={set('months')} options={Array.from({ length: 12 }, (_, i) => ({ value: i + 1, label: `${i + 1} ${i === 0 ? 'mes' : 'meses'}` }))} error={fieldError(err, 'months')} />
        <p className="text-lg font-bold">Total: {formatMXN(total)}</p>
        <FormError error={err} />
        <Button type="submit" block disabled={send.isPending}>Solicitar promoción</Button>
      </form>
    </div>
  )
}

export function ShopPromotionForm() {
  return <RequireAuth><Form /></RequireAuth>
}
