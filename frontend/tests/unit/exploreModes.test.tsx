import { QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AppLayout } from '../../src/components/AppLayout'
import { VerifiedOnly } from '../../src/features/auth/guards'
import { ExplorePage } from '../../src/features/explore/ExplorePage'
import { createQueryClient } from '../../src/lib/queryClient'

type MeStub = { emailVerified: boolean } | null

const ZONES = [
  { id: 1, name: 'Tepic', active: true, neighborIds: [2] },
  { id: 2, name: 'Xalisco', active: true, neighborIds: [1] },
]
const LISTING = {
  id: 'l1',
  title: 'Cadena Shimano',
  priceCents: 45000,
  zone: { id: 1, name: 'Tepic' },
  publishedAt: '2026-11-26T12:00:00Z',
  thumbUrl: '',
  isPromoted: false,
}

function reply(status: number, body?: unknown) {
  return Promise.resolve({
    status,
    ok: status >= 200 && status < 300,
    text: () => Promise.resolve(body === undefined ? '' : JSON.stringify(body)),
  } as Response)
}

function open(path: string, me: MeStub) {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>((url) => {
    if (url.endsWith('/auth/me')) {
      return me
        ? reply(200, {
            id: 'u1',
            email: 'ana@test.mx',
            role: 'rider',
            status: 'active',
            zone: { id: 1, name: 'Tepic' },
            ...me,
          })
        : reply(401, { error: { code: 'AUTH_REQUIRED', message: 'Inicia sesión para continuar.' } })
    }
    if (url.includes('/listings?'))
      return reply(200, { items: [LISTING], page: 1, pageSize: 20, total: 45, shopPromotions: [] })
    if (url.includes('/zones')) return reply(200, ZONES)
    if (url.endsWith('/me/unread-count')) return reply(200, { conversationsWithUnread: 0 })
    return reply(200, [])
  })
  vi.stubGlobal('fetch', fetchMock)
  vi.stubGlobal(
    'WebSocket',
    vi.fn(function () {
      return { close: () => undefined }
    }),
  )
  render(
    <QueryClientProvider client={createQueryClient()}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route element={<AppLayout />}>
            <Route index element={<ExplorePage />} />
            <Route element={<VerifiedOnly />}>
              <Route path="publicar" element={<p>Pantalla de publicar</p>} />
            </Route>
          </Route>
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return fetchMock
}

const urls = (m: ReturnType<typeof open>, part: string) =>
  m.mock.calls.map(([u]) => u).filter((u) => u.includes(part))

describe('explorar según la cuenta (spec 003, Historia 2)', () => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it('verificada: buscador, filtro y resultados de su zona y vecinas', async () => {
    const m = open('/', { emailVerified: true })
    expect(await screen.findByRole('search')).toBeInTheDocument()
    expect(await screen.findByText('Cadena Shimano')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Zonas' })).toBeInTheDocument()
    expect(urls(m, '/listings?')).toEqual(['/api/v1/listings?zones=1,2&q=&page=1'])
    expect(screen.queryByText(/Verifica tu correo/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Reenviar correo' })).not.toBeInTheDocument()
  })

  it('sin verificar: listado con páginas, sin buscador ni filtro, y el aviso', async () => {
    const m = open('/?page=2', { emailVerified: false })
    expect(await screen.findByText('Cadena Shimano')).toBeInTheDocument()
    expect(urls(m, '/listings?')).toEqual(['/api/v1/listings?page=2'])
    expect(screen.queryByRole('search')).not.toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Zonas' })).not.toBeInTheDocument()
    expect(screen.getByText(/Verifica tu correo para buscar/)).toBeInTheDocument()
    expect(screen.getAllByText('ana@test.mx').length).toBeGreaterThan(0)
    // Nada que el servidor rechazaría: ni chat ni calificaciones pendientes.
    expect(urls(m, '/me/')).toEqual([])
    expect(WebSocket).not.toHaveBeenCalled()
  })

  it('visitante: listado sin buscador e invitación a entrar o registrarse', async () => {
    const m = open('/', null)
    expect(await screen.findByText('Cadena Shimano')).toBeInTheDocument()
    expect(urls(m, '/listings?')).toEqual(['/api/v1/listings?page=1'])
    expect(screen.queryByRole('search')).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Crea tu cuenta' })).toHaveAttribute(
      'href',
      '/registro',
    )
  })

  it.each([
    ['/?q=cadena', { emailVerified: false }],
    ['/?zones=1', { emailVerified: false }],
    ['/?q=cadena', null],
    ['/?zones=1', null],
  ] as [string, MeStub][])(
    '%s sin uso completo (%o): no pide resultados y enlaza al listado',
    async (path, me) => {
      const m = open(path, me)
      const link = await screen.findByRole('link', { name: 'Ver todas las publicaciones' })
      expect(link).toHaveAttribute('href', '/')
      expect(urls(m, '/listings')).toEqual([])
    },
  )

  it('pantalla bloqueada: muestra el aviso en lugar de la pantalla', async () => {
    open('/publicar', { emailVerified: false })
    expect(await screen.findByRole('heading', { name: 'Revisa tu correo' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Cerrar sesión' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Reenviar correo' })).toBeInTheDocument()
    expect(screen.queryByText('Pantalla de publicar')).not.toBeInTheDocument()
  })

  it('pantalla protegida: abierta para la verificada', async () => {
    open('/publicar', { emailVerified: true })
    await waitFor(() => expect(screen.getByText('Pantalla de publicar')).toBeInTheDocument())
  })
})
