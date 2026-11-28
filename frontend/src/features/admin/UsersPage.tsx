import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { Pagination } from '../../components/ui/Pagination'
import { Select } from '../../components/ui/Select'

export interface UserRow {
  id: string
  email: string
  role: string
  status: string
  unlockStatus: string
  zoneName: string | null
  name: string | null
}

const STATUS_LABEL: Record<string, string> = { active: 'Activa', pending_review: 'En revisión', rejected: 'Rechazada', suspended: 'Suspendida' }
const UNLOCK_LABEL: Record<string, string> = { locked: 'Bloqueado', endorsements: 'Por avales', admin: 'Por administrador', revoked: 'Revocado' }

export function UsersPage() {
  const qc = useQueryClient()
  const [q, setQ] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const list = useQuery({
    queryKey: ['admin', 'users', q, role, status, page],
    queryFn: () => get<{ items: UserRow[]; page: number; pageSize: number; total: number }>(`/admin/users?q=${encodeURIComponent(q)}&role=${role}&status=${status}&page=${page}`),
  })
  const refresh = () => qc.invalidateQueries({ queryKey: ['admin', 'users'] })
  const unlock = useMutation({ mutationFn: ({ id, action }: { id: string; action: string }) => post(`/admin/users/${id}/unlock`, { action }), onSuccess: refresh })
  const shop = useMutation({ mutationFn: ({ id, action }: { id: string; action: string }) => post(`/admin/shops/${id}/${action}`), onSuccess: refresh })

  return (
    <section className="space-y-3">
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
        <input aria-label="Buscar usuario" placeholder="Buscar por nombre o correo" value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }} className="min-h-11 rounded-lg border border-slate-300 px-3" />
        <Select label="Tipo" value={role} onChange={(e) => { setRole(e.target.value); setPage(1) }} options={[{ value: '', label: 'Todos' }, { value: 'rider', label: 'Ciclistas y mecánicos' }, { value: 'shop', label: 'Tiendas' }]} />
        <Select label="Estado" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1) }} options={[{ value: '', label: 'Todos' }, { value: 'pending_review', label: 'Tiendas en revisión' }, { value: 'suspended', label: 'Suspendidas' }, { value: 'active', label: 'Activas' }]} />
      </div>
      <FormError error={unlock.error ?? shop.error} />
      <ul className="space-y-2">
        {list.data?.items.map((u) => (
          <li key={u.id} className="rounded-xl border border-slate-200 bg-white p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="min-w-0">
                <Link to={`/admin/usuarios/${u.id}`} className="font-semibold text-brand-700">{u.name ?? u.email}</Link>
                <p className="truncate text-xs text-slate-500">{u.email} · {u.zoneName ?? 'Sin zona'}</p>
                <div className="mt-1 flex flex-wrap gap-1">
                  <Badge>{u.role === 'shop' ? 'Tienda' : u.role === 'admin' ? 'Administrador' : 'Ciclista/Mecánico'}</Badge>
                  <Badge tone={u.status === 'active' ? 'green' : u.status === 'pending_review' ? 'amber' : 'red'}>{STATUS_LABEL[u.status]}</Badge>
                  {u.role === 'rider' && <Badge tone="brand">{UNLOCK_LABEL[u.unlockStatus]}</Badge>}
                </div>
              </div>
              <div className="flex flex-wrap gap-2">
                {u.role === 'rider' && (
                  <>
                    <Button variant="secondary" onClick={() => unlock.mutate({ id: u.id, action: 'grant' })}>Desbloquear</Button>
                    <Button variant="secondary" onClick={() => unlock.mutate({ id: u.id, action: 'revoke' })}>Revocar</Button>
                    <Button variant="ghost" onClick={() => unlock.mutate({ id: u.id, action: 'reset' })}>Restablecer</Button>
                  </>
                )}
                {u.role === 'shop' && u.status === 'pending_review' && (
                  <>
                    <Button onClick={() => shop.mutate({ id: u.id, action: 'approve' })}>Aprobar</Button>
                    <Button variant="danger" onClick={() => shop.mutate({ id: u.id, action: 'reject' })}>Rechazar</Button>
                  </>
                )}
              </div>
            </div>
          </li>
        ))}
      </ul>
      {list.data && <Pagination page={list.data.page} pageSize={list.data.pageSize} total={list.data.total} onChange={setPage} />}
    </section>
  )
}
