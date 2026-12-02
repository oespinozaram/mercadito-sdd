import { QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ResendVerification } from '../../src/features/auth/ResendVerification'
import { VerifyEmailPage } from '../../src/features/auth/VerifyEmailPage'
import { createQueryClient } from '../../src/lib/queryClient'

const INVALID = 'Este enlace de verificación ya no sirve. Entra a tu cuenta y pide uno nuevo.'

function reply(status: number, body?: unknown) {
  return Promise.resolve({
    status,
    ok: status >= 200 && status < 300,
    text: () => Promise.resolve(body === undefined ? '' : JSON.stringify(body)),
  } as Response)
}

function open(path: string, confirm: () => Promise<Response>) {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>((url) =>
    url.endsWith('/auth/verification/confirm')
      ? confirm()
      : reply(401, { error: { code: 'AUTH_REQUIRED', message: 'Inicia sesión para continuar.' } }),
  )
  vi.stubGlobal('fetch', fetchMock)
  render(
    <QueryClientProvider client={createQueryClient()}>
      <MemoryRouter initialEntries={[path]}>
        <VerifyEmailPage />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return fetchMock
}

function openResend(response: () => Promise<Response>) {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(response)
  vi.stubGlobal('fetch', fetchMock)
  render(
    <QueryClientProvider client={createQueryClient()}>
      <ResendVerification />
    </QueryClientProvider>,
  )
  fireEvent.click(screen.getByRole('button', { name: 'Reenviar correo' }))
  return fetchMock
}

describe('ResendVerification (spec 003, Historia 4)', () => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it('confirma el envío', async () => {
    const m = openResend(() => reply(204))
    expect(await screen.findByText(/te enviamos un enlace nuevo/)).toBeInTheDocument()
    expect(m).toHaveBeenCalledWith(
      '/api/v1/auth/verification/resend',
      expect.objectContaining({ method: 'POST' }),
    )
  })

  it.each([
    [1200, 'en 20 minutos'],
    [82_800, 'en 23 horas'],
  ])('con límite de %i s muestra cuánto esperar', async (retryAfter, wait) => {
    openResend(() =>
      reply(429, { error: { code: 'RATE_LIMITED', message: 'Demasiados intentos.', retryAfter } }),
    )
    expect(
      await screen.findByText(`Demasiados intentos. Podrás intentarlo de nuevo ${wait}.`),
    ).toBeInTheDocument()
  })
})

const confirmCalls = (m: ReturnType<typeof open>) =>
  m.mock.calls.filter(([u]) => u.endsWith('/auth/verification/confirm'))
const press = () => fireEvent.click(screen.getByRole('button', { name: 'Verificar mi correo' }))

describe('VerifyEmailPage (spec 003, Historia 1)', () => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it('abrir el enlace no verifica: hace falta el botón', async () => {
    const m = open('/verificar?token=abc', () => reply(200, { alreadyVerified: false }))
    expect(screen.getByRole('button', { name: 'Verificar mi correo' })).toBeInTheDocument()
    expect(confirmCalls(m)).toHaveLength(0)
    press()
    expect(await screen.findByText(/Tu correo quedó verificado/)).toBeInTheDocument()
    expect(confirmCalls(m)).toHaveLength(1)
    expect(confirmCalls(m)[0][1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ token: 'abc' }),
    })
  })

  it('avisa si ya estaba verificado', async () => {
    open('/verificar?token=abc', () => reply(200, { alreadyVerified: true }))
    press()
    expect(await screen.findByText(/Tu correo ya estaba verificado/)).toBeInTheDocument()
  })

  it('explica que el enlace no sirve y cómo pedir otro', async () => {
    open('/verificar?token=abc', () =>
      reply(400, { error: { code: 'VERIFICATION_LINK_INVALID', message: INVALID } }),
    )
    press()
    expect(await screen.findByText(INVALID)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Pedir un enlace nuevo' })).toHaveAttribute(
      'href',
      '/verifica-tu-correo',
    )
  })

  it('sin token muestra el mismo aviso, sin botón', () => {
    const m = open('/verificar', () => reply(200, { alreadyVerified: false }))
    expect(screen.getByText(INVALID)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Verificar mi correo' })).not.toBeInTheDocument()
    expect(confirmCalls(m)).toHaveLength(0)
  })
})
