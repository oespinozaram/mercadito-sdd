# Línea base antes de la feature 002

**Commit de referencia**: `6de8f94` (foto de la versión publicada, 2026-11-27)
**Fecha**: 2026-11-28 · **Go**: 1.27.3 · **Node**: 26.13.0

## Pruebas unitarias del backend (sin Docker)

`go test $(go list ./... | grep -v tests/integration)`

| Paquete | Resultado |
|---------|-----------|
| `internal/platform/storage` | ✅ ok |
| `internal/platform/textnorm` | ✅ ok |
| `internal/trust` | ✅ ok |
| Resto | sin archivos de prueba |

## Frontend (Vitest)

`npm test`: **1 archivo, 3 pruebas, todas pasan** (11 s).

## Integración del backend (`tests/integration`, testcontainers)

Docker no estaba en ejecución al empezar. Se midió después sobre el commit `6de8f94`, en un
worktree temporal, así que el resultado corresponde exactamente al código anterior al cambio.

`go test -count=1 -v ./tests/integration/`: **74 pruebas y subpruebas, todas pasan** (14 s).

## Resultado después de la feature 002 (T047)

| Suite | Antes (`6de8f94`) | Después | Notas |
|-------|-------------------|---------|-------|
| Integración Go | 74 ✅ | **87 ✅** | Las 74 de la spec 001 pasan sin modificarlas; +6 `TestSensitiveLimits`, +7 `TestGeneralLimit` |
| Unitarias Go | 3 paquetes ✅ | 5 paquetes ✅ | Nuevos: `config`, `platform/mail` |
| Total `go test -v ./...` | — | **130 PASS, 0 FAIL** | |
| Vitest | 3 ✅ | **10 ✅** | +`formatWait`, `rateLimitNotice`, `chatKeepsText` |
| Playwright e2e (teléfono y escritorio) | — | **4 ✅** | Contra la imagen Docker nueva, en un stack aislado (`-p mb-e2e`, ya eliminado), con los límites por defecto |
| `go vet`, `gofmt`, `tsc -b`, `eslint` | — | ✅ limpios | |
| `golangci-lint` | — | ⚠️ no ejecutado | No está instalado en esta máquina |
| Prettier | 44 archivos ya sin formato en `6de8f94` | Los 5 archivos nuevos formateados | No se reformatearon archivos de la spec 001 (Principio III) |

> **Nota de entorno (Windows):** Vitest falla con "Cannot read properties of undefined (reading
> 'config')" si se ejecuta desde una ruta con la unidad en minúscula (`c:\...`). Desde `C:\...`
> pasa. Es un problema conocido de Vitest/Vite en Windows, no del código.

## Revisión del Principio V (T044)

- `GmailAppPassword` / `GMAIL_APP_PASSWORD` solo aparece en `config.go` (lectura), `main.go`
  (se pasa al `Mailer`) y `mail.go` (`WithPassword`). Los dos `slog.Warn` que la mencionan solo
  nombran la variable, nunca su valor. ✅
- `SMTP` solo aparece en el aviso de compatibilidad (`config.go`), en `WithSMTPAuth` y en la
  documentación de `deploy/README.md`. ✅ (El `deploy/.env` local del dueño aún tiene `SMTP_*`; no
  se modificó por ser un archivo de secretos; la app avisa y las ignora.)
- Con `APP_ENV=staging` y sin Gmail, el registro no contiene el enlace ni el destinatario:
  `mail_test.go › TestMailerWithoutGmailLogsByEnv`. ✅
- Los avisos de envío fallido no contienen destinatario, cuerpo ni contraseña:
  `background_test.go`, `explain_test.go`. ✅

## Revisión del Principio III (T045)

Todos los archivos cambiados figuran en la tabla de trazabilidad de [plan.md](../plan.md). Hay tres
archivos que no estaban en el árbol del plan y tienen origen en un FR:

| Archivo | Origen |
|---------|--------|
| `frontend/src/lib/queryClient.ts` | FR-017 y T040: se separó de `main.tsx` para poder probarlo |
| `backend/internal/platform/mail/mail_test.go` | FR-007 y T044: comprobación automática en lugar de manual |
| `.gitignore` (`*.log`, resultados de Playwright) | Paso de verificación de ignorados de `/speckit-implement` |

Se revirtieron dos efectos secundarios de herramientas: `backend/go.sum` (líneas añadidas por
`go doc`) y `frontend/tsconfig.tsbuildinfo` (regenerado por `tsc -b`).
