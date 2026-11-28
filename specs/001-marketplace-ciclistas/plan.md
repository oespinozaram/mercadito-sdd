# Implementation Plan: Mercadito Biker — Marketplace local de confianza para ciclistas

**Branch**: `001-marketplace-ciclistas` | **Date**: 2026-11-26 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-marketplace-ciclistas/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Mercadito Biker v1 es una aplicación web responsiva (mobile-first) que se usa desde el navegador. En ella, ciclistas y mecánicos de zonas dadas de alta compran y venden piezas, y las tiendas compran y promocionan servicios. La confianza se construye con avales entre personas y con calificaciones después de cada venta.

**Enfoque técnico** (indicaciones del usuario: "API con caché, ORM y frontend", "publicar en internet sin mucho problema", stack Go + React con Docker):

- Una **API REST en Go** (Gin + GORM sobre PostgreSQL) con **caché en Redis** para búsquedas, zonas, configuración y perfiles públicos.
- Un **WebSocket** que solo empuja eventos de chat y de mensajes no leídos.
- Un **frontend React** (Vite + TypeScript + Tailwind) compilado e **incrustado en el binario de Go**, de modo que todo se sirve desde un solo contenedor y un solo dominio.
- El despliegue es un `docker compose` con 3 servicios (app, postgres, redis), más Caddy opcional para HTTPS automático en un VPS.

## Technical Context

**Language/Version**: Go 1.26+ (backend) · TypeScript 5.x con Node.js 24 LTS solo para compilar el frontend

**Primary Dependencies**:
- Backend:
  - Gin (HTTP)
  - GORM v2 + driver pgx (ORM)
  - go-redis v9 (caché y límite de intentos)
  - coder/websocket (tiempo real)
  - goose (migraciones SQL embebidas)
  - golang.org/x/crypto/bcrypt (contraseñas)
  - wneessen/go-mail (SMTP)
  - disintegration/imaging + golang.org/x/image (redimensionar fotos y quitar metadatos)
- Frontend:
  - React 19
  - Vite
  - React Router
  - TanStack Query (caché de datos en el cliente)
  - Tailwind CSS v4

**Storage**:
- PostgreSQL 18 (datos), con las extensiones `unaccent` y `pg_trgm` para la búsqueda.
- Redis 8 (caché y contadores de límite de intentos; no es la fuente de verdad).
- Disco persistente montado como volumen (fotos).

**Testing**:
- Go: `go test` + testify + testcontainers-go (PostgreSQL y Redis reales en las pruebas de integración).
- Frontend: Vitest + Testing Library.
- Extremo a extremo: Playwright, con un viewport de teléfono (390×844) y otro de escritorio.

**Target Platform**:
- Servidor Linux en contenedores Docker (VPS o PaaS con volúmenes).
- Clientes: navegadores modernos de teléfono y escritorio (Chrome, Safari iOS, Firefox, Edge; últimas 2 versiones).

**Project Type**: Aplicación web: API en Go + SPA React, desplegadas como una sola imagen.

**Performance Goals**:
- Búsqueda en menos de 2 s con 1,000 o más publicaciones activas (SC-003); objetivo interno: p95 menor a 300 ms.
- Mensajes de chat entregados en menos de 3 s (SC-004); objetivo interno: menos de 500 ms.

**Constraints**:
- Todo en español de México y MXN.
- Secretos solo por variables de entorno.
- Un solo dominio (sin CORS; cookie de sesión HttpOnly).
- Se tiene que poder desplegar con `docker compose up` en un VPS de 1 vCPU / 2 GB.

