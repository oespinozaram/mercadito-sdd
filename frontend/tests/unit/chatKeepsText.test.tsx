import { QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { RateLimitNotice } from '../../src/components/RateLimitNotice'
import { ConversationPage } from '../../src/features/chat/ConversationPage'
import { createQueryClient } from '../../src/lib/queryClient'
import { clearRateLimited } from '../../src/lib/rateLimit'

const MSG = 'Estás haciendo demasiadas acciones muy rápido. Espera un momento e inténtalo de nuevo.'

function reply(status: number, body?: unknown) {
  return Promise.resolve({
    status,
    ok: status >= 200 && status < 300,
    text: () => Promise.resolve(body === undefined ? '' : JSON.stringify(body)),
  } as Response)
}

// Simula la API: sesión, conversación y un envío rechazado por el límite general.
function fakeApi(url: string, init?: RequestInit) {
  const method = init?.method ?? 'GET'
  if (url.endsWith('/auth/me')) return reply(200, { id: 'u1', role: 'rider', displayName: 'Ana' })
  if (url.endsWith('/conversations/c1') && method === 'GET') {
    return reply(200, {
      id: 'c1',
      readOnly: false,
      counterpart: { id: 'u2', displayName: 'Beto' },
      listing: { id: 'l1', title: 'Cadena Shimano 11v', priceCents: 45000 },
    })
  }
  if (url.endsWith('/conversations/c1/messages') && method === 'GET') return reply(200, [])
  if (url.endsWith('/conversations/c1/read')) return reply(204)
  if (url.endsWith('/conversations/c1/messages') && method === 'POST') {
    return reply(429, { error: { code: 'TOO_MANY_REQUESTS', message: MSG, retryAfter: 20 } })
  }
  return reply(404, { error: { code: 'NOT_FOUND', message: 'No encontramos lo que buscas.' } })
}

describe('chat ante un 429 (FR-017)', () => {
  afterEach(() => {
    clearRateLimited()
    vi.unstubAllGlobals()
  })

  it('conserva lo escrito y muestra un solo aviso', async () => {
    vi.stubGlobal('fetch', vi.fn(fakeApi))
    Element.prototype.scrollIntoView = vi.fn() // jsdom no lo implementa
    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={['/mensajes/c1']}>
          <RateLimitNotice />
          <Routes>
            <Route path="/mensajes/:id" element={<ConversationPage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )

    const input = await screen.findByLabelText('Escribe un mensaje')
    fireEvent.change(input, { target: { value: 'Hola, ¿sigue disponible?' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enviar' }))

    await waitFor(() =>
      expect(screen.getByRole('status')).toHaveTextContent('Podrás continuar en 20 segundos.'),
    )
    expect(input).toHaveValue('Hola, ¿sigue disponible?')
    expect(screen.getAllByText(new RegExp(MSG.slice(0, 30)))).toHaveLength(1)
  })
})
