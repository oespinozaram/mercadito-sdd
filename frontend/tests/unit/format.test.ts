import { describe, expect, it } from 'vitest'
import { formatMXN, formatRelative, formatWait, pesosToCents } from '../../src/lib/format'

describe('formatWait', () => {
  it('dice cuánto falta en segundos o minutos', () => {
    expect(formatWait(1)).toBe('en 1 segundo')
    expect(formatWait(45)).toBe('en 45 segundos')
    expect(formatWait(59)).toBe('en 59 segundos')
    expect(formatWait(60)).toBe('en 1 minuto')
    expect(formatWait(61)).toBe('en 2 minutos')
    expect(formatWait(720)).toBe('en 12 minutos')
  })
  it('no se rompe con valores raros', () => {
    expect(formatWait(0)).toBe('en unos momentos')
    expect(formatWait(-5)).toBe('en unos momentos')
    expect(formatWait(Number.NaN)).toBe('en unos momentos')
  })
})

describe('formatMXN', () => {
  it('da formato mexicano con sufijo MXN', () => {
    expect(formatMXN(125000)).toBe('$1,250.00 MXN')
    expect(formatMXN(45000)).toBe('$450.00 MXN')
    expect(formatMXN(9900)).toBe('$99.00 MXN')
    expect(formatMXN(10000000)).toBe('$100,000.00 MXN')
  })
})

describe('pesosToCents', () => {
  it('convierte lo que escribe la persona', () => {
    expect(pesosToCents('450')).toBe(45000)
    expect(pesosToCents('$1,250.50')).toBe(125050)
    expect(pesosToCents('abc')).toBeNaN()
  })
})

describe('formatRelative', () => {
  it('habla en español', () => {
    const now = new Date('2026-11-26T12:00:00Z')
    expect(formatRelative('2026-11-26T09:00:00Z', now)).toContain('3')
    expect(formatRelative('2026-11-26T11:59:50Z', now)).toBe('hace un momento')
  })
})
