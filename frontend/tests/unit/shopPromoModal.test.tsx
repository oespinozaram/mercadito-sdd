import { QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ShopProfilePage } from '../../src/features/shops/ShopProfilePage'
import { createQueryClient } from '../../src/lib/queryClient'

const SHOP_USER = {
  id: 's1',
  role: 'shop',
  displayName: 'Bici Nayarit',
  zone: { id: 1, name: 'Tepic' },
  ratingAvg: 4.8,
  ratingCount: 5,
  address: 'Av. México 123',
  phone: '3111234567',
}

const SHOP_PROMOS = [
  {
    id: 'p1',
    shop: { id: 's1', businessName: 'Bici Nayarit', zone: { id: 1, name: 'Tepic' } },
    title: 'Ajuste de cadena',
    description: '2x1 en ajuste y lubricación.',
    imageUrl: '/uploads/promo-1.jpg',
  },
  {
    id: 'p2',
    shop: { id: 's1', businessName: 'Bici Nayarit', zone: { id: 1, name: 'Tepic' } },
    title: 'Servicio completo',
    description: 'Revisión general y frenos.',
    imageUrl: '/uploads/promo-2.jpg',
  },
]

function reply(status: number, body: unknown) {
  return Promise.resolve({ status, ok: status < 300, text: () => Promise.resolve(JSON.stringify(body)) } as Response)
}

describe('Modal de imagen de promociones en tienda/:id', () => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it('abre la imagen en un modal al darle click, permite cambiar entre promociones y cerrar el modal', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) => {
        if (url.endsWith('/auth/me'))
          return reply(200, { id: 'u1', email: 'ana@test.mx', role: 'rider', status: 'active', emailVerified: true, zone: { id: 1, name: 'Tepic' } })
        if (url.endsWith('/users/s1')) return reply(200, SHOP_USER)
        if (url.endsWith('/users/s1/ratings')) return reply(200, { items: [] })
        if (url.endsWith('/shops/s1/promotions')) return reply(200, SHOP_PROMOS)
        return reply(200, [])
      }),
    )

    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={['/tienda/s1']}>
          <Routes>
            <Route path="/tienda/:id" element={<ShopProfilePage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )

    const thumb1 = await screen.findByRole('img', { name: 'Imagen de la promoción Ajuste de cadena' })
    const thumb2 = screen.getByRole('img', { name: 'Imagen de la promoción Servicio completo' })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    // Click en la primera miniatura -> abre el modal con la imagen en tamaño real
    fireEvent.click(thumb1)
    const dialog = screen.getByRole('dialog', { name: 'Imagen de la promoción Ajuste de cadena' })
    expect(within(dialog).getByRole('img', { name: 'Ajuste de cadena' })).toHaveAttribute('src', '/uploads/promo-1.jpg')

    // Si hay más promociones, se puede dar click para ver la otra en el modal
    fireEvent.click(within(dialog).getByRole('button', { name: 'Ver promoción Servicio completo' }))
    expect(within(screen.getByRole('dialog')).getByRole('img', { name: 'Servicio completo' })).toHaveAttribute('src', '/uploads/promo-2.jpg')

    // Cerrar el modal
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cerrar' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    // Dar click en otra miniatura de la lista -> abre el modal con esa promoción
    fireEvent.click(thumb2)
    const dialog2 = screen.getByRole('dialog', { name: 'Imagen de la promoción Servicio completo' })
    expect(within(dialog2).getByRole('img', { name: 'Servicio completo' })).toHaveAttribute('src', '/uploads/promo-2.jpg')
  })
})
