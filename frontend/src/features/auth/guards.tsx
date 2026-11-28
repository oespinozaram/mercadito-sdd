import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { useSession } from './useSession'

export function RequireAuth({ children }: { children: ReactNode }) {
  const { me, loading } = useSession()
  const loc = useLocation()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (!me) return <Navigate to={`/entrar?volver=${encodeURIComponent(loc.pathname + loc.search)}`} replace />
  return <>{children}</>
}

export function RequireAdmin({ children }: { children: ReactNode }) {
  const { me, loading } = useSession()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (!me) return <Navigate to="/entrar?volver=/admin" replace />
  if (me.role !== 'admin') return <Navigate to="/" replace />
  return <>{children}</>
}
