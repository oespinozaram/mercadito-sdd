# Implementation Plan: Envío de correo con Gmail y límite de peticiones

**Branch**: `002-gmail-rate-limiting` | **Date**: 2026-11-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-gmail-rate-limiting/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Es una mejora sobre la app de la spec 001, sin cambiar su funcionalidad. Tiene dos partes:

1. **Motor de correo**: el `Mailer` de SMTP genérico se sustituye por uno fijo para Gmail.
   - Se configura con dos variables: `GMAIL_ADDRESS` y `GMAIL_APP_PASSWORD`.
   - Envía por `smtp.gmail.com:587` con STARTTLS obligatorio.
   - Se envuelve en un envío en segundo plano, para que la solicitud de restablecimiento responda
     de inmediato.
   - Cuando falla, registra un motivo legible para el operador.
   - En desarrollo, sin Gmail, el correo se escribe en el registro.
2. **Límites de uso de la API**: se amplía el limitador de ventana fija que ya existe sobre Redis.
   - Ahora devuelve conteo y tiempo restante, y se corrige una carrera con el vencimiento.
   - Se agregan un límite general por cuenta o IP para todo `/api/*` (exista la ruta o no) y `/ws`,
     y límites a registro y recuperación de contraseña. El login pasa a contarse por IP + correo.
   - Los valores tienen en cuenta que los operadores móviles comparten una misma IP pública entre
     muchos clientes ([research.md §10](research.md#10-a-quién-se-le-cuenta-cada-límite)).
   - Respuesta uniforme para cualquier cliente: `429` + `Retry-After` + `error.retryAfter`, y
     encabezados `RateLimit-*` en cada respuesta.
   - Se corrige la detección de la IP real (`TRUSTED_PROXIES`). Hoy se puede falsificar.
   - La web muestra un aviso con cuenta regresiva sin perder lo que el usuario escribió.

## Technical Context

**Language/Version**: Go 1.26+ (backend) · TypeScript 5.x / Node.js 24 LTS (frontend). Sin cambios respecto a la spec 001.

**Primary Dependencies**: las mismas de la spec 001. **No se agregan dependencias.**
- `wneessen/go-mail`: se reutiliza, ahora fijo a Gmail.
- `go-redis/v9`: contadores con `MULTI` + `EXPIRE NX`.
- Gin: `SetTrustedProxies`.
- TanStack Query: `QueryCache` y `MutationCache` con `onError`.

**Storage**: sin cambios en PostgreSQL (ni migraciones ni columnas). Redis guarda los contadores temporales `rl:*` ([data-model.md §4](data-model.md)).

**Testing**:
- **Go**: unitarias nuevas para `config` (validación de Gmail y límites), `mail.Explain` y
  `mail.Background`. El limitador se cubre con las pruebas de integración nuevas
  (`ratelimit_test.go`, con `NewEnvWithConfig`) contra Redis real.
- **Frontend**: Vitest para `formatWait` y para el aviso de límite.
- **No regresión**: toda la suite de la spec 001 pasa sin cambios, salvo el ajuste del arnés
  ([research.md §15](research.md)).
- El envío real a Gmail se valida a mano ([quickstart.md](quickstart.md), Historia 1), porque no se
  automatiza contra un servicio externo.

**Target Platform**: igual que la spec 001: contenedor Linux en VPS (con Caddy) o PaaS. Clientes: navegadores modernos hoy, y un cliente móvil futuro que solo necesita el [contrato de límites](contracts/rate-limits.md).

**Project Type**: Aplicación web (API en Go + SPA React en una sola imagen). Sin cambios.

**Performance Goals** (objetivos orientativos; no se miden en esta feature):
- El limitador agrega **1 ida y vuelta a Redis por petición** (`MULTI` con 3 comandos), con un
  objetivo de menos de 2 ms p95 en la misma red.
- `POST /auth/password/forgot` responde en menos de 300 ms aunque Gmail tarde, porque el envío va
  en segundo plano. T014 comprueba que el envío no bloquea.
- El correo llega en menos de 2 min (SC-002; depende de Gmail).

**Constraints**:
- Ningún secreto en el código. La contraseña de aplicación nunca aparece en el registro.
- Mensajes en español de México.
- Si Redis falla, la app sigue funcionando y deja de limitar (*fail-open*), igual que hoy.
- La IP no se puede falsificar con `X-Forwarded-For` desde fuera de los proxies de confianza.

**Scale/Scope**:
- Igual que la spec 001: ~5,000 usuarios y una sola instancia.
- Volumen de correo muy por debajo de la cuota diaria de Gmail (solo restablecimientos).
- Se tocan ~15 archivos del backend, ~5 del frontend, 3 de despliegue y el arnés de pruebas.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Cómo lo cumple el plan | Estado |
|-----------|------------------------|--------|
| **I. Simplicidad ante todo** | No hay dependencias nuevas ni migraciones. El correo baja de 5 variables a 2 (más un nombre opcional). El límite reutiliza el algoritmo de ventana fija que ya existe, en lugar de GCRA o token bucket. Las ventanas quedan fijas y solo se configuran las cantidades. Se elimina Mailpit. Las tres piezas que agregan algo se justifican en [Complexity Tracking](#complexity-tracking). | ✅ |
| **II. Español de México y MXN** | Los mensajes nuevos (`TOO_MANY_REQUESTS`, errores de arranque, avisos al operador y el aviso de la web con "Podrás continuar en N segundos.") están en es-MX. El correo de restablecimiento no cambia de texto. | ✅ |
| **III. Cero alcance fantasma** | Cada cambio apunta a un FR (tabla de abajo). Se descartaron de forma explícita: panel de límites, listas de excepción, configurar ventanas, cola de correo persistente, Gmail API con OAuth2, otros proveedores y `TrustedPlatform` por proveedor ([research.md](research.md)). | ✅ |
| **IV. Verificable por persona no técnica** | [quickstart.md](quickstart.md) describe cada historia como pasos en la app con el resultado visible. SC-001 y SC-008 se comprueban recibiendo o no el correo. El límite general y los de registro y recuperación se comprueban bajándolos por configuración en un entorno de pruebas (SC-005). Leer el registro de la app y usar `curl` son comprobaciones técnicas opcionales, no criterios. | ✅ |
| **V. Datos con respeto y seguridad** | La contraseña de aplicación solo se lee del entorno, nunca se registra y se exige STARTTLS. El límite por correo es silencioso, para no revelar cuentas (FR-020). El envío en segundo plano elimina la diferencia de tiempos entre correos registrados y no registrados. **Se corrige una falla existente**: la IP del límite de login se podía falsificar. Los contadores solo guardan conteos. | ✅ |

**Trazabilidad de cambios → requisitos**

| Cambio | FR |
|--------|----|
| `config`: `GMAIL_*` y `MAIL_FROM_NAME`, quitar `SMTP_*`, validación al arrancar | FR-001, 002, 003, 006, 008 |
| `mail.Mailer` fijo a Gmail, modo registro en desarrollo | FR-001, 002, 004, 007 |
| `mail.Background` y `mail.Explain` | FR-005, caso límite "Gmail no responde" |
| `.env.example`, `deploy/README.md` (Gmail paso a paso), quitar `mailpit` | FR-009, FR-002 |
| Avisos de arranque (modo de correo, `SMTP_*`, contraseña sin 16 caracteres) y de Redis caído | FR-022 |
| `cache.Counter` (`MULTI` + `EXPIRE NX` + `PTTL`) | FR-013, 015, 016 |
| `httpx.ForPaths` + `httpx.RateLimitGeneral` global para `/api/*` y `/ws`, antes del control anti-CSRF, con encabezados `RateLimit-*` | FR-013, 016, 019 |
| `RateLimitIP` y `Limit` con `Retry-After` y `retryAfter`; login por IP + correo; nuevos `forgot` y `register` | FR-010, 011, 012, 015 |
| `ForgotPassword`: ventana de 1 h y límite configurable, silencioso | FR-011, 020 |
| `config.RateLimits` y sus 6 variables | FR-014 |
| `TRUSTED_PROXIES`, `SetTrustedProxies`, `APP_BIND` en Compose | FR-018 |
| Web: `ApiError.retryAfter`, sin reintentos ante 429, `RateLimitNotice` (solo `TOO_MANY_REQUESTS`), `formatWait`, prueba de que el chat conserva el texto | FR-017, 015 |
| Arnés de pruebas con límites altos, `NewEnvWithConfig` y `WithoutRedis()` | FR-021 |

**Resultado del gate (antes de Fase 0)**: PASA.

**Re-check después de la Fase 1**: PASA.
- No hay datos personales nuevos. El correo como clave de contador ya existía en la spec 001.
- No hay cambios de esquema.
- El contrato de límites es aditivo: los códigos y cuerpos existentes no cambian, solo se agregan
  `retryAfter` y encabezados.
- Las tres piezas nuevas están justificadas abajo.

## Project Structure

### Documentation (this feature)

```text
specs/002-gmail-rate-limiting/
├── plan.md                  # Este archivo
├── research.md              # Fase 0: 16 decisiones (correo §1–7, límites §8–16)
├── data-model.md            # Fase 1: configuración, contadores, error 429
├── quickstart.md            # Fase 1: validación en la app por historia
├── contracts/
│   ├── rate-limits.md       # Encabezados, cuerpo 429, límites por ruta
│   └── configuration.md     # Variables de entorno nuevas y eliminadas
├── checklists/
│   └── requirements.md
└── tasks.md                 # Fase 2 (/speckit-tasks; no lo crea este comando)
```

### Source Code (repository root)

Solo se listan los archivos que cambian (✏️) o se crean (🆕).

```text
backend/
├── cmd/api/main.go                          ✏️ construir Gmail + Background; avisos de arranque
├── internal/
│   ├── config/
│   │   ├── config.go                        ✏️ GMAIL_*, MAIL_FROM_NAME, RateLimits, TRUSTED_PROXIES; quitar SMTP_*
│   │   └── config_test.go                   🆕 validación de producción, espacios, límites ≤ 0, CIDR inválido
│   ├── platform/
│   │   ├── mail/
│   │   │   ├── mail.go                      ✏️ Mailer fijo a Gmail (587, STARTTLS, PLAIN, 15 s); modo registro (cuerpo solo en development)
│   │   │   ├── background.go                🆕 decorador de envío en segundo plano
│   │   │   ├── explain.go                   🆕 error SMTP → motivo en es-MX
│   │   │   └── explain_test.go              🆕
│   │   ├── cache/cache.go                   ✏️ Counter(); Hit() reescrito sobre Counter
│   │   └── httpx/
│   │       ├── session.go                   ✏️ RateLimitIP con Retry-After (se mueve a ratelimit.go)
│   │       ├── ratelimit.go                 🆕 RateLimitIP, Limit, ForPaths, RateLimitGeneral + encabezados RateLimit-*
│   │       └── errors.go                    ✏️ TOO_MANY_REQUESTS; Error.RetryAfter → error.retryAfter
│   ├── app/
│   │   ├── app.go                           ✏️ SetTrustedProxies; ForPaths(LoadSession, RateLimitGeneral) global para /api/* y /ws
│   │   └── stories.go                       ✏️ recibe y pasa los límites a auth
│   └── auth/
│       ├── handler.go                       ✏️ login por IP + correo; forgot y register desde la configuración
│       └── reset.go                         ✏️ ventana de 1 h y límite configurable por correo
└── tests/integration/
    ├── harness_test.go                      ✏️ límites altos por defecto; NewEnvWithConfig + WithoutRedis()
    └── ratelimit_test.go                    🆕 escenarios de las Historias 2 y 3

frontend/src/
├── api/client.ts                            ✏️ ApiError.retryAfter
├── main.tsx                                 ✏️ QueryCache/MutationCache onError; retry sin 429
├── lib/format.ts                            ✏️ formatWait(seconds)
├── lib/rateLimit.ts                         🆕 estado global mínimo del aviso
├── components/RateLimitNotice.tsx           🆕 aviso con cuenta regresiva
├── components/AppLayout.tsx                 ✏️ monta RateLimitNotice
└── components/ui/FormError.tsx              ✏️ agrega el tiempo de espera si hay retryAfter
frontend/tests/unit/
├── format.test.ts                           ✏️ casos de formatWait
├── rateLimitNotice.test.tsx                 🆕
└── chatKeepsText.test.tsx                   🆕 el campo del chat conserva el texto ante un 429

deploy/
├── .env.example                             ✏️ ver contracts/configuration.md
├── docker-compose.yml                       ✏️ quitar mailpit; puerto "${APP_BIND:-0.0.0.0}:8080:8080"
└── README.md                                ✏️ "Correo con Gmail" paso a paso; TRUSTED_PROXIES/APP_BIND en VPS y PaaS
```

**Structure Decision**: se mantiene la estructura de la spec 001. Todo el código nuevo vive en los
paquetes `platform/*` que ya tenían esa responsabilidad (`mail`, `cache`, `httpx`). No se crean
paquetes de dominio. Tampoco se modifican los endpoints de negocio: los límites se montan como
middleware en `app` y en `auth/handler.go`.

## Complexity Tracking

> Solo se listan los elementos que agregan algo más allá de "cambiar la configuración y contar
> peticiones".

| Elemento | Por qué se necesita | Por qué se descarta la alternativa más simple |
|----------|---------------------|-----------------------------------------------|
| Envío en segundo plano (`mail.Background`) | Caso límite de la spec: la solicitud no debe quedarse colgada si Gmail no responde. Además, elimina la diferencia de tiempos que revela si un correo está registrado (Principio V). | Un envío síncrono con espera de 15 s deja al usuario esperando y mantiene la fuga de tiempos. Una cola persistente es excesiva para un correo ocasional. |
| `TRUSTED_PROXIES` + `APP_BIND` | FR-018: sin ellos, el límite por IP se puede esquivar falsificando `X-Forwarded-For` (falla que ya existe hoy), o todos los visitantes detrás de Caddy compartirían un solo límite. | No configurar nada deja la IP falsificable. Fijar una subred en Compose puede chocar con redes del servidor. Las cabeceras propias de cada PaaS no sirven para el VPS. |
| 6 variables de límites | FR-014 exige ajustar los límites sin cambiar código, y SC-005 necesita bajarlos para probarlos a mano. | Valores fijos en el código incumplen FR-014. Configurar también las ventanas no lo pide la spec (Principio III). |
