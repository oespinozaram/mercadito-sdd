import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { del, get, patch, post, put } from '../../api/client'
import type { Zone } from '../../api/types'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { TextField } from '../../components/ui/TextField'

export function ZonesPage() {
  const qc = useQueryClient()
  const zones = useQuery({ queryKey: ['admin', 'zones'], queryFn: () => get<Zone[]>('/admin/zones') })
  const [name, setName] = useState('')
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['admin', 'zones'] })
    qc.invalidateQueries({ queryKey: ['zones'] })
  }
  const create = useMutation({
    mutationFn: () => post('/admin/zones', { name }),
    onSuccess: () => {
      setName('')
      refresh()
    },
  })
  const toggle = useMutation({
    mutationFn: (z: Zone) => patch(`/admin/zones/${z.id}`, { active: !z.active }),
    onSuccess: refresh,
  })
  const remove = useMutation({ mutationFn: (z: Zone) => del(`/admin/zones/${z.id}`), onSuccess: refresh })
  const neighbors = useMutation({
    mutationFn: ({ z, ids }: { z: Zone; ids: number[] }) => put(`/admin/zones/${z.id}/neighbors`, { neighborIds: ids }),
    onSuccess: refresh,
  })

  return (
    <section>
      <form
        className="mb-4 flex items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate()
        }}
      >
        <TextField
          className="flex-1"
          label="Nueva zona (municipio o ciudad)"
          value={name}
          onChange={(e) => setName(e.target.value)}
          error={fieldError(create.error, 'name')}
        />
        <Button type="submit" disabled={create.isPending}>
          Agregar
        </Button>
      </form>
      <FormError error={toggle.error ?? remove.error ?? neighbors.error} />

      <ul className="space-y-3">
        {zones.data?.map((z) => (
          <li key={z.id} className="rounded-xl border border-slate-200 bg-white p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <span className="font-semibold">{z.name}</span>{' '}
                <Badge tone={z.active ? 'green' : 'slate'}>{z.active ? 'Activa' : 'Desactivada'}</Badge>
                <span className="ml-2 text-xs text-slate-500">{z.userCount ?? 0} usuarios</span>
              </div>
              <div className="flex gap-2">
                <Button variant="secondary" onClick={() => toggle.mutate(z)}>
                  {z.active ? 'Desactivar' : 'Activar'}
                </Button>
                <Button variant="danger" onClick={() => remove.mutate(z)}>
                  Borrar
                </Button>
              </div>
            </div>
            <fieldset className="mt-3">
              <legend className="text-sm font-medium text-slate-700">Zonas vecinas</legend>
              <div className="mt-1 flex flex-wrap gap-3">
                {zones.data
                  .filter((o) => o.id !== z.id)
                  .map((o) => (
                    <label key={o.id} className="flex items-center gap-1.5 text-sm">
                      <input
                        type="checkbox"
                        checked={z.neighborIds.includes(o.id)}
                        onChange={(e) =>
                          neighbors.mutate({
                            z,
                            ids: e.target.checked ? [...z.neighborIds, o.id] : z.neighborIds.filter((i) => i !== o.id),
                          })
                        }
                      />
                      {o.name}
                    </label>
                  ))}
                {zones.data.length < 2 && <span className="text-sm text-slate-500">Da de alta otra zona para relacionarlas.</span>}
              </div>
            </fieldset>
          </li>
        ))}
      </ul>
    </section>
  )
}
