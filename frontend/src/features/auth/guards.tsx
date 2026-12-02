import type { ReactNode } from 'react'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { VerifyEmailNotice } from './VerifyEmailNotice'
import { useSession } from './useSession'

export function RequireAuth({ children }: { children: ReactNode }) {
  const { me, loading } = useSession()
  const loc = useLocation()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (!me) return <Navigate to={`/entrar?volver=${encodeURIComponent(loc.pathname + loc.search)}`} replace />
  return <>{children}</>
}

/** Ruta de diseño: con sesión sin verificar muestra el aviso en lugar de la pantalla (spec 003, FR-014). */
export function VerifiedOnly() {
  const { me, loading } = useSession()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (me && !me.emailVerified) return <VerifyEmailNotice email={me.email} />
  return <Outlet />
}

export function RequireAdmin({ children }: { children: ReactNode }) {
  const { me, loading } = useSession()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (!me) return <Navigate to="/entrar?volver=/admin" replace />
  if (me.role !== 'admin') return <Navigate to="/" replace />
  return <>{children}</>
}
