import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, apiForm, get } from '../../api/client'
import { CATEGORIES, CONDITIONS, type ListingDetailData } from '../../api/listings'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { ImagePicker } from '../../components/ui/ImagePicker'
import { Select } from '../../components/ui/Select'
import { TextArea } from '../../components/ui/TextArea'
import { TextField } from '../../components/ui/TextField'
import { pesosToCents } from '../../lib/format'
import { RequireAuth } from '../auth/guards'

function Form({ d }: { d: ListingDetailData }) {
  const nav = useNavigate()
  const qc = useQueryClient()
  const [f, setF] = useState({ title: d.title, description: d.description, category: d.category, condition: d.condition, price: String(d.priceCents / 100) })
  const [more, setMore] = useState<File[]>([])
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })
  const refresh = (nd: ListingDetailData) => {
    qc.setQueryData(['listing', d.id], nd)
    qc.invalidateQueries({ queryKey: ['listings'] })
  }

  const save = useMutation({
    mutationFn: async () => {
      let nd = await api<ListingDetailData>('PATCH', `/listings/${d.id}`, {
        title: f.title, description: f.description, category: f.category, condition: f.condition,
        priceCents: pesosToCents(f.price) || 0,
      })
      if (more.length) {
        const form = new FormData()
        more.forEach((p) => form.append('photos', p))
        nd = await apiForm<ListingDetailData>('POST', `/listings/${d.id}/photos`, form)
      }
      return nd
    },
    onSuccess: (nd) => {
      refresh(nd)
      nav(`/publicacion/${d.id}`)
    },
  })
  const removePhoto = useMutation({
    mutationFn: (photoId: string) => api<ListingDetailData>('DELETE', `/listings/${d.id}/photos/${photoId}`),
    onSuccess: refresh,
  })
  const err = save.error

  return (
    <div className="mx-auto max-w-lg space-y-4">
      <h1 className="text-2xl font-bold">Editar publicación</h1>
      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault()
          save.mutate()
        }}
      >
        <TextField label="¿Qué vendes?" value={f.title} onChange={set('title')} error={fieldError(err, 'title')} />
        <TextArea label="Descripción" value={f.description} onChange={set('description')} error={fieldError(err, 'description')} />
        <div className="grid grid-cols-2 gap-3">
          <Select label="Categoría" value={f.category} onChange={set('category')} options={CATEGORIES} />
          <Select label="Estado" value={f.condition} onChange={set('condition')} options={CONDITIONS} />
        </div>
        <TextField label="Precio (MXN)" inputMode="decimal" value={f.price} onChange={set('price')} error={fieldError(err, 'price')} />

        <div>
          <span className="mb-1 block text-sm font-medium text-slate-700">Fotos actuales</span>
          <div className="flex flex-wrap gap-2">
            {d.photos.map((p) => (
              <div key={p.id} className="relative h-24 w-24 overflow-hidden rounded-lg border border-slate-200">
                <img src={p.thumbUrl} alt={`Foto ${p.position + 1}`} className="h-full w-full object-cover" />
                {d.photos.length > 1 && (
                  <button type="button" aria-label="Quitar foto" onClick={() => removePhoto.mutate(p.id)} className="absolute right-1 top-1 h-6 w-6 rounded-full bg-black/60 text-xs text-white">
                    ✕
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>
        <ImagePicker label="Agregar fotos" files={more} onChange={setMore} max={10 - d.photos.length} error={fieldError(err, 'photos')} />
        <FormError error={err ?? removePhoto.error} />
        <Button type="submit" block disabled={save.isPending}>
          Guardar cambios
        </Button>
      </form>
    </div>
  )
}

export function EditListingPage() {
  const { id } = useParams()
  const q = useQuery({ queryKey: ['listing', id], queryFn: () => get<ListingDetailData>(`/listings/${id}`) })
  return <RequireAuth>{q.data ? <Form d={q.data} /> : <p className="text-slate-500">Cargando…</p>}</RequireAuth>
}
