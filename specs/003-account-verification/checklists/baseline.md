# Línea base: feature 003 (T001)

**Fecha**: 2026-12-01 · **Rama**: `003-account-verification`, sobre el commit `a066558` (spec 002), sin
cambios de código.

| Suite | Comando | Resultado | Duración |
|-------|---------|-----------|----------|
| Backend | `cd backend && go test ./...` | 6 paquetes con pruebas, todos pasan (integración: 33.7 s) | 48 s |
| Frontend | `cd frontend && npm test` | 3 archivos, 10 pruebas, todas pasan | 21 s |

**Fallas preexistentes**: ninguna. Los e2e no se corren en la línea base (ver T049).