**Scale/Scope**:
- v1 local (pocos municipios): hasta ~5,000 usuarios, ~10,000 publicaciones activas y ~200 conexiones de chat simultáneas.
- ~25 pantallas (públicas, de usuario y de administración).
- Una sola instancia de la app.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Cómo lo cumple el plan | Estado |
|-----------|------------------------|--------|
| **I. Simplicidad ante todo** | Hay un solo binario que sirve la API, el WebSocket y el frontend. Se usa GORM directo en los servicios, sin capa de repositorios. No hay colas ni workers: el vencimiento de promociones se calcula al consultar (`ends_at > now()`). El chat usa un hub en memoria (una instancia) y los mensajes se envían por REST; el WebSocket solo notifica. Las fotos van en disco local. Redis se usa porque el usuario pidió caché de forma explícita, y se aprovecha además para el límite de intentos. Ver [Complexity Tracking](#complexity-tracking). | ✅ |
| **II. Español de México y MXN** | Los precios se guardan como enteros en centavos y se muestran con `Intl.NumberFormat('es-MX', {currency:'MXN'})` + sufijo " MXN" (`$1,250.00 MXN`). Todos los textos de la UI, los errores de la API y el correo de recuperación están en es-MX; los mensajes de error se definen en un solo catálogo del backend. | ✅ |
| **III. Cero alcance fantasma** | Cada endpoint de [contracts/api.md](contracts/api.md) indica el FR que cubre. Se descartaron de forma explícita: filtros por categoría o precio, pasarela de pagos, notificaciones por correo (salvo la recuperación de contraseña), bitácora de auditoría y app nativa. | ✅ |
| **IV. Verificable por persona no técnica** | [quickstart.md](quickstart.md) describe cada historia como pasos en la app con el resultado visible esperado. Las métricas de SC-009 y SC-010 se ven en el panel de administración. | ✅ |
| **V. Datos con respeto y seguridad** | Contraseñas con bcrypt. Sesión con token opaco (solo se guarda su hash) en una cookie HttpOnly, Secure y SameSite=Lax. Secretos en `.env`, que no se versiona; se incluye `.env.example`. Las fotos se recodifican, lo que **elimina los metadatos EXIF y GPS**. El teléfono y el correo de particulares nunca salen en las respuestas públicas (DTOs separados). Límite de intentos en el inicio de sesión y la recuperación. Los tokens de restablecimiento son de un solo uso y duran 60 minutos. | ✅ |

**Resultado del gate (antes de Fase 0)**: PASA. No hay violaciones sin justificar.

**Re-check después de la Fase 1**: PASA. El modelo de datos no agrega datos personales que la spec no pida (`phone` tiene un uso declarado en FR-008). Los contratos separan las vistas públicas de las privadas. Las únicas piezas fuera de lo mínimo (Redis y Caddy opcional) están justificadas abajo.

## Project Structure

### Documentation (this feature)

```text
specs/001-marketplace-ciclistas/
├── plan.md              # Este archivo
├── research.md          # Fase 0: decisiones técnicas
├── data-model.md        # Fase 1: entidades, reglas y estados
├── quickstart.md        # Fase 1: cómo levantar y validar
├── contracts/
│   ├── api.md           # Fase 1: endpoints REST
│   └── websocket.md     # Fase 1: eventos en tiempo real
├── checklists/
│   └── requirements.md
└── tasks.md             # Fase 2 (/speckit-tasks; no lo crea este comando)
```

### Source Code (repository root)

```text
backend/
├── cmd/api/main.go              # arranque: config, migraciones, router, servidor
├── internal/
│   ├── config/                  # lectura de variables de entorno
│   ├── platform/
│   │   ├── db/                  # conexión GORM + migraciones goose
│   │   ├── cache/               # cliente Redis, helpers de caché versionada
│   │   ├── mail/                # envío SMTP (solo recuperar contraseña)
│   │   ├── storage/             # fotos en disco: validar, redimensionar, quitar EXIF
│   │   └── httpx/               # errores es-MX, sesión, roles, límite de intentos
│   ├── auth/                    # registro, login, sesiones, restablecer contraseña
│   ├── zones/                   # zonas y vecinas
│   ├── users/                   # perfiles (ciclista/mecánico, tienda), perfil público
│   ├── trust/                   # avales y estado de desbloqueo
│   ├── listings/                # publicaciones, fotos, estados, búsqueda
│   ├── chat/                    # conversaciones, mensajes, no leídos, hub WebSocket
│   ├── ratings/                 # calificaciones
│   ├── promotions/              # promociones de publicación y de tienda
│   ├── reports/                 # reportes
│   ├── admin/                   # endpoints de administración y métricas
│   ├── settings/                # configuración global
│   └── web/                     # frontend compilado embebido (go:embed) + fallback SPA
├── migrations/                  # *.sql de goose
└── tests/integration/           # pruebas con testcontainers (flujos por historia)

frontend/
├── src/
│   ├── api/                     # cliente HTTP, tipos, conexión WebSocket
│   ├── lib/                     # formato MXN/fechas es-MX, normalización
│   ├── components/              # UI compartida (tarjeta, filtro de zonas, galería…)
│   ├── features/
│   │   ├── auth/  explore/  listings/  chat/  profile/
│   │   ├── trust/ ratings/  promotions/ shops/ reports/
│   │   └── admin/
│   ├── routes.tsx               # rutas en español (/buscar, /publicar, /mensajes…)
│   └── main.tsx
└── tests/
    ├── unit/                    # Vitest
    └── e2e/                     # Playwright (móvil y escritorio)

deploy/
├── docker-compose.yml           # app + postgres + redis (+ mailpit en perfil dev, caddy en perfil vps)
├── Caddyfile                    # HTTPS automático para VPS
└── .env.example

Dockerfile                       # multi-stage: node (build web) → go (build con embed) → distroless
```

**Structure Decision**: Es una aplicación web con dos carpetas de código: `backend/` (Go) y `frontend/` (React). Se compilan en **una sola imagen**: el `Dockerfile` construye el frontend, lo copia a `backend/internal/web/dist` y lo incrusta con `go:embed`. Así se publica un único contenedor en un único dominio, sin CORS. Cada paquete de dominio en `internal/` contiene `model.go` (entidades GORM), `service.go` (reglas de negocio) y `handler.go` (HTTP). No se usa una capa de repositorios.

## Complexity Tracking

> Solo se listan los elementos que van más allá de "un servidor + una base de datos".

| Elemento | Por qué se necesita | Por qué se descarta la alternativa más simple |
|----------|---------------------|-----------------------------------------------|
| Redis como servicio adicional | El usuario pidió de forma explícita una "API con caché". También sirve para limitar intentos en el inicio de sesión y la recuperación de contraseña (Principio V). | Una caché en memoria del proceso cumpliría lo funcional, pero no lo pedido. Además, se pierde en cada despliegue y no sirve para el límite de intentos si se agrega otra instancia. |
| WebSocket (conexión persistente) | FR-032 exige que los mensajes lleguen sin recargar, en menos de 3 s (SC-004). | Consultar al servidor cada pocos segundos (polling) genera carga constante y una latencia peor. Con un hub en memoria y una sola instancia, el costo es bajo. |
| Caddy (opcional, perfil `vps`) | HTTPS automático al publicar en un VPS ("publicar sin mucho problema"). | En un PaaS no se necesita, porque el proveedor da HTTPS; por eso es un perfil opcional y no parte del núcleo. |
