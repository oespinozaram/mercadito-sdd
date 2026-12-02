---

description: "Lista de tareas: verificación de la cuenta al registrarse"
---

# Tasks: Verificación de la cuenta al registrarse

**Input**: Design documents from `/specs/003-account-verification/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: se incluyen. La convención del proyecto pide una prueba de integración por historia, FR-019
exige no regresión y el plan ([plan.md › Testing](plan.md#technical-context)) define las nuevas. El
envío real por Gmail se valida a mano (T050).

**Organization**: las tareas se agrupan por historia de usuario. Cada historia se prueba de forma
independiente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: se puede hacer en paralelo (archivos distintos, sin dependencias pendientes).
- **[Story]**: historia a la que pertenece (US1 a US5).
- Las rutas son relativas a la raíz del repositorio.
- No se hacen commits salvo que se pidan. No se reformatean archivos fuera de la tarea.

---

## Phase 1: Setup (Línea base)

**Purpose**: dejar constancia de que todo pasa **antes** del cambio (FR-019, SC-008).

- [X] T001 Ejecutar `cd backend && go test ./...` (requiere Docker) y `cd frontend && npm test` (desde `C:\…` con mayúscula). Anotar resultado y duración en `specs/003-account-verification/checklists/baseline.md`. Lo que ya falle se anota como preexistente.

---

## Phase 2: Foundational (Bases compartidas)

**Purpose**: el dato "correo verificado", su lectura en sesión y el arnés. Al terminar, la app se
comporta igual que antes y toda la suite anterior pasa.

**⚠️ CRITICAL**: no empezar ninguna historia hasta terminar esta fase.

- [X] T002 Crear `backend/migrations/0006_email_verification.sql` (goose, `Up` y `Down`, una sola transacción):
  - Columna según [data-model.md §1](data-model.md#1-usuario-users-existente): data-model.md `users.email_verified_at`. Después, `UPDATE users SET email_verified_at = now()` sin condición (FR-020).
  - Tabla según [data-model.md §2](data-model.md#2-enlace-de-verificación-email_verifications-nueva): data-model.md `email_verifications.user_id`, data-model.md `email_verifications.token_hash`, data-model.md `email_verifications.expires_at`, data-model.md `email_verifications.created_at` y data-model.md `email_verifications.updated_at` (estos dos con `DEFAULT now()`, como las demás tablas).
  - `Down` elimina la tabla y la columna.
- [X] T003 En `backend/internal/users/model.go`, agregar `User.EmailVerifiedAt *time.Time` (data-model.md `users.email_verified_at`). Depende de T002.
- [X] T004 [P] En `backend/internal/platform/httpx/errors.go`, agregar al catálogo `EMAIL_NOT_VERIFIED` y `VERIFICATION_LINK_INVALID`, con estado y mensaje de [contracts/api.md › Errores nuevos](contracts/api.md#errores-nuevos).
- [X] T005 En `backend/internal/platform/httpx/session.go` ([research.md §3](research.md#3-administradores) y [§8](research.md#8-cómo-se-impide-el-uso-sin-verificar)):
  - Agregar `Principal.EmailVerified bool` y `principalRow.EmailVerified`. `Lookup` lo calcula con `(u.role = 'admin' OR u.email_verified_at IS NOT NULL) AS email_verified`.
  - Agregar `func RequireVerified() gin.HandlerFunc`: con sesión y `EmailVerified == false` responde `EMAIL_NOT_VERIFIED`; sin sesión o verificada, sigue. **No se monta todavía** (T021).
  - Depende de T002 y T004.
- [X] T006 En `backend/internal/users/service.go`, agregar `Me.EmailVerified *bool` con JSON `emailVerified,omitempty` (la propia cuenta siempre lo recibe; `backend/internal/admin/users.go` lo quita de la ficha, que reutiliza `Me`), leído en `loadRow` con la misma expresión de T005. No agregarlo a `PublicUser` (FR-021). Depende de T002.
- [X] T007 Separar las rutas que una cuenta sin verificar conserva, en `backend/internal/app/app.go`, `backend/internal/app/stories.go` y `backend/internal/auth/handler.go`:
  - En `backend/internal/app/app.go`, crear `account := api.Group("", httpx.RequireSession())` y pasarlo a `registerStories`.
  - En `backend/internal/app/stories.go`, recibir `account` y pasarlo a `auth.Handler.Register(public, account)`.
  - En `backend/internal/auth/handler.go`, montar ahí `POST /auth/logout` y `GET /auth/me`.
  - El comportamiento no cambia. Depende de T005.
- [X] T008 En `backend/tests/integration/harness_test.go` y `backend/tests/integration/fixtures_test.go` ([research.md §12](research.md#12-pruebas-de-specs-anteriores)):
  - `CaptureMail.Send` guarda los correos con asunto `Verifica tu correo de Mercadito Biker` en una lista aparte `Verifications`; `Sent`, `Count` y `LastToken` quedan como están. Agregar `VerificationCount()` y `LastVerificationToken(t)`.
  - `Client.JSON` y `Client.Multipart`: en rutas `/auth/register/*`, si el cuerpo **no tiene la clave** `passwordConfirm`, completarla con `password` en una copia. No tocar `Client.Raw`.
  - `CreateRider` y `CreateShop` ejecutan `UPDATE users SET email_verified_at = now() WHERE id = ?`.
  - Agregar `CreateUnverifiedRider(name, zoneID)` y `CreateUnverifiedShop(name, zoneID)`, sin ese `UPDATE`; compartir código con los anteriores.
  - Depende de T002.
- [X] T009 [P] En `frontend/src/api/types.ts`, agregar `Me.emailVerified: boolean`.
- [X] T010 Ejecutar `cd backend && go build ./... && go test ./...` y `cd frontend && npx tsc -b && npm test`: todo pasa **sin modificar ninguna prueba** (solo el arnés). Depende de T002 a T009.

**Checkpoint**: bases listas, sin cambios visibles.

---

## Phase 3: User Story 1 - Verificar el correo de la cuenta (Priority: P1) 🎯 MVP

**Goal**: al registrarse, la cuenta queda sin verificar y recibe un correo; con el enlace y el botón
queda verificada.

**Independent Test**: registrarse, tomar el enlace, pulsar "Verificar mi correo" y ver la confirmación
([quickstart.md › Historia 1](quickstart.md#historia-1-verificar-el-correo)).

### Tests for User Story 1 ⚠️ (escribir primero; deben fallar)

- [X] T011 [US1] Crear `backend/tests/integration/us11_verification_test.go` con `TestUS11_VerificarCorreo`:
  - Registrar ciclista y tienda: 201, sesión abierta, `emailVerified: false` y 1 correo a su dirección con el enlace `{APP_URL}/verificar?token=`, "24 horas" y "ignora este correo".
  - Confirmar desde un cliente **sin sesión**: 200 `alreadyVerified: false`; la sesión original ve `emailVerified: true` en `/auth/me` sin volver a entrar (FR-016).
  - Repetir: 200 `alreadyVerified: true`. Inventado o vacío: 400 `VERIFICATION_LINK_INVALID`.
  - `GET` a la ruta de confirmación no verifica (FR-008).
  - Reloj: a las 23 h 59 min sirve; a las 24 h no, y la cuenta sigue sin verificar.
  - Si el envío falla (un `mail.Sender` que devuelve error), el registro responde 201 (FR-011). Agregar al arnés una `EnvOption` para inyectarlo.
  - Cuenta suspendida: confirmar no cambia `status`. Restablecer la contraseña no verifica. El administrador ve `emailVerified: true`. `GET /users/:id` y `GET /admin/users` no contienen `emailVerified` ni `email_verified` (FR-021).
  - Depende de T008.
- [X] T012 [P] [US1] Crear `frontend/tests/unit/verifyEmail.test.tsx` para `VerifyEmailPage`: abrir la página no llama a la API; el botón llama a `POST /auth/verification/confirm`; muestra los tres resultados (verificado, ya estaba verificado, enlace que no sirve con cómo pedir otro); sin `token` muestra el tercero.

### Implementation for User Story 1

- [X] T013 [US1] Crear `backend/internal/auth/verification.go` ([research.md §4](research.md#4-enlace-de-verificación), [§6](research.md#6-envío-del-correo)):
  - `issueVerification(tx, userID) (token string, err error)`: `INSERT … ON CONFLICT (user_id) DO UPDATE` de data-model.md `email_verifications.user_id`, data-model.md `email_verifications.token_hash` y data-model.md `email_verifications.expires_at` (según `Clock`); en el conflicto también data-model.md `email_verifications.updated_at`.
  - `sendVerification(ctx, email, token)`: asunto y cuerpo de [contracts/api.md › Correo](contracts/api.md#correo). Un error se registra con `slog.Error` y `mail.Explain(err)`, sin destinatario ni enlace, y no se devuelve.
  - `ConfirmEmail(ctx, token) (alreadyVerified bool, err error)`: transacción con `FOR UPDATE` y la tabla de [data-model.md §4](data-model.md#4-resultado-de-usar-un-enlace), en ese orden. Escribe data-model.md `users.email_verified_at` con `Clock`.
  - Depende de T003 y T004.
- [X] T014 [US1] En `backend/internal/auth/service.go`, `RegisterRider` y `RegisterShop` llaman a `issueVerification` **dentro** de su transacción y a `sendVerification` **después** de confirmarla. Depende de T013.
- [X] T015 [US1] En `backend/internal/auth/handler.go`, montar `POST /auth/verification/confirm` en el grupo público, con la entrada y salida de [contracts/api.md › Rutas nuevas](contracts/api.md#rutas-nuevas). Depende de T013.
- [X] T016 [P] [US1] Crear `frontend/src/features/auth/VerifyEmailPage.tsx` (`/verificar`): botón "Verificar mi correo" y los tres resultados; al verificar, invalida `['me']`.
- [X] T017 [P] [US1] Crear `frontend/src/features/auth/VerifyEmailNotice.tsx`: "Revisa tu correo", la dirección de `me.email`, sugerencia de revisar "spam" y "Cerrar sesión" (con `useLogout`).
- [X] T018 [US1] En `frontend/src/routes.tsx`, agregar `verificar` (`VerifyEmailPage`) y `verifica-tu-correo` (`VerifyEmailNotice`; sin sesión redirige a `/entrar`, ya verificada a `/`). En `frontend/src/features/auth/RegisterPage.tsx` y `frontend/src/features/shops/RegisterShopPage.tsx`, navegar a `/verifica-tu-correo` al registrarse. Depende de T016 y T017.

**Checkpoint**: T011 y T012 pasan. El correo se puede verificar; todavía no se limita nada.

---

## Phase 4: User Story 2 - Uso limitado mientras no se verifica (Priority: P1)

**Goal**: sin correo verificado solo hay listado y detalle; buscar y filtrar requiere cuenta verificada,
también para el visitante.

**Independent Test**: recorrer la app con una cuenta sin verificar y sin sesión
([quickstart.md › Historia 2](quickstart.md#historia-2-uso-limitado)).

### Tests for User Story 2 ⚠️ (escribir primero; deben fallar)

- [X] T019 [US2] En `backend/tests/integration/us11_verification_test.go`, agregar `TestUS11_UsoLimitado`:
  - Tabla de `GET /listings` de [contracts/api.md](contracts/api.md#get-listings): verificado, administrador, sin verificar y visitante; con `q`, con `zones`, con ambos y sin ellos; `q` de espacios y `zones` vacío cuentan como ausentes.
  - Sin verificar de Tepic ve Tepic y Xalisco, no Compostela; el visitante ve las tres. Orden (promocionadas primero), paginación con más de 20 y `shopPromotions: []`.
  - `GET /listings/:id` responde 200 a ambos.
  - Sin verificar recibe 403 `EMAIL_NOT_VERIFIED` en: `POST /listings`, `GET /me/listings`, `PATCH /me/profile`, `PUT /me/photo`, iniciar chat, `GET /conversations`, `GET /me/unread-count`, avalar, `GET /me/unlock-status`, `POST /reports`, `GET /me/pending-ratings`, `POST /listings/:id/ratings`, solicitar promoción, `GET /me/promotions`, `GET /payment-info`, `GET /users/:id`, `/users/:id/history`, `/users/:id/ratings`, `/shops/:id/promotions` y `GET /ws` (con `c.Send`).
  - El visitante conserva 200 en las 4 rutas de perfil. Sin verificar conserva `GET /auth/me`, `POST /auth/logout`, `GET /zones` y volver a entrar.
  - Sin verificar y desbloqueado por el administrador: no publica; tras confirmar, publica con la misma sesión. Tienda aprobada sin verificar: `EMAIL_NOT_VERIFIED`; verificada sin aprobar: `SHOP_PENDING_REVIEW`.
  - Depende de T011.
- [X] T020 [P] [US2] Crear `frontend/tests/unit/exploreModes.test.tsx` para `ExplorePage`: verificado ve buscador y filtro; sin verificar y visitante ven listado con paginación, sin ellos, y su aviso; con `?q=` o `?zones=` y sin uso completo **no se llama** a `/listings` y se ve el aviso con enlace al listado.

### Implementation for User Story 2

- [X] T021 [US2] En `backend/internal/app/app.go`, agregar `httpx.RequireVerified()` al grupo `session`, después de `RequireSession`. Depende de T007.
- [X] T022 [P] [US2] Agregar `httpx.RequireVerified()` a las 4 rutas públicas de perfil: `backend/internal/users/handler.go` (`GET /users/:id`), `backend/internal/listings/handler.go` (`/users/:id/history`), `backend/internal/ratings/service.go` (`/users/:id/ratings`) y `backend/internal/promotions/handler.go` (`/shops/:id/promotions`). Depende de T005.
- [X] T023 [P] [US2] En `backend/internal/chat/handler.go`, `ServeWS` responde `EMAIL_NOT_VERIFIED` antes de `websocket.Accept` si `!p.EmailVerified`. Depende de T005.
- [X] T024 [P] [US2] En `backend/internal/zones/service.go`, agregar `WithNeighbors(ctx, id int) ([]int, error)`: la zona y sus vecinas, sobre `List(ctx, false)`.
- [X] T025 [US2] Reglas del listado en `backend/internal/listings/search.go` y `backend/internal/listings/service.go` ([research.md §9](research.md#9-listado-sin-buscar-ni-filtrar)):
  - `backend/internal/listings/service.go`: campo `Zones *zones.Service`; conectarlo en `backend/internal/app/stories.go`.
  - `backend/internal/listings/search.go`: `Search` omite la condición de zona (también en el conteo de página fuera de rango) si la lista está vacía. El handler aplica la tabla: sin uso completo, con `q` o `zones` responde `AUTH_REQUIRED` (visitante) o `EMAIL_NOT_VERIFIED`; sin ellos usa todas las zonas o `WithNeighbors`. El verificado sin zonas sigue en 400.
  - Depende de T024.
- [X] T026 [US2] Adaptar en `backend/tests/integration/` **solo quién busca** (excepción FR-019 a; ninguna aserción se quita), con cuentas que la prueba ya crea:
  - `backend/tests/integration/us2_search_test.go`: busca Beto; `Relogin` de Beto tras el avance de 31 días.
  - `backend/tests/integration/us5_lifecycle_test.go` (`inSearch`) y `backend/tests/integration/us8_admin_test.go`: busca Beto; el visitante conserva lo demás.
  - `backend/tests/integration/us6_endorsements_test.go`: Beto hace `GET /listings?zones=1`.
  - `backend/tests/integration/us9_listing_promo_test.go`: busca Beto; `Relogin` tras el avance de 30 días.
  - `backend/tests/integration/us10_shops_test.go`: busca Ana; `Relogin` tras cada avance de 30 días o más.
  - `backend/tests/integration/perf_search_test.go`: un ciclista creado en la primera zona demo.
  - `backend/tests/integration/privacy_test.go`: `/listings?zones=1` pasa a `/listings`.
  - Depende de T021 y T025. Después, `go test ./...` pasa completo.
- [X] T027 [P] [US2] En `frontend/src/features/auth/guards.tsx`, agregar `VerifiedOnly` (ruta de diseño): con sesión y `!emailVerified` muestra `VerifyEmailNotice`; en otro caso, `<Outlet />`. Mientras carga la sesión, "Cargando…". Depende de T017.
- [X] T028 [US2] En `frontend/src/routes.tsx`, envolver con `VerifiedOnly`: `cuenta`, `perfil/:id`, `publicar`, `mis-publicaciones`, `promociones`, `promociones/nueva`, `tienda/:id`, `calificaciones`, `mensajes`, `mensajes/:id` y `publicacion/:id/editar`. Quedan fuera la exploración, el detalle, entrar, registros, recuperar, verificar y `admin`. Depende de T018 y T027.
- [X] T029 [US2] En `frontend/src/features/explore/ExplorePage.tsx`, modo listado ([research.md §11](research.md#11-la-web)): sin uso completo pide `/listings?page=N` con una clave de caché distinta por cuenta, sin buscador ni filtro; con `q` o `zones` en la URL no pide resultados. Aviso: verificar (con sesión, enlace a `/verifica-tu-correo`) o entrar y crear cuenta (visitante). No pide nada mientras carga la sesión. El modo actual no cambia.
- [X] T030 [P] [US2] En `frontend/src/features/listings/ListingDetailPage.tsx`, con sesión sin verificar el botón de chat es "Verifica tu correo para escribir al vendedor" y lleva a `/verifica-tu-correo`.
- [X] T031 [P] [US2] Crear `frontend/src/components/VerifyEmailBanner.tsx` (aviso fijo con la dirección y enlace a `/verifica-tu-correo`) y montarlo en `frontend/src/components/AppLayout.tsx` con sesión sin verificar (FR-015). En `AppLayout`, `useRealtime`, `useUnreadCount` y las calificaciones pendientes se activan solo con `me.emailVerified`.

**Checkpoint**: T019 y T020 pasan, y la suite anterior también, con las adaptaciones de T026.

---

## Phase 5: User Story 3 - Confirmar la contraseña al registrarse (Priority: P1)

**Goal**: contraseña dos veces en ambos registros, con error si no coinciden.

**Independent Test**: [quickstart.md › Historia 3](quickstart.md#historia-3-confirmar-contraseña).

### Tests for User Story 3 ⚠️ (escribir primero; deben fallar)

- [X] T032 [US3] En `backend/tests/integration/us11_verification_test.go`, agregar `TestUS11_ConfirmarContrasena`, para ciclista y tienda: distinta, vacía, ausente (con `Client.Raw` en ciclista y con `http.NewRequest` directo en tienda, sin pasar por `Client.Multipart`) y con espacio o mayúscula de más → 400 `VALIDATION` con `fields.passwordConfirm`, sin cuenta creada, sin correo y sin logotipo guardado; el mismo correo se registra después. Iguales pero cortas → solo `fields.password`. Depende de T011.
- [X] T033 [P] [US3] Crear `frontend/tests/unit/registerConfirm.test.tsx` para `RegisterPage` y `RegisterShopPage`: con contraseñas distintas o confirmación vacía se ve "Las contraseñas no coinciden.", **no se llama** a la API y se conservan los demás campos; al corregir, el error desaparece y se envía `passwordConfirm`.

### Implementation for User Story 3

- [X] T034 [US3] En `backend/internal/auth/service.go`, agregar `RiderInput.PasswordConfirm` (JSON `passwordConfirm`) y `ShopInput.PasswordConfirm`, y una función `checkPasswordConfirm` llamada justo después de `checkPassword` en ambos registros, según data-model.md `RiderInput.passwordConfirm` y data-model.md `ShopInput.passwordConfirm` ([data-model.md §5](data-model.md#5-datos-de-registro)). En `backend/internal/auth/handler.go`, leer `passwordConfirm` del formulario de tienda. Depende de T014.
- [X] T035 [P] [US3] En `frontend/src/features/auth/RegisterPage.tsx`, campo "Confirmar contraseña" después de "Contraseña" (`autoComplete="new-password"`), comparación antes de enviar y error de `passwordConfirm` de la API junto al campo. Depende de T018.
- [X] T036 [P] [US3] Lo mismo en `frontend/src/features/shops/RegisterShopPage.tsx` (SC-010). Depende de T018.

**Checkpoint**: T032 y T033 pasan.

---

## Phase 6: User Story 4 - Reenviar el correo de verificación (Priority: P2)

**Goal**: pedir otro enlace, con límites por cuenta, por red y por día; el anterior deja de servir.

**Independent Test**: [quickstart.md › Historia 4](quickstart.md#historia-4-reenviar).

### Tests for User Story 4 ⚠️ (escribir primero; deben fallar)

- [X] T037 [P] [US4] Crear `backend/internal/config/config_verify_test.go`: defectos 3, 20 y 150, valores leídos, rechazo de no enteros y ≤ 0, y `WithDefaults`. No tocar `config_test.go`. Crear `frontend/tests/unit/formatWaitHours.test.ts`: 3600 → "en 60 minutos" (sin cambio), 3601 → "en 2 horas", 86400 → "en 24 horas". No tocar `format.test.ts`.
- [X] T038 [US4] En `backend/tests/integration/us11_verification_test.go`, agregar `TestUS11_Reenviar`. Depende de T011.
  - 204 y correo nuevo; el enlace anterior da `VERIFICATION_LINK_INVALID` y el nuevo sirve. Dos reenvíos simultáneos: ambos 204 y solo uno de los dos enlaces sirve.
  - Cuenta: 3 reenvíos pasan (el correo del registro no cuenta) y el 4º da 429 `RATE_LIMITED` con `retryAfter`, sin correo y sin invalidar el enlace; otra cuenta no se afecta.
  - Red: con `IPPerHour` en 2, la tercera cuenta recibe 429; los intentos que frenó el límite de la cuenta no gastan el de la red.
  - Día: con `EmailsPerDay` en 2, el tercer registro responde 201 sin correo; su reenvío da 429 sin cambiar su enlace; `password/forgot` sí envía. Los reenvíos frenados por cuenta o red no gastan el del día.
  - Verificada: 204, sin correo y sin contar. Sin sesión: 401. Sin Redis, deja pasar. No interfiere con el límite de restablecimiento.

### Implementation for User Story 4

- [X] T039 [US4] En `backend/internal/config/config.go`, agregar el tipo `VerifyLimits` y `Config.VerifyLimits`, **aparte** de `RateLimits` ([research.md §7](research.md#7-límite-de-reenvíos)), con data-model.md `VerifyLimits.EmailPerHour`, data-model.md `VerifyLimits.IPPerHour` y data-model.md `VerifyLimits.EmailsPerDay` ([data-model.md §6](data-model.md#6-configuración-y-contador)), y `WithDefaults()`. Mensaje de error igual al de los demás límites.
- [X] T040 [US4] En `backend/internal/auth/verification.go`, `ResendVerification(ctx, userID)`: si ya está verificada, nada; si no, `issueVerification` y `sendVerification`. En `backend/internal/auth/service.go`, el envío del registro pasa antes por `Cache.Hit` sobre data-model.md `rl:verify-day`; si se superó, no envía y registra `slog.Warn` sin datos personales (FR-022). Depende de T013, T014 y T039.
- [X] T041 [US4] En `backend/internal/auth/handler.go`, montar `POST /auth/verification/resend` en `account`: si `Principal.EmailVerified`, 204; si no, `httpx.Limit` en este orden con data-model.md `rl:verify:{userID}`, data-model.md `rl:verify-ip:{ip}` (con `c.ClientIP()`) y data-model.md `rl:verify-day` ([data-model.md §6](data-model.md#6-configuración-y-contador)), y después `ResendVerification`, 204. En `backend/internal/app/app.go` y `backend/internal/app/stories.go`, pasar `VerifyLimits.WithDefaults()`. Depende de T007, T039 y T040.
- [X] T042 [US4] Crear `frontend/src/features/auth/ResendVerification.tsx`: botón "Reenviar correo", confirmación, `FormError` con el tiempo de espera y deshabilitado mientras envía. Usarlo en `frontend/src/components/VerifyEmailBanner.tsx`, que acompaña a todas las pantallas (incluida `VerifyEmailNotice`), para que el botón no aparezca dos veces. Agregar a `frontend/tests/unit/verifyEmail.test.tsx` los casos de éxito y 429. En `frontend/src/lib/format.ts`, `formatWait` usa horas, redondeando hacia arriba, solo para más de 3600 s. Depende de T017 y T031.

**Checkpoint**: T037 y T038 pasan; FR-015 completo.

---

## Phase 7: User Story 5 - Cuentas que ya existían (Priority: P2)

**Goal**: nadie que ya usaba la app pierde acceso.

**Independent Test**: [quickstart.md › Historia 5](quickstart.md#historia-5-cuentas-anteriores).

La implementación es la migración de T002; esta fase la comprueba.

- [X] T043 [US5] En `backend/tests/integration/us11_verification_test.go`, agregar `TestUS11_CuentasAnteriores` ([research.md §14](research.md#14-comprobar-la-migración)): base aparte en el mismo contenedor, goose hasta la 5, insertar ciclista, mecánico, tienda en revisión, cuenta suspendida y administrador, con una publicación y un aval; migrar a la 6: todas tienen `email_verified_at`, y `status`, `unlock_status`, publicación y aval no cambian. Una cuenta insertada después queda en `NULL`. `Down` y `Up` funcionan. Borrar la base al terminar.

**Checkpoint**: las cinco historias pasan.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T044 [P] En `frontend/tests/e2e/core-flows.spec.ts` (FR-019 a y b, [research.md §13](research.md#13-verificar-cuentas-en-e2e)): `register()` llena "Contraseña" (`exact: true`) y "Confirmar contraseña", comprueba la pantalla "Revisa tu correo", marca la cuenta con `psql` por `docker compose -f ../deploy/docker-compose.yml exec -T postgres` (falla con un mensaje claro si falta `COMPOSE_PROJECT_NAME` o si el `UPDATE` no afecta exactamente 1 fila), va a `/` y conserva la espera del buscador. La prueba del visitante comprueba listado sin buscador e invitación a entrar, en lugar de "Elige tus zonas…". Nada más cambia.
- [X] T045 [P] En `deploy/.env.example` y `deploy/README.md`, documentar `RATE_LIMIT_VERIFY_EMAIL_PER_HOUR=3`, `RATE_LIMIT_VERIFY_IP_PER_HOUR=20` y `RATE_LIMIT_VERIFY_EMAILS_PER_DAY=150`, que Gmail ahora también envía la verificación y cómo elegir el tope según la cuota de la cuenta (pueden salir hasta dos topes en 24 horas). Sin valores reales.
- [X] T046 [P] Actualizar el comentario del paquete en `backend/internal/platform/mail/mail.go` y `CLAUDE.md` (correo, límites, e2e solo en el proyecto aislado `mb-e2e`).
- [X] T047 [P] Actualizar `specs/README.md`: fila de la 003, qué hace el producto, y quitar de "fuera de alcance" el correo de verificación.
- [X] T048 Ejecutar todo: `cd backend && go vet ./... && go test ./...`, `cd frontend && npx tsc -b && npm run build && npm test`. Comparar con `checklists/baseline.md` y confirmar con `git diff --stat` que solo cambiaron las pruebas autorizadas (T026, T044) y el arnés (T008).
- [X] T049 Ejecutar los e2e de `frontend/tests/e2e/core-flows.spec.ts` en un entorno aislado ([research.md §13](research.md#13-verificar-cuentas-en-e2e)), sin modificar `deploy/.env` ni sus datos: *override* temporal **fuera del repo** para `app` (puerto `!override 127.0.0.1:18080:8080`, `APP_ENV=development`, `APP_URL=http://localhost:18080`, `SESSION_SECURE=false`, Gmail vacío). Con `COMPOSE_PROJECT_NAME=mb-e2e`, levantar con ambos archivos, comprobar `correo modo=registro` en el registro **antes** de seguir, ejecutar `seed-admin` y correr Playwright con `E2E_BASE_URL`, `E2E_ADMIN_EMAIL` y `E2E_ADMIN_PASSWORD`. Al terminar, `down -v` **solo** del proyecto `mb-e2e` y borrar el *override*. Depende de T044.
- [X] T050 Crear `specs/003-account-verification/checklists/validation.md` con cada paso de [quickstart.md](quickstart.md): ✅ lo cubierto por pruebas y ⏳ lo que hace el dueño del producto (correo real por Gmail, tiempos de SC-001 y SC-002, SC-011, cuota de su cuenta de Gmail, regresión). Recordar que las cuentas de la Historia 5 se crean **antes** de actualizar y que T048 de la 002 se cierra antes de publicar.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1** → **Phase 2** → historias. Phase 2 bloquea todo.
- **US1**: solo Phase 2.
- **US2**: backend solo Phase 2; la web usa `VerifyEmailNotice` (T017) y `routes.tsx` (T018) de US1.
- **US3**: toca los formularios y `service.go` que US1 cambia (T014, T018).
- **US4**: usa `verification.go` y el registro de US1 (T013, T014), su pantalla (T017) y el aviso de US2 (T031).
- **US5**: solo T002. Se puede probar en cualquier momento después de T008.
- **Polish**: al terminar las historias.

```text
T001 → Phase 2 ─► US1 ─┬─► US2 ─► US4 ─┐
                └► US5  └─► US3 ────────┴─► Polish
```

### Within Each User Story

Pruebas que fallan → servicio → rutas → web. `us11_verification_test.go` es un solo archivo: T011, T019,
T032, T038 y T043 van en secuencia.

### Parallel Opportunities

- **Phase 2**: T004 y T009.
- **US1**: T012 con T011; T016 con T017, junto al backend (T013 a T015).
- **US2**: T022, T023 y T024; T027, T030 y T031.
- **US3**: T033; T035 con T036.
- **US4**: T037 con T038.
- **Polish**: T044, T045, T046 y T047.

### Parallel Example: User Story 2

```bash
Task: "RequireVerified en las 4 rutas de perfil (T022)"
Task: "ServeWS rechaza cuentas sin verificar en backend/internal/chat/handler.go (T023)"
Task: "zones.Service.WithNeighbors en backend/internal/zones/service.go (T024)"
```

## Implementation Strategy

### MVP First (User Story 1)

Phase 1 → Phase 2 → US1, y validar: el correo llega y la cuenta se verifica. Es demostrable, pero
**no conviene publicarlo solo**: sin US2 verificar es opcional.

### Incremental Delivery

1. US1: verificar.
2. US2: limitar. Aquí se adaptan las pruebas anteriores (T026).
3. US3: confirmar contraseña.
4. US4: reenviar. **Antes de publicar es indispensable**: sin ella, un correo perdido deja la cuenta
   limitada.
5. US5: comprobar la migración. **Antes de publicar es indispensable.**
6. Polish, validación manual y publicación de las cinco juntas.

## Notes

- Cada ruta con sesión que se agregue en el futuro queda protegida por T021 sin hacer nada.
- Si una prueba anterior falla y no está en T026 o T044, se corrige el código o el arnés, nunca la
  prueba.
- Trazabilidad: FR-001 a 004 → US3 (y FR-004 también US1 y US2); FR-005 a 009 y 011 → US1;
  FR-010 y FR-022 → US4; FR-012 a 016 → US2 (FR-015 se completa en US4, FR-016 en US1 y US2); FR-017 → T005,
  T011 y T019; FR-018 → T019; FR-019 → T008, T026, T044 y T048; FR-020 → T002 y T043;
  FR-021 → T006 y T011.
