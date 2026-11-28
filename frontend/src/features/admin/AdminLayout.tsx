import { NavLink, Outlet } from 'react-router-dom'

const links = [
  { to: '/admin/zonas', label: 'Zonas' },
  { to: '/admin/usuarios', label: 'Usuarios' },
  { to: '/admin/reportes', label: 'Reportes' },
  { to: '/admin/promociones', label: 'Promociones' },
  { to: '/admin/configuracion', label: 'Configuración' },
  { to: '/admin/metricas', label: 'Métricas' },
]

export function AdminLayout() {
  return (
    <div>
      <h1 className="mb-3 text-xl font-bold">Panel de administración</h1>
      <nav aria-label="Administración" className="-mx-4 mb-4 flex gap-2 overflow-x-auto px-4 pb-2">
        {links.map((l) => (
          <NavLink
            key={l.to}
            to={l.to}
            className={({ isActive }) =>
              `whitespace-nowrap rounded-full px-3 py-1.5 text-sm font-medium ${isActive ? 'bg-brand-700 text-white' : 'bg-white text-slate-700 border border-slate-300'}`
            }
          >
            {l.label}
          </NavLink>
        ))}
      </nav>
      <Outlet />
    </div>
  )
}
