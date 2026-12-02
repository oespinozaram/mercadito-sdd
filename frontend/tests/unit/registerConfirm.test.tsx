import { QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactElement } from 'react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { RegisterPage } from '../../src/features/auth/RegisterPage'
import { RegisterShopPage } from '../../src/features/shops/RegisterShopPage'
import { createQueryClient } from '../../src/lib/queryClient'

const MISMATCH = 'Las contraseñas no coinciden.'

function reply(status: number, body?: unknown) {
  return Promise.resolve({
    status,
    ok: status >= 200 && status < 300,
    text: () => Promise.resolve(body === undefined ? '' : JSON.stringify(body)),
  } as Response)
}

function open(
  page: ReactElement,
  register = () => reply(201, { id: 'u1', email: 'ana@test.mx', emailVerified: false }),
) {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>((url) =>
    url.includes('/auth/register/')
      ? register()
      : reply(200, [{ id: 1, name: 'Tepic', active: true, neighborIds: [] }]),
  )
  vi.stubGlobal('fetch', fetchMock)
  render(
    <QueryClientProvider client={createQueryClient()}>
      <MemoryRouter>{page}</MemoryRouter>
    </QueryClientProvider>,
  )
  return () => fetchMock.mock.calls.filter(([u]) => u.includes('/auth/register/'))
}

const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } })

describe.each([
  ['ciclista/mecánico', <RegisterPage />, 'Crear cuenta', 'Nombre'],
  ['tienda', <RegisterShopPage />, 'Registrar tienda', 'Razón social'],
])('confirmar contraseña: %s (spec 003, Historia 3)', (_kind, page, submit, nameLabel) => {
  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
  })

  it.each([['otra-clave-2'], [''], ['clave-segura-1 '], ['Clave-segura-1']])(
    'con confirmación «%s» no se envía y conserva los datos',
    (confirm) => {
      const calls = open(page)
      type(nameLabel, 'Ana Prueba')
      type('Correo electrónico', 'ana@test.mx')
      type('Contraseña', 'clave-segura-1')
      type('Confirmar contraseña', confirm)
      fireEvent.click(screen.getByRole('button', { name: submit }))
      expect(screen.getByText(MISMATCH)).toBeInTheDocument()
      expect(screen.getByLabelText('Confirmar contraseña')).toHaveAttribute('aria-invalid', 'true')
      expect(calls()).toHaveLength(0)
      expect(screen.getByLabelText(nameLabel)).toHaveValue('Ana Prueba')
      expect(screen.getByLabelText('Correo electrónico')).toHaveValue('ana@test.mx')
    },
  )

  it('al corregir, el error desaparece y se envía la confirmación', async () => {
    const calls = open(page)
    type('Contraseña', 'clave-segura-1')
    type('Confirmar contraseña', 'otra')
    fireEvent.click(screen.getByRole('button', { name: submit }))
    expect(screen.getByText(MISMATCH)).toBeInTheDocument()
    type('Confirmar contraseña', 'clave-segura-1')
    fireEvent.click(screen.getByRole('button', { name: submit }))
    await waitFor(() => expect(calls()).toHaveLength(1))
    expect(screen.queryByText(MISMATCH)).not.toBeInTheDocument()
    const body = calls()[0][1]!.body
    const sent =
      body instanceof FormData
        ? body.get('passwordConfirm')
        : JSON.parse(body as string).passwordConfirm
    expect(sent).toBe('clave-segura-1')
  })

  it('muestra junto al campo el error que devuelve la API', async () => {
    open(page, () =>
      reply(400, {
        error: {
          code: 'VALIDATION',
          message: 'Revisa los datos capturados.',
          fields: { passwordConfirm: MISMATCH },
        },
      }),
    )
    type('Contraseña', 'clave-segura-1')
    type('Confirmar contraseña', 'clave-segura-1')
    fireEvent.click(screen.getByRole('button', { name: submit }))
    expect(await screen.findByText(MISMATCH)).toBeInTheDocument()
  })
})
