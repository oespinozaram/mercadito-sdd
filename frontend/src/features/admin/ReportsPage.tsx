import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { FormError } from '../../components/ui/FormError'
import { formatDateTime } from '../../lib/format'

interface Report {
  id: string
  reporterName: string
  targetType: 'listing' | 'user'
  targetId: string
  targetLabel: string
  reason: string
  status: string
  resolution: string | null
  createdAt: string
}

const RES_LABEL: Record<string, string> = { confirmed_fraud: 'Estafa confirmada', confirmed_other: 'Otro confirmado', dismissed: 'Descartado' }

export function ReportsPage() {
  const qc = useQueryClient()
  const [status, setStatus] = useState<'open' | 'resolved'>('open')
  const list = useQuery({ queryKey: ['admin', 'reports', status], queryFn: () => get<Report[]>(`/admin/reports?status=${status}`) })
  const refresh = () => qc.invalidateQueries({ queryKey: ['admin'] })
  const resolve = useMutation({ mutationFn: ({ id, resolution }: { id: string; resolution: string }) => post(`/admin/reports/${id}/resolve`, { resolution }), onSuccess: refresh })
  const hide = useMutation({ mutationFn: (id: string) => post(`/admin/listings/${id}/hide`), onSuccess: refresh })
  const suspend = useMutation({ mutationFn: (id: string) => post(`/admin/users/${id}/suspend`), onSuccess: refresh })

  return (
    <section className="space-y-3">
      <div className="flex gap-2">
        {(['open', 'resolved'] as const).map((s) => (
          <button key={s} onClick={() => setStatus(s)} aria-pressed={status === s} className={`rounded-full px-4 py-1.5 text-sm ${status === s ? 'bg-brand-700 text-white' : 'border border-slate-300 bg-white'}`}>
            {s === 'open' ? 'Abiertos' : 'Resueltos'}
          </button>
        ))}
      </div>
      <FormError error={resolve.error ?? hide.error ?? suspend.error} />
      {list.data?.length === 0 && <EmptyState title="No hay reportes" />}
      <ul className="space-y-3">
        {list.data?.map((r) => (
          <li key={r.id} className="space-y-2 rounded-xl border border-slate-200 bg-white p-3 text-sm">
            <div className="flex flex-wrap items-center gap-2">
              <Badge tone="amber">{r.targetType === 'listing' ? 'Publicación' : 'Perfil'}</Badge>
              <Link className="font-semibold text-brand-700" to={r.targetType === 'listing' ? `/publicacion/${r.targetId}` : `/admin/usuarios/${r.targetId}`}>{r.targetLabel}</Link>
              <span className="text-xs text-slate-500">{formatDateTime(r.createdAt)} · de {r.reporterName}</span>
            </div>
            <p>{r.reason}</p>
            {r.status === 'open' ? (
              <div className="flex flex-wrap gap-2">
                {r.targetType === 'listing' && <Button variant="secondary" onClick={() => hide.mutate(r.targetId)}>Ocultar publicación</Button>}
                {r.targetType === 'user' && <Button variant="danger" onClick={() => suspend.mutate(r.targetId)}>Suspender cuenta</Button>}
                {Object.entries(RES_LABEL).map(([k, v]) => (
                  <Button key={k} variant="ghost" onClick={() => resolve.mutate({ id: r.id, resolution: k })}>{v}</Button>
                ))}
              </div>
            ) : (
              <Badge tone="green">{RES_LABEL[r.resolution ?? ''] ?? 'Resuelto'}</Badge>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
