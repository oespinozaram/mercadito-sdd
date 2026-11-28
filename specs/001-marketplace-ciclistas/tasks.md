---

description: "Lista de tareas para implementar Mercadito Biker v1"
---

# Tasks: Mercadito Biker — Marketplace local de confianza para ciclistas

**Input**: Design documents from `/specs/001-marketplace-ciclistas/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/websocket.md](contracts/websocket.md), [quickstart.md](quickstart.md)

**Tests**: Sí se incluyen. El plan (Technical Context › Testing, y [research.md §13](research.md)) y el [quickstart.md §4](quickstart.md) definen una prueba de integración por historia (`backend/tests/integration/usN_*_test.go`), unitarias de reglas puras y E2E con Playwright. Cada historia escribe su prueba de integración **primero** y verifica que falle.

**Organization**: Las tareas se agrupan por historia de usuario para que cada una se pueda implementar y probar de forma independiente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Se puede ejecutar en paralelo (archivos distintos y sin dependencias pendientes).
- **[Story]**: Historia de la spec a la que pertenece (US1…US10).
- Las citas `data-model.md › tabla.campo` remiten a la definición canónica de restricciones; no se repiten aquí.

## Path Conventions

- Backend Go: `backend/cmd/api/`, `backend/internal/<dominio>/{model,service,handler}.go`, `backend/migrations/`, `backend/tests/integration/`
- Frontend React: `frontend/src/{api,lib,components,features/<dominio>}/`, `frontend/tests/{unit,e2e}/`
- Despliegue: `deploy/`, `Dockerfile` en la raíz

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Inicializar el repositorio, las herramientas y el despliegue con contenedores.

- [X] T001 Crear la estructura de carpetas de [plan.md › Project Structure](plan.md) (`backend/`, `frontend/`, `deploy/`) y el `.gitignore` raíz que excluya `deploy/.env`, `node_modules/`, `frontend/dist/`, `backend/internal/web/dist/` y `/data/` en `.gitignore`
- [X] T002 Inicializar el módulo Go en `backend/go.mod`, con las dependencias de [plan.md › Primary Dependencies](plan.md) (gin, gorm + `gorm.io/driver/postgres` con pgx, go-redis v9, coder/websocket, pressly/goose v3, x/crypto, wneessen/go-mail, disintegration/imaging, x/image, testify, testcontainers-go con los módulos postgres y redis)
- [X] T003 [P] Inicializar el frontend Vite + React 19 + TypeScript en `frontend/package.json`, con react-router, @tanstack/react-query, tailwindcss v4 (`@tailwindcss/vite`), vitest, @testing-library/react y @playwright/test; configurar en `frontend/vite.config.ts` el proxy de `/api`, `/ws` y `/uploads` hacia `http://localhost:8080`
- [X] T004 [P] Configurar lint y formato: `backend/.golangci.yml` (gofmt, govet, staticcheck, errcheck) y `frontend/eslint.config.js` + `frontend/.prettierrc`
- [X] T005 [P] Crear `deploy/.env.example` con `APP_ENV` (`development`|`production`), `APP_URL`, `APP_DOMAIN`, `HTTP_ADDR`, `DATABASE_URL`, `REDIS_URL`, `UPLOADS_DIR=/data/uploads`, `SESSION_SECURE`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`, `ADMIN_EMAIL` y `ADMIN_PASSWORD`; todos con valores de ejemplo, ninguno real (Principio V)
- [X] T006 [P] Crear el `Dockerfile` multi-stage en la raíz: etapa node:24 (`npm ci && npm run build`) → copiar `frontend/dist` a `backend/internal/web/dist` → etapa golang (`go build -o /app/api ./cmd/api`) → etapa distroless/static con el usuario no-root, `EXPOSE 8080` y el volumen `/data/uploads` ([research.md §1](research.md))
- [X] T007 [P] Crear `deploy/docker-compose.yml` con los servicios `app`, `postgres:18`, `redis:8`, `mailpit` (perfil `dev`) y `caddy` (perfil `vps`), los volúmenes `pgdata`, `uploads` y `caddy_data`, y healthchecks; crear `deploy/Caddyfile` con un `reverse_proxy app:8080` para `{$APP_DOMAIN}` ([research.md §14](research.md))

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Esquema completo, plataforma del backend, zonas, administrador inicial y base del frontend. Todas las historias dependen de esta fase.

**⚠️ CRITICAL**: Ninguna historia puede empezar hasta terminar esta fase.

### Esquema de base de datos (migraciones goose en SQL)

- [X] T008 Crear `backend/migrations/0001_extensions.sql` con las extensiones `citext`, `unaccent` y `pg_trgm`, la función `immutable_unaccent(text)` declarada `IMMUTABLE` y los tipos enum de [data-model.md](data-model.md) (`user_role`, `user_status`, `unlock_status`, `rider_label`, `listing_category`, `listing_condition`, `listing_status`, `promotion_status`, `report_target`, `report_status`, `report_resolution`)
- [X] T009 [P] Crear `backend/migrations/0002_zones_users.sql` con las tablas y restricciones de:
  - data-model.md › `zones.name` y `zones.active`
  - data-model.md › `zone_neighbors.zone_id` y `zone_neighbors.neighbor_id`
  - data-model.md › `users.email`, `users.password_hash`, `users.role`, `users.status`, `users.zone_id` (FK `RESTRICT`) y `users.unlock_status`
  - data-model.md › `rider_profiles.display_name`, `rider_profiles.label`, `rider_profiles.phone` y `rider_profiles.photo_path`
  - data-model.md › `shop_profiles.business_name`, `shop_profiles.address`, `shop_profiles.phone`, `shop_profiles.logo_path`, `shop_profiles.reviewed_by` y `shop_profiles.reviewed_at`
  - data-model.md › `sessions.token_hash` y `sessions.expires_at`
  - data-model.md › `password_reset_tokens.token_hash`, `password_reset_tokens.expires_at` y `password_reset_tokens.used_at`

  Las PK uuid usan `uuidv7()` de PostgreSQL 18.
- [X] T010 [P] Crear `backend/migrations/0003_listings.sql` con:
  - data-model.md › `listings.seller_id`, `listings.zone_id`, `listings.title`, `listings.description`, `listings.category`, `listings.condition`, `listings.price_cents`, `listings.status`, `listings.moderation_hidden`, `listings.buyer_id`, `listings.published_at` y `listings.closed_at`
  - data-model.md › `listings.search_text` (columna generada + índice GIN `gin_trgm_ops`) y los índices compuestos que se listan ahí
  - data-model.md › `listing_photos.position`, `listing_photos.path` y `listing_photos.thumb_path` (con `ON DELETE CASCADE`)
- [X] T011 [P] Crear `backend/migrations/0004_trust_chat_ratings.sql` con:
  - data-model.md › `endorsements.endorser_id` y `endorsements.endorsee_id` (PK compuesta + `CHECK` de distintos)
  - data-model.md › `conversations.listing_id`, `conversations.buyer_id` (`UNIQUE` con `listing_id`), `conversations.last_message_at`, `conversations.buyer_last_read_at` y `conversations.seller_last_read_at`
  - data-model.md › `messages.conversation_id`, `messages.sender_id` y `messages.body` (con su índice)
  - data-model.md › `ratings.listing_id`, `ratings.rater_id`, `ratings.ratee_id`, `ratings.stars` y `ratings.comment` (`UNIQUE (listing_id, rater_id)`)
- [X] T012 [P] Crear `backend/migrations/0005_promotions_reports_settings.sql` con:
  - data-model.md › `listing_promotions.listing_id`, `listing_promotions.price_cents`, `listing_promotions.status`, `listing_promotions.activated_at`, `listing_promotions.ends_at` y `listing_promotions.reviewed_by`
  - data-model.md › `shop_promotions.shop_id`, `shop_promotions.title`, `shop_promotions.description`, `shop_promotions.image_path`, `shop_promotions.keywords` (índice GIN), `shop_promotions.months`, `shop_promotions.unit_price_cents`, `shop_promotions.total_cents`, `shop_promotions.status`, `shop_promotions.activated_at` y `shop_promotions.ends_at`
  - data-model.md › `reports.reporter_id`, `reports.target_type`, `reports.target_listing_id`, `reports.target_user_id`, `reports.reason`, `reports.status`, `reports.resolution`, `reports.resolved_by` y `reports.resolved_at`
  - data-model.md › `settings.min_endorsements`, `settings.listing_promo_price_cents`, `settings.shop_promo_monthly_price_cents` y `settings.payment_instructions`, insertando la fila `id=1` con los valores por defecto

### Modelos GORM (mapean las migraciones; las restricciones viven en SQL)

- [X] T013 [P] Crear los modelos `Zone` y `ZoneNeighbor` en `backend/internal/zones/model.go` (data-model.md › `zones.name`, `zones.active`)
- [X] T014 [P] Crear los modelos `User`, `RiderProfile`, `ShopProfile`, `Session` y `PasswordResetToken` en `backend/internal/users/model.go`, con los enums como tipos Go con constantes (data-model.md › `users.role`, `users.status`, `users.unlock_status`, `rider_profiles.label`)
- [X] T015 [P] Crear los modelos `Listing` y `ListingPhoto` en `backend/internal/listings/model.go`, donde `search_text` es solo de lectura (`gorm:"->"`) (data-model.md › `listings.status`, `listings.category`, `listings.condition`, `listings.search_text`)
- [X] T016 [P] Crear el modelo `Endorsement` en `backend/internal/trust/model.go` y el modelo `Rating` en `backend/internal/ratings/model.go`
- [X] T017 [P] Crear los modelos `Conversation` y `Message` en `backend/internal/chat/model.go`
- [X] T018 [P] Crear los modelos `ListingPromotion` y `ShopPromotion` (con `keywords` como `pq.StringArray` o `[]string` serializado a `text[]`) en `backend/internal/promotions/model.go`, `Report` en `backend/internal/reports/model.go` y `Settings` en `backend/internal/settings/model.go`

### Plataforma del backend

- [X] T019 Implementar la carga de configuración desde variables de entorno, con validación y sin valores secretos por defecto, en `backend/internal/config/config.go`
- [X] T020 Implementar la conexión GORM/pgx y la ejecución de migraciones embebidas con `go:embed` + goose al arrancar, en `backend/internal/platform/db/db.go` (depende de T008–T012 y T019)
- [X] T021 [P] Implementar el reloj inyectable (`Clock` con `Now()`, real y falso para pruebas) en `backend/internal/platform/clock/clock.go`. Lo usan la búsqueda, las promociones y los tokens en lugar de `time.Now()` o `now()` de SQL ([research.md §11](research.md))
- [X] T022 [P] Implementar el cliente Redis con degradación (si Redis falla, registra el error y continúa sin caché): helpers `GetOrSetJSON`, `Delete`, `Version(key)`/`Bump(key)` para claves versionadas e `Incr` con TTL para el límite de intentos, en `backend/internal/platform/cache/cache.go` ([research.md §5](research.md))
- [X] T023 [P] Implementar el catálogo de errores en es-MX con los códigos de [contracts/api.md › Convenciones](contracts/api.md), el helper `httpx.Fail(c, code, fields)` y la traducción de errores de `validator` a mensajes por campo, en `backend/internal/platform/httpx/errors.go`
- [X] T024 [P] Implementar la normalización de texto (minúsculas, sin acentos, partir en palabras, quitar duplicados y vacías) en `backend/internal/platform/textnorm/textnorm.go`, con pruebas unitarias en `backend/internal/platform/textnorm/textnorm_test.go` ("Cádena  BALERO" → `["cadena","balero"]`)
- [X] T025 Implementar las sesiones en `backend/internal/platform/httpx/session.go` (depende de T014, T020 y T022):
  - Token de 32 bytes, guardando solo su hash (data-model.md › `sessions.token_hash`).
  - Cookie `mb_session` con HttpOnly, SameSite=Lax y Secure según la configuración, y renovación deslizante (data-model.md › `sessions.expires_at`).
  - Middlewares `LoadSession`, `RequireSession`, `RequireRole(...)`, `RequireActiveAccount` (rechaza `users.status = suspended`; data-model.md › `users.status`) y `RequireCSRFHeader` (`X-Requested-With: mercadito` en POST/PATCH/PUT/DELETE).
- [X] T026 [P] Implementar el limitador de intentos sobre Redis (`rl:login:{ip}`, `rl:reset:{email}`, 15 min) en `backend/internal/platform/httpx/ratelimit.go`, que responde 429 `RATE_LIMITED`
- [X] T027 [P] Implementar el almacenamiento de imágenes en `backend/internal/platform/storage/images.go`:
  - Validar el tipo real por los primeros bytes (JPEG, PNG o WebP) y un máximo de 5 MB.
  - Decodificar y re-codificar a JPEG con calidad 82 en 1600 px y en 400 px (`_thumb`), lo que elimina EXIF y GPS.
  - Nombres UUID en `UPLOADS_DIR`; funciones `Save(io.Reader) (path, thumbPath, error)` y `Delete`.
  - Prueba unitaria en `backend/internal/platform/storage/images_test.go`, que verifica que una imagen con EXIF GPS sale sin metadatos.
- [X] T028 [P] Implementar el envío SMTP con go-mail (`Send(to, subject, textBody)`) en `backend/internal/platform/mail/mail.go`
- [X] T029 [P] Implementar el servicio de configuración con lectura cacheada (`settings`, TTL 24 h) en `backend/internal/settings/service.go` (data-model.md › `settings.min_endorsements`, `settings.listing_promo_price_cents`, `settings.shop_promo_monthly_price_cents`, `settings.payment_instructions`)
- [X] T030 Implementar el servicio de zonas en `backend/internal/zones/service.go` (depende de T013 y T022):
  - Listar las zonas con sus vecinas, cacheado en `zones:all`.
  - Crear y editar zonas (data-model.md › `zones.name`, `zones.active`).
  - Reemplazar las vecinas guardando ambas direcciones (data-model.md › `zone_neighbors.zone_id`, `zone_neighbors.neighbor_id`).
  - Borrar solo si la zona no tiene usuarios (409 `ZONE_HAS_USERS`).
  - Invalidar la caché en cada cambio.
- [X] T031 Implementar los handlers de zonas en `backend/internal/zones/handler.go`: `GET /api/v1/zones` (con `?forRegistration=true`) y `GET/POST/PATCH/DELETE /api/v1/admin/zones` + `PUT /api/v1/admin/zones/{id}/neighbors` con `RequireRole(admin)` (FR-045)
- [X] T032 Implementar el paquete web en `backend/internal/web/web.go`:
  - Servir el frontend embebido con `go:embed dist`, con fallback a `index.html` para las rutas de la SPA.
  - Servir `/uploads/*` desde `UPLOADS_DIR` con `Cache-Control: public, max-age=31536000, immutable`.
  - `GET /healthz` que responde `{db, cache}`.
- [X] T033 Implementar el arranque en `backend/cmd/api/main.go` (depende de T019–T032):
  - Configuración, base de datos con migraciones, Redis, router Gin con los grupos `/api/v1` (público, sesión, admin) y middlewares de recuperación, logging y CSRF.
  - El logging no debe registrar cuerpos ni datos personales.
  - Cierre ordenado del servidor.
- [X] T034 Implementar el subcomando `seed-admin` en `backend/cmd/api/seed.go`: crea o actualiza el administrador con `ADMIN_EMAIL`/`ADMIN_PASSWORD` y bcrypt cost 12 (data-model.md › `users.email`, `users.password_hash`, `users.role`)
- [X] T035 Crear el arnés de integración en `backend/tests/integration/harness_test.go`:
  - testcontainers con PostgreSQL 18 y Redis 8, migraciones, app en `httptest.Server` y reloj falso.
  - Cliente HTTP con cookie jar y encabezado CSRF.
  - Fixtures `CreateZone`, `MakeNeighbors`, `CreateRider`, `CreateAdmin`, `UnlockByAdmin`, `CreateListing`, `CreateShop` y `Login`.

### Base del frontend

- [X] T036 [P] Configurar Tailwind v4 mobile-first, la tipografía y los colores base en `frontend/src/index.css`, y `lang="es-MX"` + viewport en `frontend/index.html`
- [X] T037 [P] Implementar el cliente HTTP en `frontend/src/api/client.ts` (fetch con `credentials: 'same-origin'`, encabezado `X-Requested-With: mercadito`, parseo de `{error:{code,message,fields}}` a un `ApiError`) y los tipos compartidos de [contracts/api.md › Tipos compartidos](contracts/api.md) en `frontend/src/api/types.ts`
- [X] T038 [P] Implementar en `frontend/src/lib/format.ts` las funciones `formatMXN(cents)` (`$1,250.00 MXN` con `Intl.NumberFormat('es-MX')`), `formatDate` y `formatRelative` en es-MX con la zona `America/Mexico_City`; prueba unitaria en `frontend/tests/unit/format.test.ts` (SC-011)
- [X] T039 [P] Crear componentes UI compartidos en `frontend/src/components/ui/` (`Button.tsx`, `TextField.tsx`, `TextArea.tsx`, `Select.tsx`, `FormError.tsx`, `ImagePicker.tsx` con vista previa y límite configurable, `Badge.tsx`, `EmptyState.tsx` y `Pagination.tsx`), todos con textos en es-MX
- [X] T040 Implementar la sesión del cliente en `frontend/src/features/auth/useSession.ts` (TanStack Query sobre `GET /auth/me`, con `staleTime` de 30 s) y los guardas de ruta `RequireAuth`/`RequireAdmin` en `frontend/src/features/auth/guards.tsx`
- [X] T041 Crear el shell de la app en `frontend/src/main.tsx` (QueryClient), las rutas en español en `frontend/src/routes.tsx` y el layout `frontend/src/components/AppLayout.tsx`: barra inferior en el teléfono (Explorar, Publicar, Mensajes, Mi cuenta) y barra superior desde `md`; el ancho de 390 px no debe tener desplazamiento horizontal
- [X] T042 Crear la pantalla de administración de zonas en `frontend/src/features/admin/ZonesPage.tsx` (alta, edición, activar/desactivar, selector de vecinas y el error de "zona con usuarios" en es-MX) y el layout del panel en `frontend/src/features/admin/AdminLayout.tsx`

**Checkpoint**: Con `docker compose --profile dev up` la app arranca, `/healthz` responde, el administrador inicial entra y da de alta zonas con sus vecinas.

---

## Phase 3: User Story 1 - Registro y perfil de ciclista/mecánico en su zona (Priority: P1) 🎯 MVP

**Goal**: Que un ciclista o mecánico se registre en una zona dada de alta, edite su perfil, recupere su contraseña por correo y tenga un perfil público sin datos privados.

**Independent Test**: Con una zona dada de alta: registrarse, editar el perfil, cerrar sesión, recuperar la contraseña vía Mailpit y volver a entrar. Desde otra ventana, abrir el perfil público y comprobar que no aparecen el teléfono ni el correo (quickstart US1).

### Tests for User Story 1

- [X] T043 [P] [US1] Escribir la prueba de integración en `backend/tests/integration/us1_registration_test.go`, que cubre los escenarios 1 a 5 de US1: registro válido; zona inexistente o inactiva rechazada; edición de perfil; token de restablecimiento de un solo uso que vence a los 60 min con el reloj falso; `GET /users/{id}` sin `email` ni `phone`; y 429 al exceder los intentos de login

### Implementation for User Story 1

- [X] T044 [US1] Implementar el registro de ciclista/mecánico, el login y el logout en `backend/internal/auth/service.go`:
  - Validar data-model.md › `users.email` (único, formato), `users.zone_id` (solo `zones.active`), `rider_profiles.display_name`, `rider_profiles.label` y `rider_profiles.phone`.
  - Contraseña de al menos 8 caracteres, guardada con bcrypt cost 12 (data-model.md › `users.password_hash`).
  - Estado inicial `users.status=active` y `users.unlock_status=locked`.
  - El login rechaza cuentas `suspended` (403 `ACCOUNT_SUSPENDED`).
- [X] T045 [US1] Implementar el restablecimiento de contraseña en `backend/internal/auth/reset.go`:
  - Generar el token y guardar solo su hash (data-model.md › `password_reset_tokens.token_hash`), con `expires_at` a 60 min según el reloj (data-model.md › `password_reset_tokens.expires_at`) y marcando `used_at` al usarlo (data-model.md › `password_reset_tokens.used_at`).
  - Enviar el correo en es-MX con el enlace `{APP_URL}/restablecer?token=…`.
  - Responder 202 siempre y aplicar el límite de `rl:reset:{email}`.
  - Al restablecer, invalidar todas las sesiones del usuario.
- [X] T046 [US1] Implementar los handlers en `backend/internal/auth/handler.go`: `POST /auth/register/rider`, `POST /auth/login` (con el limitador de T026), `POST /auth/logout`, `GET /auth/me` (DTO `Me` de contracts/api.md), `POST /auth/password/forgot` y `POST /auth/password/reset`
- [X] T047 [US1] Implementar el servicio de perfiles en `backend/internal/users/service.go`:
  - `UpdateProfile`, que incluye el cambio de zona solo a zonas activas (data-model.md › `users.zone_id`) y, al cambiar de zona, actualiza `listings.zone_id` de sus publicaciones (data-model.md › `listings.zone_id`).
  - `UpdatePhoto` con storage (data-model.md › `rider_profiles.photo_path`).
  - `PublicProfile(id)`, que devuelve el DTO `PublicUser` **sin** `users.email` ni `rider_profiles.phone` (FR-006, FR-008) y se cachea en `profile:{id}` con TTL de 5 min.
- [X] T048 [US1] Implementar los handlers en `backend/internal/users/handler.go`: `PATCH /me/profile`, `PUT /me/photo` y `GET /users/{id}` ♻️
- [X] T049 [P] [US1] Crear `frontend/src/features/auth/RegisterPage.tsx`: formulario de ciclista/mecánico con un selector de zona que solo carga `GET /zones?forRegistration=true`; si no hay zonas, muestra el mensaje "Tu zona aún no está disponible"
- [X] T050 [P] [US1] Crear `frontend/src/features/auth/LoginPage.tsx` (incluye el enlace "¿Olvidaste tu contraseña?")
- [X] T051 [P] [US1] Crear `frontend/src/features/auth/ForgotPasswordPage.tsx` y `frontend/src/features/auth/ResetPasswordPage.tsx`, que leen `?token=` y muestran un mensaje si el token venció o ya se usó
- [X] T052 [P] [US1] Crear `frontend/src/features/profile/MyAccountPage.tsx`: editar nombre, etiqueta, teléfono, zona y foto, y cerrar sesión
- [X] T053 [P] [US1] Crear `frontend/src/features/profile/PublicProfilePage.tsx` (`/perfil/:id`): nombre, foto, etiqueta, zona y espacios para reputación e historial (se llenan en US5–US7)

**Checkpoint**: US1 funciona de forma independiente; pasan T043 y la fila US1 del quickstart.

---

## Phase 4: User Story 3 - Publicar una pieza a la venta gratis (Priority: P1)

> Esta historia se implementa antes que US2 (las dos son P1) para que la búsqueda se pueda demostrar con publicaciones reales. La etiqueta sigue el número de historia de la spec.

**Goal**: Que un ciclista o mecánico desbloqueado (en esta fase, por el administrador) publique, edite y elimine piezas, y que las tiendas y los usuarios bloqueados no puedan hacerlo.

**Independent Test**: El administrador desbloquea a un usuario; el usuario publica con 2 fotos, ve el precio como `$450.00 MXN` en el detalle, lo edita y elimina una publicación sin chats. Un usuario bloqueado ve el mensaje de avales faltantes (quickstart US3).

### Tests for User Story 3

- [X] T054 [P] [US3] Escribir la prueba de integración en `backend/tests/integration/us3_publish_test.go`, que cubre:
  - Un usuario bloqueado recibe 403 `NOT_UNLOCKED` y la información de avales faltantes; una tienda recibe 403 `SHOP_CANNOT_SELL`.
  - Crear con 1–10 fotos; 0 u 11 fotos se rechazan; el precio debe ser `> 0`.
  - Editar.
  - Eliminar sin conversaciones da 204; eliminar con conversaciones da 409 `LISTING_HAS_CONVERSATIONS` (la conversación se inserta con un fixture).
  - `POST /admin/users/{id}/unlock` con `grant`, `revoke` y `reset`.

### Implementation for User Story 3

- [X] T055 [US3] Implementar el estado de desbloqueo en `backend/internal/trust/service.go`:
  - `IsUnlocked(user)` (data-model.md › `users.unlock_status`).
  - `ValidEndorsementCount(userID)`: cuenta los avales cuyo avalador tiene `users.status=active` y está desbloqueado (data-model.md › `endorsements.endorser_id`).
  - `UnlockStatus(userID)` → `{unlockStatus, endorsementCount, minEndorsements, missing}`.
  - `AdminSetUnlock(userID, grant|revoke|reset)`: `reset` recalcula entre `endorsements` y `locked` con el mínimo vigente ([data-model.md › Transiciones › Desbloqueo](data-model.md)).
  - Al cambiar el estado, invalidar `profile:{id}`.
- [X] T056 [US3] Implementar los handlers en `backend/internal/trust/handler.go`: `GET /me/unlock-status` (rider) y `POST /admin/users/{id}/unlock` (admin) (FR-012, FR-013)
- [X] T057 [US3] Implementar el servicio de publicaciones en `backend/internal/listings/service.go` (bump de `search:v` en cada escritura; [research.md §5](research.md)):
  - `Create`: exige `role=rider` e `IsUnlocked`. Valida data-model.md › `listings.title`, `listings.description`, `listings.category`, `listings.condition` y `listings.price_cents`. Copia la zona del vendedor (data-model.md › `listings.zone_id`). Fija `listings.status=active` y `listings.published_at`. Guarda de 1 a 10 fotos con storage y su posición (data-model.md › `listing_photos.position`).
  - `Update`: solo en `active` o `reserved` (data-model.md › `listings.status`).
  - `AddPhotos` y `RemovePhoto`: no permiten pasar de 10 ni quitar la última.
  - `Delete`: solo si no hay `conversations`; borra también los archivos.
- [X] T058 [US3] Implementar los handlers en `backend/internal/listings/handler.go`:
  - `POST /listings` (multipart).
  - `PATCH /listings/{id}`, `POST /listings/{id}/photos`, `DELETE /listings/{id}/photos/{photoId}` y `DELETE /listings/{id}`, solo para el dueño.
  - `GET /listings/{id}`, con el DTO `Listing` y su bloque `viewer`; da 404 si `listings.moderation_hidden` es verdadero y quien consulta no es admin (data-model.md › `listings.moderation_hidden`).
  - `GET /me/listings?status=`.
- [X] T059 [P] [US3] Crear `frontend/src/features/listings/PublishPage.tsx` (`/publicar`):
  - Formulario con nombre, descripción, categoría, estado, precio en pesos (se convierte a centavos al enviar) y `ImagePicker` de 1 a 10 fotos.
  - Si el usuario no está desbloqueado, muestra una tarjeta con "Tienes N avales, te faltan M; el administrador también puede autorizarte".
- [X] T060 [P] [US3] Crear `frontend/src/features/listings/EditListingPage.tsx` (editar campos, agregar o quitar fotos) y `frontend/src/features/listings/MyListingsPage.tsx` (pestañas por estado y botón Eliminar, que ofrece "Cerrar" si la API responde 409)
- [X] T061 [P] [US3] Crear `frontend/src/features/listings/ListingDetailPage.tsx` (`/publicacion/:id`): galería deslizable en el teléfono, precio con `formatMXN`, categoría, estado, zona, fecha y tarjeta del vendedor con enlace a su perfil
- [X] T062 [P] [US3] Crear `frontend/src/features/admin/UsersPage.tsx` en versión mínima: buscar un usuario por correo o nombre y botones Desbloquear/Revocar/Restablecer (se amplía en US8)

**Checkpoint**: US1 + US3 funcionan; un vendedor autorizado publica, edita y elimina.

---

## Phase 5: User Story 2 - Explorar y buscar publicaciones por zona (Priority: P1)

**Goal**: Búsqueda y exploración públicas, filtradas por zonas (mi zona + vecinas por defecto), con el orden "promocionadas primero, luego de la más reciente a la más antigua", sin sugerencias irrelevantes y con caché versionada.

**Independent Test**: Con publicaciones en 3 zonas, un visitante sin sesión elige zonas y busca "CADENA" o "cádena". Solo aparecen publicaciones activas de esas zonas; "manubrio" muestra "sin resultados"; al intentar escribir al vendedor, la app pide iniciar sesión (quickstart US2).

### Tests for User Story 2

- [X] T063 [P] [US2] Escribir la prueba de integración en `backend/tests/integration/us2_search_test.go`, que cubre:
  - Sin `zones` responde 400.
  - Filtra por zonas y excluye `reserved`, `sold`, `closed`, ocultas y de vendedores suspendidos.
  - La búsqueda no distingue acentos ni mayúsculas y exige todas las palabras.
  - Orden: una promoción vigente (insertada por fixture en `listing_promotions` con `ends_at` futuro según el reloj falso) va primero, y el resto por `published_at DESC`.
  - Sin coincidencias, `items` y `shopPromotions` vienen vacíos.
  - Una publicación recién creada aparece en la siguiente búsqueda (bump de versión de caché).

### Implementation for User Story 2

- [X] T064 [US2] Implementar la consulta de búsqueda en `backend/internal/listings/search.go`:
  - Las palabras vienen de `textnorm`; se exige un `search_text LIKE '%palabra%'` por palabra (data-model.md › `listings.search_text`).
  - Filtros: `zone_id IN (...)`, `listings.status='active'`, `listings.moderation_hidden=false` y vendedor con `users.status='active'`.
  - `is_promoted = EXISTS(listing_promotions activa con ends_at > :now)`, donde `:now` viene del reloj (data-model.md › `listing_promotions.status`, `listing_promotions.ends_at`).
  - Orden `is_promoted DESC, published_at DESC`, paginación de máximo 50 y respuesta `{items, page, pageSize, total, shopPromotions: []}`.
- [X] T065 [US2] Implementar el handler `GET /listings` ♻️ en `backend/internal/listings/handler.go`, con caché `search:{v}:{sha1(q,zones,page)}` y TTL de 60 s mediante `cache.Version("search:v")` ([research.md §5](research.md))
- [X] T066 [P] [US2] Crear `frontend/src/components/ZoneFilter.tsx`: casillas de zonas, que inician con la zona del usuario + sus vecinas, o vacías para un visitante con el aviso "Elige al menos una zona". La selección vive en la URL (`?zones=`) para que se conserve al navegar y al compartir el enlace; no se guarda entre visitas
- [X] T067 [P] [US2] Crear `frontend/src/components/ListingCard.tsx`: miniatura, nombre, `formatMXN`, zona, fecha relativa y `Badge` "Promocionado"; una columna en el teléfono y de 2 a 4 columnas desde `md`
- [X] T068 [US2] Crear `frontend/src/features/explore/ExplorePage.tsx` (`/` y `/buscar?q=&zones=`): barra de búsqueda, `ZoneFilter`, rejilla de `ListingCard`, `EmptyState` "Sin resultados para «…»" sin sugerencias y paginación (depende de T066 y T067)
- [X] T069 [US2] Agregar a `frontend/src/features/listings/ListingDetailPage.tsx` el botón "Escribir al vendedor": para un visitante, redirige a `/entrar?volver=/publicacion/:id` (FR-030)

**Checkpoint**: El MVP P1 (US1 + US3 + US2) está completo: registrarse, publicar y encontrar piezas locales.

---

## Phase 6: User Story 4 - Chat en tiempo real entre comprador y vendedor (Priority: P2)

**Goal**: Conversaciones privadas por comprador y publicación, con mensajes enviados por REST y avisos por WebSocket en menos de 3 s, contador de no leídos e historial inalterable.

**Independent Test**: Dos compradores y un vendedor en ventanas separadas. Los mensajes llegan sin recargar, el contador aparece y se limpia, y ningún comprador ve la conversación del otro (quickstart US4).

### Tests for User Story 4

- [X] T070 [P] [US4] Escribir la prueba de integración en `backend/tests/integration/us4_chat_test.go`, que cubre:
  - Iniciar un chat sin sesión da 401; sobre una publicación propia, 400; sobre una no `active`, 409.
  - Iniciar dos veces devuelve la misma conversación.
  - Un tercero recibe 404 al leer la conversación.
  - Al enviar, se recibe `message.new` y `unread.updated` en un cliente WebSocket de prueba.
  - `POST /read` deja el contador en cero.
  - Una tienda aprobada puede chatear.

### Implementation for User Story 4

- [X] T071 [US4] Implementar el servicio de chat en `backend/internal/chat/service.go`:
  - `StartOrGet(listingID, buyerID)`: la publicación debe estar `active`, el comprador no puede ser el vendedor y la conversación es única (data-model.md › `conversations.buyer_id`, `conversations.listing_id`). Un `role=shop` requiere `users.status=active`.
  - `ListMine` ordenado por `conversations.last_message_at`.
  - `Messages(before, limit)`, solo para participantes.
  - `Send`: valida data-model.md › `messages.body`; el remitente debe ser participante (data-model.md › `messages.sender_id`); solo si la publicación está `active` o `reserved` (si no, 409 `CONVERSATION_READ_ONLY`); actualiza `last_message_at`.
  - `MarkRead` (data-model.md › `conversations.buyer_last_read_at`, `conversations.seller_last_read_at`).
  - `UnreadCount(userID)`.
- [X] T072 [US4] Implementar el hub en memoria en `backend/internal/chat/hub.go` (`userID → conexiones`, con `Register`, `Unregister`, `SendToUser(userID, event)` y `CloseUser(userID, code)`) y el endpoint `GET /ws` en `backend/internal/chat/ws.go`: autenticación por cookie, verificación de `Origin`, ping cada 25 s con timeout de 10 s, lectura descartada y eventos de [contracts/websocket.md](contracts/websocket.md)
- [X] T073 [US4] Implementar los handlers en `backend/internal/chat/handler.go`: `POST /listings/{id}/conversations`, `GET /conversations` (con filtro opcional `?listingId=`), `GET /conversations/{id}/messages`, `POST /conversations/{id}/messages` (emite `message.new` y `unread.updated` a través del hub), `POST /conversations/{id}/read` y `GET /me/unread-count`
- [X] T074 [P] [US4] Implementar el cliente WebSocket en `frontend/src/api/ws.ts`: conexión única, reconexión con espera de 1 s a 30 s, y al recibir eventos o reconectar invalida las queries `unread`, `conversations` y `messages:{id}` de TanStack Query
- [X] T075 [P] [US4] Crear `frontend/src/features/chat/InboxPage.tsx` (`/mensajes`): lista de conversaciones con la publicación, la contraparte, el último mensaje y un indicador de no leído
- [X] T076 [P] [US4] Crear `frontend/src/features/chat/ConversationPage.tsx` (`/mensajes/:id`): historial paginado hacia atrás, campo de envío fijo abajo en el teléfono, marca de leído al abrir y modo de solo lectura cuando `readOnly`
- [X] T077 [US4] Integrar el chat:
  - Contador de no leídos (`GET /me/unread-count` + WebSocket) en la pestaña Mensajes de `frontend/src/components/AppLayout.tsx`.
  - Botón "Escribir al vendedor" funcional (`POST /listings/{id}/conversations` → `/mensajes/:id`) en `frontend/src/features/listings/ListingDetailPage.tsx`.
  - Para el vendedor, la lista de sus conversaciones de esa publicación (`GET /conversations?listingId=`).

**Checkpoint**: Comprador y vendedor negocian en tiempo real con privacidad entre compradores.

---

## Phase 7: User Story 5 - Apartar, reactivar, vender y cerrar una publicación (Priority: P2)

**Goal**: El ciclo de vida completo de la publicación y el historial de solo lectura en el perfil del vendedor.

**Independent Test**: Apartar → no sale en la búsqueda y el chat existente sigue. Reactivar → reaparece. Vender a un comprador del chat → historial en el perfil sin chat y conversación de solo lectura (quickstart US5).

**Depends on**: US4, porque vender exige elegir al comprador entre las conversaciones.

### Tests for User Story 5

- [X] T078 [P] [US5] Escribir la prueba de integración en `backend/tests/integration/us5_lifecycle_test.go`, que cubre:
  - Transiciones válidas e inválidas de [data-model.md › Transiciones › Publicación](data-model.md).
  - `reserved` no sale en la búsqueda y no admite conversaciones nuevas (409), pero la existente sí acepta mensajes.
  - `sell` con un `buyerId` sin conversación da 400 `BUYER_NOT_IN_CONVERSATIONS`.
  - Después de `sold` o `closed`, los mensajes dan 409 y se emite `conversation.readonly`.
  - `GET /users/{id}/history` solo lista `sold` y `closed`.

### Implementation for User Story 5

- [X] T079 [US5] Implementar las transiciones en `backend/internal/listings/lifecycle.go`: `Reserve`, `Reactivate`, `Sell(buyerID)` y `Close`.
  - Valida data-model.md › `listings.status` y `listings.buyer_id` (debe tener una conversación en la publicación).
  - Fija data-model.md › `listings.closed_at`.
  - Hace bump de `search:v` e invalida `profile:{seller}` y `profile:{buyer}`.
  - Al pasar a `sold` o `closed`, emite `conversation.readonly` a los participantes a través del hub.
- [X] T080 [US5] Agregar a `backend/internal/listings/handler.go` los handlers `POST /listings/{id}/reserve`, `/reactivate`, `/sell` y `/close`, solo para el dueño
- [X] T081 [US5] Agregar `GET /users/{id}/history` (publicaciones `sold` y `closed`, sin las ocultas por moderación, paginado) en `backend/internal/users/handler.go`, y `salesCount` (data-model.md › `listings.status`=`sold`) al DTO `PublicUser` en `backend/internal/users/service.go`
- [X] T082 [P] [US5] Crear `frontend/src/features/listings/SellerActions.tsx`: botones Apartar, Reactivar y Cerrar, y el diálogo "Marcar vendida" con selector de comprador alimentado por `GET /conversations?listingId=`; se integra en `ListingDetailPage.tsx` y `MyListingsPage.tsx`
- [X] T083 [US5] Mostrar el historial de solo lectura (vendidas y cerradas, sin botón de chat) en `frontend/src/features/profile/PublicProfilePage.tsx`, y el aviso "Apartado" sin botón de chat para quien llegue por enlace directo en `frontend/src/features/listings/ListingDetailPage.tsx` (después de T082: las dos tareas editan ListingDetailPage.tsx)

**Checkpoint**: El vendedor controla el estado de cada pieza y su historial queda público en solo lectura.

---

## Phase 8: User Story 6 - Avalar a otros usuarios para desbloquear la publicación (Priority: P2)

**Goal**: Avales entre personas que desbloquean la publicación al alcanzar el mínimo configurado, se pueden retirar y se muestran en los perfiles y en las publicaciones.

**Independent Test**: Tres usuarios desbloqueados avalan a uno nuevo, que queda desbloqueado; al retirarse un aval, ya no puede crear publicaciones nuevas (quickstart US6).

### Tests for User Story 6

- [X] T084 [P] [US6] Escribir pruebas unitarias de las transiciones de desbloqueo en `backend/internal/trust/transitions_test.go`: llega al mínimo, baja del mínimo, `revoked` ignora los avales, `reset` recalcula y cambiar el mínimo no recalcula
- [X] T085 [P] [US6] Escribir la prueba de integración en `backend/tests/integration/us6_endorsements_test.go`, que cubre: un avalador bloqueado da 403; auto-aval, 400; aval duplicado, 409; con 3 avales se desbloquea; al retirar uno se bloquea (no puede crear, pero las existentes siguen); y `endorsementCount` aparece en `GET /users/{id}` y en `GET /listings/{id}`

### Implementation for User Story 6

- [X] T086 [US6] Implementar `Endorse` y `Withdraw` en `backend/internal/trust/service.go`, en una transacción:
  - Valida data-model.md › `endorsements.endorser_id` (rider activo y desbloqueado) y `endorsements.endorsee_id` (rider distinto).
  - Aplica las transiciones de data-model.md › `users.unlock_status` con el mínimo vigente de `settings`.
  - Expone `RecalculateEndorsees(endorserID)` para usarlo al suspender (US8).
  - Invalida `profile:{endorsee}`.
- [X] T087 [US6] Agregar `GET /users/{id}/endorsement` (estado de quien mira, sin caché), `POST /users/{id}/endorsement` y `DELETE /users/{id}/endorsement` en `backend/internal/trust/handler.go`, y `endorsementCount` al DTO `PublicUser` en `backend/internal/users/service.go`, que también lo devuelve el vendedor en `GET /listings/{id}` (FR-029)
- [X] T088 [P] [US6] Crear `frontend/src/features/trust/EndorseButton.tsx` ("Avalar" / "Retirar aval", o deshabilitado con su explicación si quien mira no está desbloqueado) y mostrarlo en `frontend/src/features/profile/PublicProfilePage.tsx`; el estado inicial del botón se obtiene de `GET /users/{id}/endorsement`
- [X] T089 [P] [US6] Crear `frontend/src/features/trust/UnlockStatusCard.tsx` (avales actuales, faltantes y cómo conseguirlos) y usarlo en `PublishPage.tsx` y `MyAccountPage.tsx`; agregar el contador de avales a la tarjeta del vendedor en `ListingDetailPage.tsx`

**Checkpoint**: La comunidad desbloquea vendedores sin intervención del administrador.

---

## Phase 9: User Story 7 - Calificar la transacción (Priority: P2)

**Goal**: Calificación mutua de 1 a 5 estrellas tras una venta, con avisos de calificación pendiente y la reputación visible en los perfiles.

**Independent Test**: Tras una venta, comprador y vendedor se califican y los perfiles muestran el nuevo promedio y el comentario. Una segunda calificación o la de un tercero se rechazan (quickstart US7).

**Depends on**: US5 (estado `sold` con `buyer_id`).

### Tests for User Story 7

- [X] T090 [P] [US7] Escribir la prueba de integración en `backend/tests/integration/us7_ratings_test.go`, que cubre: `GET /me/pending-ratings` para los dos participantes; calificar está bien; calificar de nuevo da 409 `ALREADY_RATED`; un tercero da 403 `NOT_A_PARTICIPANT`; una publicación no vendida da 409; el promedio se actualiza en `GET /users/{id}`; y una tienda compradora recibe la calificación

### Implementation for User Story 7

- [X] T091 [US7] Implementar el servicio de calificaciones en `backend/internal/ratings/service.go`:
  - `Pending(userID)`.
  - `Create`: valida data-model.md › `ratings.listing_id` (la publicación está `sold`), `ratings.rater_id` (es vendedor o `listings.buyer_id`), `ratings.ratee_id` (la contraparte), `ratings.stars` y `ratings.comment`; invalida `profile:{ratee}`.
  - `Summary(userID)` → `{ratingAvg, ratingCount}`.
  - `List(userID)` paginado.
- [X] T092 [US7] Implementar los handlers en `backend/internal/ratings/handler.go`: `GET /me/pending-ratings`, `POST /listings/{id}/ratings` y `GET /users/{id}/ratings`; agregar `ratingAvg`/`ratingCount` al DTO `PublicUser` en `backend/internal/users/service.go`
- [X] T093 [P] [US7] Crear `frontend/src/features/ratings/PendingRatingsPage.tsx` (`/calificaciones`) con `RatingForm.tsx` (selector de estrellas accesible y comentario opcional) y un aviso de calificaciones pendientes en `frontend/src/components/AppLayout.tsx`
- [X] T094 [P] [US7] Mostrar el promedio, el número de calificaciones, las ventas y la lista de comentarios en `frontend/src/features/profile/PublicProfilePage.tsx`, y el promedio en la tarjeta del vendedor de `ListingDetailPage.tsx`

**Checkpoint**: Cada venta deja reputación verificable.

---

## Phase 10: User Story 8 - Administración: zonas, usuarios, moderación y reportes (Priority: P2)

**Goal**: Ficha completa de usuarios, reportes, moderación (ocultar y suspender), configuración global y métricas de éxito. Las zonas ya se hicieron en la fase Foundational.

**Independent Test**: El administrador revisa la ficha de un usuario, atiende un reporte ocultando la publicación, suspende una cuenta, cambia el mínimo de avales y ve las métricas (quickstart US8).

### Tests for User Story 8

- [X] T095 [P] [US8] Escribir la prueba de integración en `backend/tests/integration/us8_admin_test.go`, que cubre:
  - `POST /reports` y que el reporte aparezca en `GET /admin/reports`.
  - `hide` saca la publicación de la búsqueda y da 404 público.
  - `suspend` borra las sesiones, cierra el WebSocket con el código 4001, excluye sus publicaciones de la búsqueda y recalcula a sus avalados.
  - `resolve confirmed_fraud` se refleja en `GET /admin/metrics`.
  - `PUT /admin/settings` aplica de inmediato.
  - La ficha incluye el teléfono y las conversaciones.
  - Un no-admin recibe 403 `ADMIN_ONLY`.

### Implementation for User Story 8

- [X] T096 [P] [US8] Implementar los reportes en `backend/internal/reports/service.go` y `backend/internal/reports/handler.go`:
  - `POST /reports`: valida data-model.md › `reports.target_type`, `reports.target_listing_id`, `reports.target_user_id` y `reports.reason`.
  - `GET /admin/reports?status=`.
  - `POST /admin/reports/{id}/resolve`: valida data-model.md › `reports.resolution` y fija `reports.status=resolved`.
- [X] T097 [US8] Implementar la gestión de usuarios en `backend/internal/admin/users.go`:
  - `GET /admin/users?q=&role=&status=`.
  - `GET /admin/users/{id}`: ficha con `rider_profiles.phone`, avales dados y recibidos, publicaciones en todos los estados, compras (`listings.buyer_id`), ventas, calificaciones y promociones.
  - `GET /admin/users/{id}/conversations` y `GET /admin/conversations/{id}/messages`.
- [X] T098 [US8] Implementar `POST /admin/users/{id}/suspend` y `/reactivate` en `backend/internal/admin/users.go`: cambian data-model.md › `users.status`, borran las sesiones, cierran el WebSocket con `hub.CloseUser(id, 4001)`, ejecutan `trust.RecalculateEndorsees` y hacen bump de `search:v` (depende de T086 y T072)
- [X] T099 [P] [US8] Implementar `POST /admin/listings/{id}/hide` y `/unhide` en `backend/internal/admin/listings.go` (data-model.md › `listings.moderation_hidden`), con bump de `search:v`
- [X] T100 [P] [US8] Implementar `GET /admin/settings` y `PUT /admin/settings` en `backend/internal/settings/handler.go`: validan data-model.md › `settings.min_endorsements`, `settings.listing_promo_price_cents`, `settings.shop_promo_monthly_price_cents` y `settings.payment_instructions`, e invalidan la caché `settings`
- [X] T101 [P] [US8] Implementar `GET /admin/metrics?from=&to=` en `backend/internal/admin/metrics.go`: `soldCount`, `soldWithRatingCount`, `ratedSalesWithConfirmedFraud` (ventas calificadas cuya publicación, vendedor o comprador tiene un reporte con data-model.md › `reports.resolution`=`confirmed_fraud`), `ratedSalesFraudPct` y `confirmedFraudReports` (SC-009, SC-010)
- [X] T102 [P] [US8] Crear `frontend/src/features/reports/ReportButton.tsx`: diálogo con el motivo y confirmación en es-MX; integrarlo en `ListingDetailPage.tsx` y `PublicProfilePage.tsx`
- [X] T103 [US8] Ampliar `frontend/src/features/admin/UsersPage.tsx` con filtros por rol y estado, y crear `frontend/src/features/admin/UserDetailPage.tsx`: ficha completa con pestañas Publicaciones, Compras, Ventas, Avales, Calificaciones y Conversaciones (visor de mensajes), y acciones Suspender, Reactivar y Desbloqueo
- [X] T104 [P] [US8] Crear `frontend/src/features/admin/ReportsPage.tsx`: lista abierta o resuelta con enlace a lo reportado, acciones Ocultar publicación y Suspender, y resolución con las opciones Estafa confirmada, Otro confirmado o Descartado
- [X] T105 [P] [US8] Crear `frontend/src/features/admin/SettingsPage.tsx` (precios en pesos, mínimo de avales e instrucciones de pago) y `frontend/src/features/admin/MetricsPage.tsx` (tarjetas con los 5 indicadores y un rango de fechas)

**Checkpoint**: El administrador modera y mide el éxito del negocio desde el panel.

---

## Phase 11: User Story 9 - Promocionar una publicación por un mes (Priority: P3)

**Goal**: Solicitud de promoción por 30 días con pago fuera de la app, activación por el administrador, prioridad en la búsqueda y vencimiento automático sin tareas programadas.

**Independent Test**: Solicitar, que el administrador active, y comprobar que la publicación aparece primero con la marca "Promocionado"; con el reloj falso, a los 30 días vuelve al orden normal (quickstart US9).

### Tests for User Story 9

- [X] T106 [P] [US9] Escribir la prueba de integración en `backend/tests/integration/us9_listing_promo_test.go`, que cubre:
  - La solicitud copia el precio vigente.
  - Una segunda solicitud pendiente da 409 `PROMOTION_ALREADY_PENDING`.
  - Al activar, se fija `ends_at = activated_at + 30 días` y la publicación va primero en la búsqueda.
  - Con el reloj falso a +30 días, `derivedStatus=expired` y vuelve al orden cronológico.
  - Al vender una publicación promocionada, sale de la búsqueda.
  - Rechazar funciona.

### Implementation for User Story 9

- [X] T107 [US9] Implementar en `backend/internal/promotions/service.go`:
  - `RequestListingPromotion`: la publicación debe estar `active` y no tener otra solicitud `pending` ni una promoción vigente; copia data-model.md › `listing_promotions.price_cents` desde `settings`.
  - `Activate(type, id)` y `Reject(type, id)`: validan data-model.md › `listing_promotions.status` y calculan `listing_promotions.activated_at` y `listing_promotions.ends_at` con el reloj; hacen bump de `search:v`.
  - `MyPromotions(userID)` con `derivedStatus`.
- [X] T108 [US9] Implementar los handlers en `backend/internal/promotions/handler.go` (`POST /listings/{id}/promotion-requests`, `GET /me/promotions` y `GET /payment-info` ♻️) y en `backend/internal/admin/promotions.go` (`GET /admin/promotions?type=&status=` y `POST /admin/promotions/{type}/{id}/activate|reject`)
- [X] T109 [P] [US9] Crear `frontend/src/features/promotions/PromoteListingDialog.tsx`: muestra el precio con `formatMXN` y las instrucciones de pago, y confirma la solicitud; se integra en `SellerActions.tsx`
- [X] T110 [P] [US9] Crear `frontend/src/features/promotions/MyPromotionsPage.tsx` (`/promociones`: estado y fecha de fin) y `frontend/src/features/admin/PromotionsPage.tsx` (pendientes con Activar o Rechazar, y vigentes y pasadas)

**Checkpoint**: Hay una fuente de ingresos para vendedores operando sin pasarela de pagos.

---

## Phase 12: User Story 10 - Tienda: registro aprobado, compra y promoción de servicios (Priority: P3)

**Goal**: Cuentas de tienda con aprobación, que compran por chat, no pueden vender y promocionan servicios por palabras clave mostradas en un espacio aparte de los resultados.

**Independent Test**: Registrar una tienda; antes de aprobarla no puede chatear; el administrador la aprueba; la tienda solicita la promoción `cadena, ajuste` por 2 meses ($598.00 MXN) y el administrador la activa; al buscar "cadena", aparece el recuadro "Promoción de tienda"; al buscar "llanta", no aparece (quickstart US10).

### Tests for User Story 10

- [X] T111 [P] [US10] Escribir la prueba de integración en `backend/tests/integration/us10_shops_test.go`, que cubre:
  - El registro queda en `pending_review`; chatear o promocionar da 403 `SHOP_PENDING_REVIEW`.
  - Aprobar funciona; publicar sigue dando 403 `SHOP_CANNOT_SELL`.
  - La promoción calcula `total = mensual × meses`.
  - La búsqueda "cadena" con la zona de la tienda incluye `shopPromotions` (máximo 3, de la activada más recientemente a la más antigua); "llanta" no las incluye; una zona no filtrada no las incluye.
  - Vence a los `30 × meses` días.
  - El perfil público de la tienda muestra la dirección y el teléfono, pero no el correo.

### Implementation for User Story 10

- [X] T112 [US10] Implementar el registro de tienda en `backend/internal/auth/service.go` y el handler `POST /auth/register/shop` (multipart con logo) en `backend/internal/auth/handler.go`: valida data-model.md › `shop_profiles.business_name`, `shop_profiles.address`, `shop_profiles.phone` y `shop_profiles.logo_path`; el estado inicial es data-model.md › `users.status`=`pending_review`
- [X] T113 [US10] Agregar el middleware `RequireApprovedIfShop` en `backend/internal/platform/httpx/session.go` y aplicarlo a las rutas de chat (`POST /listings/{id}/conversations` y `POST /conversations/{id}/messages`) y de promociones de tienda (403 `SHOP_PENDING_REVIEW`)
- [X] T114 [P] [US10] Implementar `POST /admin/shops/{id}/approve` y `/reject` en `backend/internal/admin/shops.go`: cambian data-model.md › `users.status` y fijan `shop_profiles.reviewed_by` y `shop_profiles.reviewed_at`
- [X] T115 [US10] Implementar `RequestShopPromotion` en `backend/internal/promotions/service.go` y el handler `POST /shop/promotions` (multipart) en `backend/internal/promotions/handler.go`:
  - Normaliza las palabras clave con `textnorm` (data-model.md › `shop_promotions.keywords`).
  - Valida data-model.md › `shop_promotions.title`, `shop_promotions.description`, `shop_promotions.image_path` y `shop_promotions.months`.
  - Copia `shop_promotions.unit_price_cents` y calcula `shop_promotions.total_cents`.
  - La activación (ya implementada en T107) calcula `shop_promotions.ends_at` como `30 × months` días.
- [X] T116 [US10] Agregar la coincidencia de promociones de tienda en `backend/internal/listings/search.go`: si `q` está vacío, `shopPromotions` es `[]` (las publicaciones se listan normalmente, como pide FR-025); si hay texto, filtra `shop_promotions.keywords && palabras_buscadas`, estado vigente (`shop_promotions.status='active'` y `shop_promotions.ends_at > :now`) y zona de la tienda dentro del filtro; ordena por `activated_at DESC` con un máximo de 3; se incluye en la respuesta cacheada (FR-044)
- [X] T117 [US10] Agregar el DTO público de tienda (razón social, logo, dirección, teléfono del negocio, zona, calificaciones, **sin** `users.email`) en `backend/internal/users/service.go`, y `GET /shops/{id}/promotions` (vigentes) en `backend/internal/promotions/handler.go`
- [X] T118 [P] [US10] Crear `frontend/src/features/shops/RegisterShopPage.tsx` (`/registro/tienda`) y un aviso persistente "Tu cuenta está en revisión" en `frontend/src/components/AppLayout.tsx` para tiendas en `pending_review`; ocultar "Publicar" en la barra para `role=shop`
- [X] T119 [P] [US10] Crear `frontend/src/features/shops/ShopPromotionForm.tsx` (título, descripción, imagen, palabras clave separadas por comas, meses de 1 a 12 y total calculado con `formatMXN`) y `frontend/src/features/shops/ShopProfilePage.tsx` (`/tienda/:id`)
- [X] T120 [P] [US10] Crear `frontend/src/components/ShopPromoBox.tsx`: recuadro rotulado "Promoción de tienda", separado de la rejilla de resultados y con enlace a la tienda; integrarlo en `frontend/src/features/explore/ExplorePage.tsx`
- [X] T121 [US10] Agregar la aprobación de tiendas (filtro "Tiendas en revisión" con Aprobar o Rechazar) en `frontend/src/features/admin/UsersPage.tsx`

**Checkpoint**: Las 10 historias funcionan y se pueden probar de forma independiente.

---

## Phase 13: Polish & Cross-Cutting Concerns

**Purpose**: Verificación transversal de la constitución, el rendimiento, la privacidad y la publicación.

- [X] T122 [P] Escribir la prueba de privacidad en `backend/tests/integration/privacy_test.go`: recorre todos los endpoints públicos (`GET /users/{id}`, `/listings`, `/listings/{id}`, `/shops/{id}/promotions` y los eventos WebSocket) y verifica que nunca aparecen data-model.md › `users.email` ni `rider_profiles.phone`; verifica que dos compradores no ven sus conversaciones mutuas (SC-006)
- [X] T123 [P] Escribir la prueba de rendimiento en `backend/tests/integration/perf_search_test.go`: inserta 1,000 publicaciones activas en 3 zonas y verifica que `GET /listings?q=…` responde en menos de 300 ms sin caché, con p95 en 20 corridas (respaldo de SC-003); además, extraer la carga de datos a un subcomando de desarrollo `api seed-demo --listings=1000` en `backend/cmd/api/seed.go`, que **se niega a correr si `APP_ENV=production`**. Es una herramienta de validación, no una función para usuarios
- [X] T124 [P] Configurar Playwright en `frontend/playwright.config.ts` con los proyectos `telefono` (390×844) y `escritorio`, y escribir `frontend/tests/e2e/core-flows.spec.ts` (registro → desbloqueo por admin → publicar → buscar → chat entre 2 contextos → apartar → vender → calificar) con la aserción de que no hay desplazamiento horizontal en el teléfono
- [X] T125 [P] Agregar los encabezados de seguridad (`Content-Security-Policy` con `self`, `X-Content-Type-Options`, `Referrer-Policy` y `Permissions-Policy`) en `backend/internal/web/web.go`, y un límite de tamaño de cuerpo (50 MB para multipart y 1 MB para JSON) en `backend/cmd/api/main.go`
- [X] T126 Revisar los textos en es-MX y el formato MXN en todas las pantallas de `frontend/src/` y en el catálogo `backend/internal/platform/httpx/errors.go` (FR-052, SC-011); corregir cualquier texto en inglés o precio sin `formatMXN`
- [X] T127 Ejecutar la validación completa de [quickstart.md](quickstart.md) §2, §4 y §5 (tabla US1–US10 y revisión transversal) en modo teléfono y escritorio; registrar el resultado en `specs/001-marketplace-ciclistas/checklists/validation.md`
- [X] T128 Probar el despliegue del perfil `vps` (Caddy + HTTPS) y la imagen en un PaaS según [quickstart.md §6](quickstart.md); documentar los ajustes encontrados en `deploy/README.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no tiene dependencias.
- **Foundational (Phase 2)**: depende de Setup y **bloquea todas las historias**.
- **Historias (Phases 3–12)**: dependen de Foundational y se encadenan según la tabla de abajo.
- **Polish (Phase 13)**: depende de las historias que se vayan a entregar.

### User Story Dependencies

| Historia | Depende de | Motivo |
|----------|-----------|--------|
| US1 (P1) | Foundational | — |
| US3 (P1) | US1 | El vendedor necesita una cuenta |
| US2 (P1) | US3 (para demostrar con datos reales; la prueba usa fixtures y puede ir en paralelo) | — |
| US4 (P2) | US3 | Se chatea sobre una publicación |
| US5 (P2) | US4 | Vender exige elegir al comprador del chat |
| US6 (P2) | US3 (estado de desbloqueo de T055) | Puede ir en paralelo con US4 y US5 |
| US7 (P2) | US5 | Solo se califica lo vendido |
| US8 (P2) | US4 (hub, para suspender) y US6 (recálculo de avales) | Los reportes, ocultar y la configuración pueden empezar antes |
| US9 (P3) | US2 (orden por promoción) | Puede ir en paralelo con US6 a US8 |
| US10 (P3) | US4 (chat), US9 (activación de promociones) y US2 (búsqueda) | — |

Orden recomendado para una persona: **Setup → Foundational → US1 → US3 → US2 → US4 → US5 → US6 → US7 → US8 → US9 → US10 → Polish**.

### Within Each User Story

- La prueba de integración se escribe primero y debe fallar.
- Servicio → handler → frontend.
- Las tareas del frontend marcadas [P] de una misma historia tocan archivos distintos.
- La historia se cierra al pasar su prueba y su fila del quickstart.

### Parallel Opportunities

- Setup: T003 a T007 en paralelo después de T001 y T002.
- Foundational: las migraciones T009 a T012 en paralelo (después de T008); los modelos T013 a T018 en paralelo; la plataforma T021 a T024 y T026 a T029 en paralelo; el frontend T036 a T039 en paralelo con todo el backend.
- Después de US3: US4 y US6 pueden avanzar en paralelo; US9 puede avanzar en paralelo con US6 a US8.

---

## Parallel Example: Foundational

```bash
# Migraciones (después de T008):
Task: "T009 0002_zones_users.sql"
Task: "T010 0003_listings.sql"
Task: "T011 0004_trust_chat_ratings.sql"
Task: "T012 0005_promotions_reports_settings.sql"

# Plataforma y frontend base en paralelo:
Task: "T022 cache.go"   Task: "T027 images.go"   Task: "T037 client.ts"   Task: "T038 format.ts"
```

## Parallel Example: User Story 1

```bash
# Después de T046–T048 (backend), todas las pantallas a la vez:
Task: "T049 RegisterPage.tsx"
Task: "T050 LoginPage.tsx"
Task: "T051 ForgotPasswordPage.tsx + ResetPasswordPage.tsx"
Task: "T052 MyAccountPage.tsx"
Task: "T053 PublicProfilePage.tsx"
```

## Parallel Example: User Story 8

```bash
Task: "T096 reports service + handler"
Task: "T099 admin/listings.go (ocultar)"
Task: "T100 settings handler"
Task: "T101 admin/metrics.go"
Task: "T102 ReportButton.tsx"   Task: "T104 ReportsPage.tsx"   Task: "T105 SettingsPage + MetricsPage"
```

---

## Implementation Strategy

### MVP First (P1: US1 + US3 + US2)

1. Completar Setup y Foundational.
2. US1: registro y perfil. **Validar** con su fila del quickstart.
3. US3: publicar, con desbloqueo por el administrador. **Validar**.
4. US2: buscar por zona. **Validar**.
5. **Detenerse y publicar** (perfil `vps` o PaaS). La app ya sustituye la búsqueda en los grupos de WhatsApp, aunque el contacto todavía requiere chat (US4).

> Si se quiere un MVP más pequeño (solo US1), solo sirve como demo interna: sin US3 y US2 no hay valor para el usuario final.

### Incremental Delivery

1. MVP P1 → publicar.
2. \+ US4 (chat) + US5 (ciclo de vida): ya se concretan ventas dentro de la app → publicar.
3. \+ US6 (avales) + US7 (calificaciones): el modelo de confianza completo, que es el éxito de negocio → publicar.
4. \+ US8 (moderación y métricas): listo para crecer con seguridad → publicar.
5. \+ US9 y US10 (ingresos: promociones y tiendas) → publicar.

---

## Notes

- [P] significa archivos distintos y sin dependencias pendientes.
- Cada tarea con restricciones de datos cita `data-model.md › tabla.campo`. Esa es la fuente canónica, no se duplica aquí.
- Principio III: si durante la implementación surge algo que no está en la spec (por ejemplo, filtros por categoría o plurales en la búsqueda), se anota como propuesta y **no** se construye.
- Hacer commit al terminar cada tarea o grupo lógico; detenerse en cada checkpoint para validar la historia.
