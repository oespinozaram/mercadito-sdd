import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { apiForm } from '../../api/client'
import { CATEGORIES, CONDITIONS, type ListingDetailData } from '../../api/listings'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { ImagePicker } from '../../components/ui/ImagePicker'
import { Select } from '../../components/ui/Select'
import { TextArea } from '../../components/ui/TextArea'
import { TextField } from '../../components/ui/TextField'
import { pesosToCents } from '../../lib/format'
import { RequireAuth } from '../auth/guards'
import { useSession } from '../auth/useSession'
import { UnlockStatusCard } from '../trust/UnlockStatusCard'

function Form() {
  const nav = useNavigate()
  const qc = useQueryClient()
  const { me } = useSession()
  const [f, setF] = useState({ title: '', description: '', category: 'componente', condition: 'usado', price: '' })
  const [photos, setPhotos] = useState<File[]>([])
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })

  const publish = useMutation({
    mutationFn: () => {
      const form = new FormData()
      form.append('title', f.title)
      form.append('description', f.description)
      form.append('category', f.category)
      form.append('condition', f.condition)
      form.append('priceCents', String(pesosToCents(f.price) || 0))
      photos.forEach((p) => form.append('photos', p))
      return apiForm<ListingDetailData>('POST', '/listings', form)
    },
    onSuccess: (d) => {
      qc.invalidateQueries({ queryKey: ['listings'] })
      nav(`/publicacion/${d.id}`)
    },
  })
  const err = publish.error

  if (me?.role === 'shop') {
    return <p className="rounded-lg bg-amber-50 p-4 text-sm">Las tiendas no pueden publicar piezas a la venta, pero sí promocionar sus servicios.</p>
  }

  return (
    <div className="mx-auto max-w-lg space-y-4">
      <h1 className="text-2xl font-bold">Publicar una pieza</h1>
      <UnlockStatusCard />
      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault()
          publish.mutate()
        }}
      >
        <TextField label="¿Qué vendes?" value={f.title} onChange={set('title')} error={fieldError(err, 'title')} />
        <TextArea label="Descripción" value={f.description} onChange={set('description')} error={fieldError(err, 'description')} />
        <div className="grid grid-cols-2 gap-3">
          <Select label="Categoría" value={f.category} onChange={set('category')} options={CATEGORIES} error={fieldError(err, 'category')} />
          <Select label="Estado" value={f.condition} onChange={set('condition')} options={CONDITIONS} error={fieldError(err, 'condition')} />
        </div>
        <TextField label="Precio (MXN)" inputMode="decimal" value={f.price} onChange={set('price')} error={fieldError(err, 'price')} hint="Por ejemplo: 450 o 1,250.50" />
        <ImagePicker label="Fotos" files={photos} onChange={setPhotos} max={10} error={fieldError(err, 'photos')} />
        <FormError error={err} />
        <Button type="submit" block disabled={publish.isPending}>
          {publish.isPending ? 'Publicando…' : 'Publicar gratis'}
        </Button>
      </form>
    </div>
  )
}

export function PublishPage() {
  return (
    <RequireAuth>
      <Form />
    </RequireAuth>
  )
}
