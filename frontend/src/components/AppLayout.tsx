import { NavLink, Outlet } from 'react-router-dom'
import { useSession } from '../features/auth/useSession'
import { useRealtime, useUnreadCount } from '../features/chat/useChat'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { get } from '../api/client'
import { RateLimitNotice } from './RateLimitNotice'
import { VerifyEmailBanner } from './VerifyEmailBanner'

interface Item {
  to: string
  label: string
  icon: string
  badge?: number
}

export function AppLayout() {
  const { me } = useSession()
  const verified = !!me?.emailVerified
  useRealtime(verified)
  const unread = useUnreadCount(verified)
  const pending = useQuery({ queryKey: ['pending-ratings'], queryFn: () => get<unknown[]>('/me/pending-ratings'), enabled: verified })
  const items: Item[] = [{ to: '/', label: 'Explorar', icon: '🔍' }]
  if (me?.role !== 'shop' && me?.role !== 'admin') items.push({ to: '/publicar', label: 'Publicar', icon: '➕' })
  if (me) items.push({ to: '/mensajes', label: 'Mensajes', icon: '💬', badge: unread })
  if (me?.role === 'admin') items.push({ to: '/admin', label: 'Admin', icon: '🛡️' })
  items.push(me ? { to: '/cuenta', label: 'Mi cuenta', icon: '👤' } : { to: '/entrar', label: 'Entrar', icon: '👤' })

  return (
    <div className="min-h-screen">
      <header className="sticky top-0 z-10 border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
          <NavLink to="/" className="text-lg font-bold text-brand-700">
            🚲 Mercadito Biker
          </NavLink>
          <nav className="hidden gap-1 md:flex" aria-label="Principal">
            {items.map((i) => (
              <NavLink
                key={i.to}
                to={i.to}
                end={i.to === '/'}
                className={({ isActive }) =>
                  `relative rounded-lg px-3 py-2 text-sm font-medium ${isActive ? 'bg-brand-50 text-brand-700' : 'text-slate-600 hover:bg-slate-100'}`
                }
              >
                {i.label}
                {!!i.badge && (
                  <span className="ml-1 rounded-full bg-red-600 px-1.5 text-xs text-white">{i.badge}</span>
                )}
              </NavLink>
            ))}
          </nav>
        </div>
        {me?.role === 'shop' && me.status === 'pending_review' && (
          <p role="status" className="bg-amber-100 px-4 py-2 text-center text-sm text-amber-900">
            Tu cuenta está en revisión. El administrador debe aprobarla para que puedas chatear y promocionarte.
          </p>
        )}
      </header>

      {me && !verified && <VerifyEmailBanner email={me.email} />}

      <RateLimitNotice />

      {!!pending.data?.length && (
        <p role="status" className="bg-brand-50 px-4 py-2 text-center text-sm text-brand-800">
          Tienes {pending.data.length} {pending.data.length === 1 ? 'calificación pendiente' : 'calificaciones pendientes'}.{' '}
          <Link to="/calificaciones" className="font-semibold underline">Calificar ahora</Link>
        </p>
      )}

      <main className="pb-safe mx-auto max-w-5xl px-4 py-4 md:pb-8">
        <Outlet />
      </main>

      <nav
        aria-label="Navegación móvil"
        className="fixed inset-x-0 bottom-0 z-10 flex border-t border-slate-200 bg-white pb-[env(safe-area-inset-bottom)] md:hidden"
      >
        {items.map((i) => (
          <NavLink
            key={i.to}
            to={i.to}
            end={i.to === '/'}
            className={({ isActive }) =>
              `relative flex min-h-14 flex-1 flex-col items-center justify-center text-xs ${isActive ? 'font-semibold text-brand-700' : 'text-slate-500'}`
            }
          >
            <span aria-hidden className="text-lg">
              {i.icon}
            </span>
            {i.label}
            {!!i.badge && (
              <span className="absolute right-1/4 top-1 rounded-full bg-red-600 px-1.5 text-[10px] text-white">
                {i.badge}
              </span>
            )}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
