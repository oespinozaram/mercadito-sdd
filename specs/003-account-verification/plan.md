# Implementation Plan: Verificación de la cuenta al registrarse

**Branch**: `003-account-verification` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-account-verification/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Mejora el registro de las specs 001 y 002 en tres partes:

1. **Confirmar la contraseña** en ambos registros, con comparación en la web y en el servidor.
2. **Verificar el correo**: columna `email_verified_at`, un enlace por usuario de 24 h, correo por el
   `mail.Sender` existente, botón de confirmación y reenvío limitado por cuenta, por red y con
   un tope diario de correos. Las cuentas existentes quedan verificadas en la migración.
3. **Uso limitado**: un middleware `RequireVerified` en el grupo de rutas con sesión lo bloquea todo
   por defecto. `GET /listings` sin buscar ni filtrar queda abierto a la cuenta sin verificar (su zona
   y vecinas) y al visitante (todas las zonas).

## Technical Context

**Language/Version**: Go 1.26+ (backend) · TypeScript 5.x / Node.js 24 LTS (frontend). Sin cambios.

**Primary Dependencies**: las de las specs 001 y 002. **No se agregan dependencias.**

**Storage**: PostgreSQL 18, migración `0006` (una columna y una tabla). Redis: contadores
`rl:verify:{userID}`, `rl:verify-ip:{ip}` y `rl:verify-day`.

