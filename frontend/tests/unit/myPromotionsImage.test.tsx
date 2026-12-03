import { QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { MyPromotionsPage } from '../../src/features/promotions/MyPromotionsPage'
import { createQueryClient } from '../../src/lib/queryClient'

const PROMOS = [
  {
    id: 'p1',
    type: 'shop',
    title: 'Ajuste de cadena',
    status: 'active',
    derivedStatus: 'active',
    totalCents: 29900,
    months: 1,
    activatedAt: '2026-12-01T12:00:00Z',
    endsAt: '2026-12-31T12:00:00Z',
    imageUrl: '/uploads/promo.jpg',
  },
  {
    id: 'p2',
    type: 'listing',
    title: 'Cadena Shimano',
    status: 'pending',
    derivedStatus: 'pending',
    totalCents: 4900,
    months: 1,
    activatedAt: null,
    endsAt: null,
  },
]

function reply(status: number, body: unknown) {
  return Promise.resolve({ status, ok: status < 300, text: () => Promise.resolve(JSON.stringify(body)) } as Response)
}

describe('Mis promociones de una tienda', () => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it('muestra la imagen de la promoción de tienda y nada en la de publicación', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) => {
        if (url.endsWith('/auth/me'))
          return reply(200, { id: 's1', email: 'tienda@test.mx', role: 'shop', status: 'active', emailVerified: true, zone: { id: 1, name: 'Tepic' } })
        if (url.endsWith('/me/promotions')) return reply(200, PROMOS)
        return reply(200, [])
      }),
    )
    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter>
          <MyPromotionsPage />
        </MemoryRouter>
      </QueryClientProvider>,
    )
    const img = await screen.findByRole('img', { name: 'Imagen de la promoción Ajuste de cadena' })
    expect(img).toHaveAttribute('src', '/uploads/promo.jpg')
    expect(screen.getByText('Cadena Shimano')).toBeInTheDocument()
    expect(screen.getAllByRole('img')).toHaveLength(1)
  })
})
