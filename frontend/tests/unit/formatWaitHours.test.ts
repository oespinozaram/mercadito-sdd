import { describe, expect, it } from 'vitest'
import { formatWait } from '../../src/lib/format'

// El tope diario de correos de verificación puede pedir esperas largas (spec 003, FR-022).
describe('formatWait con esperas de más de una hora', () => {
  it('hasta 3600 s sigue en minutos', () => {
    expect(formatWait(3600)).toBe('en 60 minutos')
  })

  it('después usa horas, redondeando hacia arriba', () => {
    expect(formatWait(3601)).toBe('en 2 horas')
    expect(formatWait(7200)).toBe('en 2 horas')
    expect(formatWait(82_800)).toBe('en 23 horas')
    expect(formatWait(86_400)).toBe('en 24 horas')
  })
})