**Testing**:
- **Integración** (testcontainers): `us11_verification_test.go`, una función por historia de esta
  spec (ver [Structure Decision](#structure-decision)).
- **Unitarias Go**: `config` (tres variables nuevas).
- **Frontend** (Vitest): registro, explorar, verificar, pantallas bloqueadas y `formatWait` en horas.
- **No regresión**: suite de 001 y 002 con los cambios de
  [research.md §12](research.md#12-pruebas-de-specs-anteriores).
- El envío real por Gmail se valida a mano ([quickstart.md](quickstart.md)).

**Target Platform**: igual que 001 y 002. El contrato sirve al cliente móvil futuro.

**Project Type**: aplicación web (API en Go + SPA React en una imagen).

**Performance Goals**: sin metas nuevas. El registro no espera a Gmail. `RequireVerified` no agrega
consultas: el dato viene en la consulta de sesión que ya se hace. La búsqueda conserva la meta de
`perf_search_test.go`.

**Constraints**:
- Las pruebas anteriores no se modifican, salvo las dos excepciones de FR-019.
- El token solo se guarda como hash. El correo y el estado no salen en vistas públicas.
- Textos en español de México. Errores desde el catálogo único.

**Scale/Scope**: ~5,000 usuarios, una instancia. Unos 20 archivos del backend, 12 del frontend, 2 de
despliegue, 2 del arnés, 8 pruebas de integración y el e2e.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Cómo lo cumple el plan | Estado |
|-----------|------------------------|--------|
| **I. Simplicidad ante todo** | Sin dependencias ni paquetes nuevos. Una columna, una tabla de una fila por usuario, un middleware. Se reusan `mail.Sender`, `NewToken`, `httpx.Limit`, `FormError` y `GET /listings`. Lo que agrega algo está en [Complexity Tracking](#complexity-tracking). | ✅ |
| **II. Español de México y MXN** | Textos del correo, errores y pantallas definidos en es-MX en [contracts/api.md](contracts/api.md). Los precios no cambian. | ✅ |
| **III. Cero alcance fantasma** | Cada cambio apunta a un FR (tabla de abajo). Quedan fuera cambiar el correo, insignias, verificación por el administrador, borrado automático y confirmar al restablecer. | ✅ |
| **IV. Verificable por persona no técnica** | [quickstart.md](quickstart.md) son pasos en la app. Solo el vencimiento de 24 h se deja a las pruebas automáticas (nadie espera un día); no es un criterio de éxito. | ✅ |
| **V. Datos con respeto y seguridad** | `passwordConfirm` solo se compara. Token como hash, 24 h y un enlace por usuario. El registro de errores no lleva destinatario ni enlace fuera de desarrollo. El estado no se publica (FR-021). | ✅ |

**Trazabilidad de cambios → requisitos**

| Cambio | FR |
|--------|----|
| `passwordConfirm` en `auth.RegisterRider` y `RegisterShop`; campo en las dos pantallas | FR-001, 002, 003, 004 |
| Migración `0006` | FR-005, 007, 020 |
| `auth/verification.go`: emitir, enviar, confirmar, reenviar | FR-006 a 011 |
| `config.VerifyLimits` y los tres contadores; `formatWait` con horas | FR-010, 022 |
| Pantallas `/verifica-tu-correo` y `/verificar`, aviso fijo | FR-008, 009, 010, 015 |
| `Principal.EmailVerified`, `Me.emailVerified` | FR-005, 016, 017 |
| `RequireVerified`, grupo `account`, rutas de perfil, `/ws` | FR-014, 015, 018 |
| `GET /listings` según quién llama; `Search` sin zonas; `zones.WithNeighbors` | FR-012, 013 |
| `ExplorePage`, `VerifiedOnly`, `ListingDetailPage`, `AppLayout` | FR-012 a 016 |
| Arnés y pruebas adaptadas | FR-019 |
| `PublicUser` y vistas del administrador sin cambios | FR-021 |

**Resultado del gate (antes de Fase 0)**: PASA.

**Re-check después de la Fase 1**: PASA. El diseño no agrega datos personales, y bloquea por defecto
las rutas con sesión que se agreguen en el futuro.

## Project Structure

### Documentation (this feature)

```text
specs/003-account-verification/
├── plan.md              # Este archivo
├── research.md          # Fase 0: 14 decisiones
├── data-model.md        # Fase 1: columna, tabla, estados
├── quickstart.md        # Fase 1: validación por historia
├── contracts/
│   └── api.md           # Rutas, errores, límite, correo y pantallas
├── checklists/
│   ├── requirements.md
│   ├── baseline.md      # T001
│   └── validation.md    # T050
└── tasks.md             # Fase 2 (/speckit-tasks; no lo crea este comando)
```

### Source Code (repository root)

Solo se listan los archivos que cambian (✏️) o se crean (🆕).

```text
backend/
├── migrations/0006_email_verification.sql   🆕
├── internal/
│   ├── config/config.go                     ✏️ VerifyLimits
│   ├── config/config_verify_test.go         🆕
│   ├── platform/mail/mail.go                ✏️ solo el comentario del paquete
│   ├── platform/httpx/
│   │   ├── errors.go                        ✏️ EMAIL_NOT_VERIFIED, VERIFICATION_LINK_INVALID
│   │   └── session.go                       ✏️ Principal.EmailVerified, Lookup, RequireVerified
│   ├── app/app.go                           ✏️ grupo account; RequireVerified en session
│   ├── app/stories.go                       ✏️ pasa account, zones y el límite
│   ├── auth/
│   │   ├── service.go                       ✏️ passwordConfirm; emite el enlace al registrar
│   │   ├── verification.go                  🆕 emitir, enviar, confirmar, reenviar
│   │   └── handler.go                       ✏️ rutas confirm y resend; me y logout en account
│   ├── users/model.go, users/service.go     ✏️ EmailVerifiedAt; Me.emailVerified
│   ├── users/handler.go                     ✏️ RequireVerified en GET /users/:id
│   ├── zones/service.go                     ✏️ WithNeighbors
│   ├── listings/handler.go, search.go       ✏️ RequireVerified en history; reglas de GET /listings
│   ├── listings/service.go                  ✏️ recibe zones.Service
│   ├── ratings/service.go                   ✏️ RequireVerified en GET /users/:id/ratings
│   ├── promotions/handler.go                ✏️ RequireVerified en GET /shops/:id/promotions
│   └── chat/handler.go                      ✏️ ServeWS
└── tests/integration/
    ├── harness_test.go, fixtures_test.go    ✏️ arnés (research.md §12)
    ├── us11_verification_test.go            🆕 Historias 1 a 5
    └── us2, us5, us6, us8, us9, us10,
        perf_search, privacy                 ✏️ solo quién busca (excepción de FR-019)

frontend/
├── src/
│   ├── api/types.ts                         ✏️ Me.emailVerified
│   ├── routes.tsx                           ✏️ dos rutas y VerifiedOnly
│   ├── lib/format.ts                        ✏️ formatWait con horas (solo más de 3600 s)
│   ├── components/AppLayout.tsx             ✏️ aviso fijo; consultas solo con uso completo
│   ├── components/VerifyEmailBanner.tsx     🆕
│   ├── features/auth/
│   │   ├── RegisterPage.tsx                 ✏️ confirmar contraseña; va a /verifica-tu-correo
│   │   ├── guards.tsx                       ✏️ VerifiedOnly
│   │   ├── ResendVerification.tsx           🆕 botón compartido
│   │   ├── VerifyEmailNotice.tsx            🆕
│   │   └── VerifyEmailPage.tsx              🆕
│   ├── features/shops/RegisterShopPage.tsx  ✏️ igual que RegisterPage
│   ├── features/explore/ExplorePage.tsx     ✏️ modo listado
│   └── features/listings/ListingDetailPage.tsx ✏️ botón de chat
└── tests/
    ├── unit/registerConfirm.test.tsx        🆕
    ├── unit/verifyEmail.test.tsx            🆕
    ├── unit/exploreModes.test.tsx           🆕
    ├── unit/formatWaitHours.test.ts         🆕
    └── e2e/core-flows.spec.ts               ✏️ register() y la prueba del visitante

deploy/.env.example, deploy/README.md        ✏️ RATE_LIMIT_VERIFY_* (3 variables)
CLAUDE.md, specs/README.md                   ✏️ correo, límites y estado
```

### Structure Decision

Se mantiene la estructura actual. La verificación vive en `auth`, junto al restablecimiento
(`reset.go`), del que copia la forma. `RequireVerified` va con los demás middlewares de sesión.

La convención pide `tests/integration/usN_*_test.go`, una por historia. Los números 1 a 10 son de la
001, así que las cinco historias de esta spec van en `us11_verification_test.go`, con una función por
historia: comparten los mismos ayudantes y separarlas no aporta.

## Complexity Tracking

| Elemento | Por qué se necesita | Por qué se descarta la alternativa más simple |
|----------|---------------------|-----------------------------------------------|
| Comparar la contraseña en la web **y** en el servidor | El servidor es la garantía (FR-002). La web evita gastar el límite de 20 registros por hora con cada error de dedo | Solo en la web: un cliente móvil lo omite. Solo en el servidor: los 10 intentos de SC-004 consumen la mitad del límite de toda la red |
| `VerifyLimits` aparte de `RateLimits` | Una prueba de la 002 compara esa estructura completa y no se puede modificar | Agregar los campos dentro rompe `TestRateLimitsDefaults` |
| Tres contadores de verificación | FR-010 y FR-022: proteger la cuota de Gmail que también usa la recuperación de contraseña | Solo por cuenta o por red: la verificación puede agotar la cuota ([research.md §7](research.md#7-límite-de-reenvíos)) |
| Arnés que completa `passwordConfirm` y separa los correos de verificación | FR-019: las pruebas de 001 y 002 no cambian | Editar cada prueba que registra o cuenta correos |
| Auxiliar `register()` del e2e, modificada (autorizada, FR-019 b) | La feature cambia el formulario y lo que sigue al registro | Ninguna: no existe forma de conservarla igual |
