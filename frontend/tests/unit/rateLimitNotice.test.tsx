import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../src/api/client'
import { RateLimitNotice } from '../../src/components/RateLimitNotice'
import { handleApiError, shouldRetry } from '../../src/lib/queryClient'
import { clearRateLimited, getSnapshot, notifyRateLimited } from '../../src/lib/rateLimit'

const MSG = 'Estás haciendo demasiadas acciones muy rápido. Espera un momento e inténtalo de nuevo.'

describe('RateLimitNotice', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => {
    cleanup() // sin globals de Vitest, Testing Library no desmonta solo
    act(() => clearRateLimited())
    vi.useRealTimers()
  })

  it('muestra el mensaje con la cuenta regresiva y desaparece al terminar', () => {
    render(<RateLimitNotice />)
    expect(screen.queryByRole('status')).toBeNull()

    act(() => notifyRateLimited(MSG, 3))
    expect(screen.getByRole('status')).toHaveTextContent(`${MSG} Podrás continuar en 3 segundos.`)

    act(() => vi.advanceTimersByTime(1000))
    expect(screen.getByRole('status')).toHaveTextContent('Podrás continuar en 2 segundos.')

    act(() => vi.advanceTimersByTime(2000))
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('un segundo 429 reinicia la cuenta', () => {
    render(<RateLimitNotice />)
    act(() => notifyRateLimited(MSG, 3))
    act(() => vi.advanceTimersByTime(2000))
    expect(screen.getByRole('status')).toHaveTextContent('en 1 segundo.')

    act(() => notifyRateLimited(MSG, 3))
    expect(screen.getByRole('status')).toHaveTextContent('en 3 segundos.')
  })
})

describe('manejo global de los 429', () => {
  afterEach(() => clearRateLimited())

  it('solo el límite general enciende el aviso global', () => {
    handleApiError(new ApiError(429, 'RATE_LIMITED', 'Demasiados intentos.', {}, 600))
    expect(getSnapshot()).toBeNull()

    handleApiError(new ApiError(429, 'TOO_MANY_REQUESTS', MSG, {}, 20))
    expect(getSnapshot()?.message).toBe(MSG)
  })

  it('no reintenta un 429 y sí otros errores', () => {
    expect(shouldRetry(0, new ApiError(429, 'TOO_MANY_REQUESTS', MSG))).toBe(false)
    expect(shouldRetry(0, new ApiError(500, 'INTERNAL', 'x'))).toBe(true)
    expect(shouldRetry(3, new ApiError(500, 'INTERNAL', 'x'))).toBe(false)
  })
})
