---

description: "Lista de tareas: envío de correo con Gmail y límite de peticiones"
---

# Tasks: Envío de correo con Gmail y límite de peticiones

**Input**: Design documents from `/specs/002-gmail-rate-limiting/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: se incluyen. FR-021 exige que la suite de la spec 001 siga pasando, y el plan
([plan.md › Testing](plan.md#technical-context)) define pruebas unitarias y de integración nuevas.
El envío real a Gmail se valida a mano (T048).

**Organization**: las tareas se agrupan por historia de usuario. Cada historia se implementa y se
prueba de forma independiente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: se puede hacer en paralelo (archivos distintos, sin dependencias pendientes).
- **[Story]**: historia a la que pertenece (US1, US2, US3).
- Las rutas son relativas a la raíz del repositorio (`backend/`, `frontend/`, `deploy/`).

---

## Phase 1: Setup (Línea base)

**Purpose**: dejar constancia de que todo pasa **antes** del cambio, para poder demostrar que no
hay regresión (FR-021).

- [X] T001 Ejecutar `cd backend && go test ./...` y `cd frontend && npm test` sobre el commit actual. Anotar el resultado (paquetes y pruebas que pasan, duración) en `specs/002-gmail-rate-limiting/checklists/baseline.md`. Si algo ya falla antes de tocar nada, anotarlo como preexistente.

---

## Phase 2: Foundational (Bases compartidas por US2 y US3)

**Purpose**: la configuración de límites, el contador, la respuesta 429 uniforme y la IP real.
US2 y US3 dependen de esto. **US1 no depende de esta fase y puede empezar justo después de T001.**

**⚠️ CRITICAL**: no empezar US2 ni US3 hasta terminar esta fase.

- [X] T002 Agregar el tipo `RateLimits` en `backend/internal/config/config.go`, con los campos de [data-model.md §2](data-model.md#2-configuración-de-límites-configratelimits): `config.RateLimits.UserPerMin`, `config.RateLimits.AnonPerMin`, `config.RateLimits.LoginPer15Min`, `config.RateLimits.ForgotPerHour`, `config.RateLimits.ResetEmailPerHour` y `config.RateLimits.RegisterPerHour`.
  - `config.Load` lee las 6 variables `RATE_LIMIT_*` con sus defectos y rechaza valores no enteros o ≤ 0 con el mensaje de data-model.md.
  - Agregar `func (r RateLimits) WithDefaults() RateLimits`, que completa los campos en cero.
  - Agregar el campo `Config.RateLimits`.
- [X] T003 Agregar `config.Config.TrustedProxies []string` en `backend/internal/config/config.go`, leído de `TRUSTED_PROXIES` ([data-model.md §3](data-model.md#3-proxies-de-confianza-configconfigtrustedproxies)).
  - Se separa por comas y se recortan espacios. Vacío = `nil`.
  - Cada entrada debe ser una IP (`net.ParseIP`) o un CIDR (`net.ParseCIDR`). Si no, `Load` devuelve "TRUSTED_PROXIES tiene un valor inválido: {valor}".
  - Depende de T002 (mismo archivo).
- [X] T004 [P] Agregar en `backend/internal/platform/cache/cache.go` el tipo `Counter` y el método `func (c *Cache) Count(ctx, key string, window time.Duration) Counter` ([data-model.md §4](data-model.md#4-contador-de-límite-redis-temporal), [research.md §8](research.md#8-algoritmo-del-límite)).
  - `Counter` = `{Count int64; ResetIn time.Duration; OK bool}`. El valor en Redis es solo un entero (`data-model.md` `Contador.Valor`) y no se guarda nada más: ni rutas, ni cuerpos, ni datos personales (`data-model.md` `Contador.Contenido`).
  - `Count` ejecuta en un solo `TxPipelined`: `Incr`, `ExpireNX(window)` (`data-model.md` `Contador.Vencimiento`: se fija solo en la primera petición de la ventana) y `PTTL`. Un `PTTL` ≤ 0 se trata como `window`.
  - Sin Redis o ante error, devuelve `OK=false`.
  - Reescribir `Hit` sobre `Count`, sin cambiar su firma, para que los usos actuales sigan igual.
- [X] T005 [P] En `backend/internal/platform/httpx/errors.go`:
  - Agregar al catálogo `TOO_MANY_REQUESTS` (429) con el mensaje de [data-model.md §5](data-model.md#5-error-de-api-extensión).
  - Agregar el campo `httpx.Error.RetryAfter int` (data-model.md §5) y `func RetryErr(code string, seconds int) *Error`.
  - En `Fail`: si `RetryAfter > 0`, agregar `"retryAfter"` al cuerpo y el encabezado `Retry-After` ([contracts/rate-limits.md](contracts/rate-limits.md#respuesta-de-rechazo)).
- [X] T006 Crear `backend/internal/platform/httpx/ratelimit.go` y **mover** ahí `RateLimitIP` desde `backend/internal/platform/httpx/session.go`. Reescribirlo sobre `cache.Count`, con la clave `rl:{name}:{ip}` (`data-model.md` `Contador.Clave`).
  - Agregar también `func Limit(c *gin.Context, ca *cache.Cache, key string, limit int, window time.Duration) bool`. Cuenta sobre `key`; si se supera, responde con `Fail` y devuelve `false`. Lo usa el login, que necesita el correo del cuerpo (T025).
  - Al superar el límite, ambos responden `RetryErr("RATE_LIMITED", ceil(ResetIn))` (mínimo 1 s).
  - No agregan encabezados `RateLimit-*`, porque los límites sensibles no los publican (contracts/rate-limits.md).
  - Con `OK=false`, dejan pasar.
  - Depende de T004 y T005.
- [X] T007 En `backend/internal/app/app.go`:
  - Llamar `r.SetTrustedProxies(d.Config.TrustedProxies)` justo después de `gin.New()`. Si falla, hacer `panic`: `config.Load` ya validó el formato (T003).
  - Calcular `limits := d.Config.RateLimits.WithDefaults()` y pasarlo a `registerStories`. Cambiar **en este mismo paso** la firma de `registerStories` en `backend/internal/app/stories.go` (nuevo parámetro `limits config.RateLimits`, sin usarlo todavía), para que el backend compile al terminar la Fase 2.
  - Depende de T002 y T003.
- [X] T008 En `backend/tests/integration/harness_test.go`:
  - `NewEnv` construye `config.Config` con `RateLimits` de 10,000 en todos los campos excepto `LoginPer15Min: 10`, para que la prueba de login de la spec 001 siga validando el valor real. Esa prueba usa siempre `ana@test.mx`, así que sigue siendo válida con el conteo por IP + correo ([research.md §15](research.md#15-pruebas-existentes-no-regresión-fr-021)).
  - Extraer el cuerpo a `NewEnvWithConfig(t *testing.T, cfg config.Config, opts ...EnvOption) *Env`, con la opción `WithoutRedis()`, que usa `cache.New("")` en lugar de Redis.
  - Agregar a `Client` el campo `ForwardedFor string`. Si no está vacío, `do()` envía `X-Forwarded-For`.
  - Depende de T002 y T003.
- [X] T009 [P] Crear `backend/internal/config/config_test.go`, con `t.Setenv`, que cubra `config.RateLimits` (data-model.md §2) y `config.Config.TrustedProxies` (data-model.md §3):
  - Defectos cuando no hay variables (120, 300, 10, 20, 3 y 20).
  - Valor `0`, `-1` y `abc` rechazados.
  - `WithDefaults` completa los ceros.
  - `TRUSTED_PROXIES` con IP, CIDR y lista con espacios aceptados; `999.1.1.1` y `10.0.0.0/99` rechazados.
  - Depende de T003.
- [X] T010 [P] En `frontend/src/api/client.ts`, agregar `retryAfter?: number` a `ApiError`, leído de `data.error.retryAfter` en `parse()` ([contracts/rate-limits.md](contracts/rate-limits.md#respuesta-de-rechazo)).
- [X] T011 [P] Agregar `formatWait(seconds: number): string` en `frontend/src/lib/format.ts` y sus casos en `frontend/tests/unit/format.test.ts`:
  - Hasta 59 s: "en N segundos" ("en 1 segundo" para N = 1).
  - De 60 s en adelante: "en N minutos", redondeando hacia arriba ("en 1 minuto" para N = 1).
  - Valores ≤ 0 o no numéricos: "en unos momentos".

**Checkpoint**: `go test ./...` y `npm test` pasan igual que en T001, sin cambios visibles en la app.

---

## Phase 3: User Story 1 - Recuperar la contraseña con correo enviado desde Gmail (Priority: P1) 🎯 MVP

**Goal**: el correo de restablecimiento se envía por Gmail con solo dirección y contraseña de
aplicación. Los fallos quedan explicados en el registro, la petición no espera a Gmail y en
desarrollo el correo se ve en el registro.

**Independent Test**: [quickstart.md › Historia 1](quickstart.md#historia-1-correo-con-gmail), pasos 1 a 6.

### Tests for User Story 1

- [X] T012 [P] [US1] Agregar a `backend/internal/config/config_test.go` los casos de `config.Config.GmailAddress`, `config.Config.GmailAppPassword` y `config.Config.MailFromName` ([data-model.md §1](data-model.md#1-configuración-de-correo-configconfig)):
  - Producción sin `GMAIL_ADDRESS` o sin `GMAIL_APP_PASSWORD`: error con el texto exacto.
  - Solo una de las dos, en cualquier entorno: error.
  - Ambas vacías fuera de producción: OK.
  - `GMAIL_ADDRESS=no-es-correo`: error.
  - `abcd efgh ijkl mnop` queda como `abcdefghijklmnop`.
  - `MAIL_FROM_NAME` vacío o con solo espacios: `Mercadito Biker`.

  Depende de T009, porque es el mismo archivo.
- [X] T013 [P] [US1] Crear `backend/internal/platform/mail/explain_test.go`. Con errores simulados (`errors.New` con el texto SMTP típico y `context.DeadlineExceeded`), comprobar los 4 motivos de [research.md §5](research.md#5-mensajes-para-el-operador-cuando-falla-el-envío). Comprobar también que el resultado nunca contiene la contraseña pasada en el error de prueba.
- [X] T014 [P] [US1] Crear `backend/internal/platform/mail/background_test.go`:
  - Con un `Sender` falso que bloquea 2 s, `Background.Send` regresa en menos de 50 ms.
  - El falso recibe la llamada con un contexto que no se cancela al cancelar el contexto original.
  - Si el falso devuelve error, se registra (capturar `slog` con un `slog.Handler` de prueba).

### Implementation for User Story 1

- [X] T015 [US1] En `backend/internal/config/config.go`:
  - **Eliminar** `SMTPHost`, `SMTPPort`, `SMTPUser`, `SMTPPass`, `SMTPFrom` y la lectura de `SMTP_PORT`.
  - Agregar `config.Config.GmailAddress`, `config.Config.GmailAppPassword` y `config.Config.MailFromName`, con las reglas de arranque de [data-model.md §1](data-model.md#1-configuración-de-correo-configconfig) (validación de formato, quitar espacios de la contraseña, defecto del nombre, error en producción, error con configuración a medias en cualquier entorno; FR-006).
  - Registrar con `slog.Warn` (FR-022): (a) si la contraseña no queda de 16 caracteres; (b) si existe alguna variable `SMTP_*` ([research.md §7](research.md#7-compatibilidad-con-la-configuración-anterior)).

  Depende de T003, porque es el mismo archivo.
- [X] T016 [P] [US1] Crear `backend/internal/platform/mail/explain.go` con `func Explain(err error) string`, que devuelve los motivos en es-MX de [research.md §5](research.md#5-mensajes-para-el-operador-cuando-falla-el-envío). Para reconocer el tipo de error, buscar los códigos `535`, `5.7.8`, `5.4.5`, `550`+`limit`, y `context.DeadlineExceeded` o `net.Error` con `Timeout()`.
- [X] T017 [P] [US1] Crear `backend/internal/platform/mail/background.go` con `type Background struct{ Next Sender; Timeout time.Duration }` ([research.md §4](research.md#4-no-bloquear-la-petición-mientras-gmail-responde)).
  - `Send` lanza una goroutine con `context.WithTimeout(context.WithoutCancel(ctx), Timeout)` y regresa `nil` de inmediato.
  - Si `Next.Send` falla, ejecuta `slog.Error("no se pudo enviar el correo", "motivo", Explain(err), "asunto", subject)`, sin destinatario ni cuerpo.
- [X] T018 [US1] Reescribir `backend/internal/platform/mail/mail.go` ([research.md §1, §3 y §6](research.md#1-cómo-enviar-por-gmail-con-contraseña-de-aplicación)):
  - `Mailer{Address, AppPassword, FromName, Env string}`, con las constantes `gmailHost = "smtp.gmail.com"`, `gmailPort = 587` y `sendTimeout = 15 * time.Second`.
  - `Send`:
    - Si `Address == ""`, con `Env == "development"` escribe con `slog.Info` el asunto y el cuerpo ("correo no enviado (modo desarrollo)"). Con cualquier otro entorno, solo el asunto, nunca el enlace (FR-007). Este caso nunca ocurre en producción, por T015.
    - Si no, `From` = `"{FromName}" <{Address}>`, y el cliente usa `WithPort(587)`, `WithTLSPolicy(TLSMandatory)`, `WithSMTPAuth(SMTPAuthPlain)`, `WithUsername(Address)`, `WithPassword(AppPassword)` y `WithTimeout(sendTimeout)`.
  - Actualizar el comentario del paquete.

  Depende de T016.
- [X] T019 [US1] En `backend/cmd/api/main.go`:
  - Construir `Mailer: &mail.Background{Next: &mail.Mailer{Address: cfg.GmailAddress, AppPassword: cfg.GmailAppPassword, FromName: cfg.MailFromName, Env: cfg.Env}, Timeout: 30 * time.Second}`.
  - Registrar al arrancar (FR-022) `slog.Info("correo", "modo", "gmail", "cuenta", cfg.GmailAddress)` o `"modo", "registro"`, nunca la contraseña.
  - Depende de T015, T017 y T018.
- [X] T020 [P] [US1] En `deploy/.env.example`, sustituir las 5 líneas `SMTP_*` por el bloque de correo de [contracts/configuration.md](contracts/configuration.md#plantilla-resultante-deployenvexample-sección-de-correo-y-límites) (`GMAIL_ADDRESS`, `GMAIL_APP_PASSWORD`, `MAIL_FROM_NAME` y sus comentarios). Sin valores reales (Principio V).
- [X] T021 [P] [US1] En `deploy/docker-compose.yml`, eliminar el servicio `mailpit` completo ([research.md §6](research.md#6-desarrollo-sin-gmail-y-mailpit)).
- [X] T022 [P] [US1] En `deploy/README.md` (FR-009):
  - Agregar la sección "Correo con Gmail", paso a paso y en español:
    1. Activar la verificación en dos pasos en la cuenta.
    2. Abrir <https://myaccount.google.com/apppasswords>.
    3. Crear una contraseña llamada "Mercadito Biker".
    4. Copiar las 16 letras (los espacios no importan) a `GMAIL_APP_PASSWORD` y la cuenta a `GMAIL_ADDRESS`.
    5. Reiniciar y comprobar con "¿Olvidaste tu contraseña?".
    6. Qué significa cada aviso del registro: motivos de envío (research.md §5) y avisos de arranque (FR-022).
    7. Revocar y regenerar si se filtra.
  - Sustituir las menciones a SMTP y Mailpit (filas de "Probado en esta máquina", "Variables de entorno" y el paso 2 del VPS) por Gmail.
- [X] T023 [P] [US1] Actualizar `specs/001-marketplace-ciclistas/quickstart.md` para que siga siendo ejecutable sin Mailpit:
  - Línea 18: "SMTP" → "Gmail (opcional en desarrollo)".
  - Línea 26: "los correos se ven en el registro de la app (`docker compose logs app`), o en tu bandeja si configuraste Gmail".
  - Línea 34: quitar `mailpit` del `up -d`.
  - Fila US1: "abre el correo en Mailpit" → "abre el correo (o copia el enlace del registro)".
  - Línea 90: "SMTP real" → "Gmail".
  - Agregar una nota que enlace a la spec 002.

**Checkpoint**: la Historia 1 funciona por sí sola. `go test ./...` pasa: la integración usa
`CaptureMail` y no se ve afectada. Validación manual: [quickstart.md › Historia 1](quickstart.md#historia-1-correo-con-gmail).

---

## Phase 4: User Story 2 - Proteger los puntos sensibles contra abuso (Priority: P2)

**Goal**: límites de inicio de sesión (por IP + correo), recuperación de contraseña (por red y por
correo) y registro. Todos con mensaje de espera y tiempo, y con una IP real que no se puede
falsificar.

**Independent Test**: [quickstart.md › Historia 2](quickstart.md#historia-2-acciones-sensibles), pasos 1 a 6.

### Tests for User Story 2

- [X] T024 [US2] Crear `backend/tests/integration/ratelimit_test.go` con `TestSensitiveLimits`, usando `NewEnvWithConfig` con `RateLimits{LoginPer15Min: 10, ForgotPerHour: 5, ResetEmailPerHour: 3, RegisterPerHour: 5}` y el general en 10,000. Se usan valores bajos para que la prueba sea rápida; los defectos se comprueban en T009.
  - **(a) Login**: 11 intentos con una contraseña incorrecta, alternando `ana@test.mx` y ` Ana@Test.MX ` (cuentan juntos). El 11 da 429 `RATE_LIMITED`, con `error.retryAfter` > 0, `Retry-After` igual y sin encabezados `RateLimit-*`. Desde la misma IP, el login correcto de `beto@test.mx` da 200 (FR-010).
  - **(b) Restablecer por red**: 6 `POST /auth/password/forgot` con el mismo correo registrado. Las 5 primeras dan 202, la 6ª da 429, y `e.Mail.Count()` ≤ 3.
  - **(c) Restablecer por correo**: con `TrustedProxies: ["127.0.0.1"]` y otro `ForwardedFor`, una 7ª solicitud del mismo correo da 202 y `e.Mail.Count()` sigue en 3 (FR-020).
  - **(d) Registro**: el 6º registro de ciclista desde la misma IP da 429. Un registro de tienda desde esa IP también da 429, porque el contador es compartido.
  - **(e) Recuperación**: tras borrar las claves `rl:*` con un cliente Redis de `redisURL` (equivale a que venza la ventana), la acción vuelve a funcionar.
  - **(f) IP falsificada**: sin `TrustedProxies`, cambiar `ForwardedFor` en cada intento **no** evita el 429 del login (FR-018).
  - **(g) IP de confianza**: con `TrustedProxies: ["127.0.0.1"]`, dos `ForwardedFor` distintos tienen contadores separados.

  Depende de T008.

### Implementation for User Story 2

- [X] T025 [US2] En `backend/internal/auth/handler.go`, agregar el campo `Limits config.RateLimits` al `Handler` ([contracts/rate-limits.md](contracts/rate-limits.md#límites-por-defecto)):
  - **Login**: quitar el `RateLimitIP` de la ruta. Dentro de `login`, después de leer el JSON, ejecutar `if !httpx.Limit(c, h.Cache, "rl:login:"+c.ClientIP()+":"+normalizeEmail(in.Email), h.Limits.LoginPer15Min, 15*time.Minute) { return }`, con la función de T026 (`data-model.md` `Contador.Clave`; `config.RateLimits.LoginPer15Min`, data-model.md §2).
  - **`POST /auth/password/forgot`**: `RateLimitIP(..., "forgot", h.Limits.ForgotPerHour, time.Hour)` → `rl:forgot:{ip}` (`data-model.md` `Contador.Clave`; `config.RateLimits.ForgotPerHour`, data-model.md §2).
  - **`POST /auth/register/rider` y `/auth/register/shop`**: el **mismo** `RateLimitIP(..., "register", h.Limits.RegisterPerHour, time.Hour)` → `rl:register:{ip}` (`data-model.md` `Contador.Clave`; `config.RateLimits.RegisterPerHour`, data-model.md §2).
  - Depende de T006 y T026.
- [X] T026 [US2] En `backend/internal/auth/service.go`, agregar el campo `ResetEmailPerHour int` y la función `func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }`, que es la definición de "correo normalizado" de data-model.md §2. En `backend/internal/auth/reset.go`:
  - Sustituir la normalización en línea de `ForgotPassword` por `normalizeEmail(email)`.
  - Eliminar las constantes `resetLimit` y `resetWindow`.
  - Usar `s.Cache.Hit(ctx, "rl:reset:"+email, s.ResetEmailPerHour, time.Hour)` (`data-model.md` `Contador.Clave`; `config.RateLimits.ResetEmailPerHour`, data-model.md §2), manteniendo el `return nil` silencioso.
- [X] T027 [US2] En `backend/internal/app/stories.go`, usar el parámetro `limits` (agregado en T007): pasarlo a `auth.Handler{..., Limits: limits}` y a `auth.Service{..., ResetEmailPerHour: limits.ResetEmailPerHour}`. Depende de T007, T025 y T026.
- [X] T028 [P] [US2] En `frontend/src/components/ui/FormError.tsx`, si `error.code === 'RATE_LIMITED'` y hay `retryAfter`, mostrar "Demasiados intentos. Podrás intentarlo de nuevo {formatWait(retryAfter)}." en lugar del mensaje del catálogo. Los formularios no limpian sus campos, y se conserva lo escrito (FR-017). Depende de T010 y T011.
- [X] T029 [P] [US2] En `deploy/.env.example`, agregar las variables `RATE_LIMIT_LOGIN_PER_15MIN`, `RATE_LIMIT_FORGOT_PER_HOUR`, `RATE_LIMIT_RESET_EMAIL_PER_HOUR`, `RATE_LIMIT_REGISTER_PER_HOUR`, `TRUSTED_PROXIES` y `APP_BIND`, con los valores y comentarios de [contracts/configuration.md](contracts/configuration.md#plantilla-resultante-deployenvexample-sección-de-correo-y-límites). Depende de T020 (mismo archivo).
- [X] T030 [P] [US2] En `deploy/docker-compose.yml`, cambiar el puerto de `app` a `"${APP_BIND:-0.0.0.0}:8080:8080"` ([research.md §11](research.md#11-ip-real-detrás-de-caddy-o-de-un-paas)). Depende de T021 (mismo archivo).
- [X] T031 [US2] En `deploy/README.md`, agregar la sección "Límites e IP real":
  - Qué hace cada límite y por qué los valores tienen en cuenta la IP compartida de los operadores móviles (contracts/rate-limits.md, research.md §10).
  - VPS: paso 2 con `TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` y `APP_BIND=127.0.0.1`, y por qué.
  - PaaS: paso 4, poner en `TRUSTED_PROXIES` el rango del balanceador según la documentación del proveedor.
  - Aviso: dejarlo vacío detrás de un proxy hace que todos compartan un límite.

  Depende de T022 (mismo archivo).

**Checkpoint**: `TestSensitiveLimits` y toda la suite de la spec 001 pasan. La Historia 2
funciona sin la 3.

---

## Phase 5: User Story 3 - Límite general de uso de la app, listo para un cliente móvil (Priority: P3)

**Goal**: límite por cuenta (con sesión) o IP (sin sesión) para todo `/api/*` (exista la ruta o
no) y `/ws`, con encabezados `RateLimit-*` en cada respuesta, 429 `TOO_MANY_REQUESTS` uniforme y un
solo aviso con cuenta regresiva en la web.

**Independent Test**: [quickstart.md › Historia 3](quickstart.md#historia-3-límite-general), pasos 1 a 5.

### Tests for User Story 3

- [X] T032 [US3] Agregar `TestGeneralLimit` a `backend/tests/integration/ratelimit_test.go` con `RateLimits{UserPerMin: 5, AnonPerMin: 3}`, y el resto en 10,000:
  - **(a) Encabezados**: `GET /api/v1/zones` trae `RateLimit-Limit: 3`, `RateLimit-Remaining: 2` y `RateLimit-Reset` en [1, 60].
  - **(b) Sin sesión**: la 4ª petición da 429 `TOO_MANY_REQUESTS`, con `retryAfter` y `Retry-After`.
  - **(c) Rutas que no cuentan**: `/healthz`, `/uploads/x.jpg` y `/` no traen encabezados `RateLimit-*` y no consumen el límite (FR-019).
  - **(d) Por cuenta**: dos `Client` con la misma sesión (copiar la cookie) suman al mismo contador; la 6ª petición entre ambos da 429.
  - **(e) Otro usuario**: un segundo usuario no se ve afectado (SC-006).
  - **(f) WebSocket**: `GET /ws` cuenta. Con el límite agotado, `websocket.Dial` falla con estado HTTP 429.
  - **(g) Sin Redis**: con `NewEnvWithConfig(t, cfg, WithoutRedis())`, 20 peticiones pasan sin encabezados ni 429.
  - **(h) Ruta inexistente**: `GET /api/v1/no-existe` da 404, trae `RateLimit-*` y consume el límite (FR-013).
  - **(i) Rechazo anti-CSRF**: un `POST` sin `X-Requested-With` da 403 y también consume el límite (FR-013).

  Depende de T024 (mismo archivo).
- [X] T033 [P] [US3] Crear `frontend/tests/unit/rateLimitNotice.test.tsx`:
  - Al notificar un 429 `TOO_MANY_REQUESTS` con `retryAfter: 3`, se muestra el mensaje y "Podrás continuar en 3 segundos".
  - Con timers falsos, a los 3 s desaparece.
  - Un segundo 429 reinicia la cuenta.
  - Un 429 `RATE_LIMITED` **no** muestra el aviso global (lo muestra `FormError`).

### Implementation for User Story 3

- [X] T034 [US3] En `backend/internal/platform/httpx/ratelimit.go` ([research.md §10, §12 y §13](research.md#13-respuesta-uniforme-para-cualquier-cliente), [contracts/rate-limits.md](contracts/rate-limits.md)):
  - Agregar `func ForPaths(match func(path string) bool, h gin.HandlerFunc) gin.HandlerFunc`. Si la ruta coincide, ejecuta el middleware `h` (que llama a `c.Next()` o aborta); si no coincide, solo llama a `c.Next()`. Para encadenar varios middlewares se monta un `ForPaths` por cada uno. *(Ajuste durante la implementación: la versión con varios handlers no servía con middlewares estándar como `LoadSession`, que llaman a `c.Next()` y ejecutaban el resto de la cadena antes que el limitador.)*
  - Agregar `func RateLimitGeneral(ca *cache.Cache, userPerMin, anonPerMin int) gin.HandlerFunc`:
    - Si `Current(c) != nil`, usa la clave `rl:api:u:{ID}` con límite `userPerMin` (`data-model.md` `Contador.Clave`; `config.RateLimits.UserPerMin`, data-model.md §2). Si no, `rl:api:ip:{ClientIP}` con `anonPerMin` (`data-model.md` `Contador.Clave`; `config.RateLimits.AnonPerMin`, data-model.md §2). Ventana de 1 min.
    - Con `OK=true`, fija `RateLimit-Limit`, `RateLimit-Remaining` (máximo entre 0 y límite menos conteo) y `RateLimit-Reset` (segundos hacia arriba, mínimo 1), **antes** de seguir, para que también salgan en los errores.
    - Si se supera, `Fail(c, RetryErr("TOO_MANY_REQUESTS", reset))`.
    - Con `OK=false`, deja pasar y hace `slog.Warn("límite de peticiones desactivado: Redis no disponible")` como mucho una vez por minuto (FR-022; `atomic.Int64` con la marca de tiempo; [research.md §9](research.md#9-si-redis-no-está-disponible)).

  Depende de T006 (mismo archivo).
- [X] T035 [US3] En `backend/internal/app/app.go`, después de los middlewares globales existentes:
  - `r.Use(httpx.ForPaths(isAPIorWS, sessions.LoadSession()), httpx.ForPaths(isAPIorWS, httpx.RateLimitGeneral(d.Cache, limits.UserPerMin, limits.AnonPerMin)))`, con `isAPIorWS` = prefijo `/api/` o ruta exacta `/ws`.
  - El grupo queda como `api := r.Group("/api/v1", httpx.RequireCSRFHeader())`. Se quita `LoadSession` porque ya corrió, y el límite queda **antes** del control anti-CSRF.
  - El middleware del motor también corre en `NoRoute`, así que las rutas `/api/*` inexistentes cuentan (FR-013).
  - Depende de T007 y T034.
- [X] T036 [US3] Comprobar que `GET /ws` queda cubierto por T035 sin cambiar su ruta en `stories.go` (`chat.ServeWS` sigue haciendo su propia búsqueda de sesión), y dejarlo explicado en un comentario junto a `isAPIorWS` en `backend/internal/app/app.go` ([research.md §12](research.md#12-qué-cuenta-y-qué-no)). Depende de T035 (mismo archivo).
- [X] T037 [P] [US3] Crear `frontend/src/lib/rateLimit.ts`, un estado global mínimo sin librerías:
  - `notifyRateLimited(message: string, retryAfter: number)`.
  - `subscribe(fn)` y `getSnapshot()`, que devuelve `{ message, until } | null`, para `useSyncExternalStore`.
- [X] T038 [US3] Crear `frontend/src/components/RateLimitNotice.tsx`:
  - Usa `useSyncExternalStore` sobre `lib/rateLimit.ts`.
  - Muestra un aviso fijo y visible (`role="status"`, estilo ámbar y legible en teléfono) con `{message} Podrás continuar {formatWait(segundosRestantes)}.`.
  - Actualiza cada segundo y se oculta al llegar a cero.

  Depende de T011 y T037.
- [X] T039 [US3] En `frontend/src/components/AppLayout.tsx`, montar `<RateLimitNotice />` una sola vez, arriba del contenido. Depende de T038.
- [X] T040 [US3] En `frontend/src/main.tsx` ([research.md §16](research.md#16-web-actual-mostrar-el-aviso-sin-perder-lo-escrito-fr-017)):
  - Crear `QueryClient` con `queryCache: new QueryCache({ onError })` y `mutationCache: new MutationCache({ onError })`.
  - `onError`: si el error es un `ApiError` con `code === 'TOO_MANY_REQUESTS'`, ejecutar `notifyRateLimited(e.message, e.retryAfter ?? 60)`. Los `RATE_LIMITED` los muestra solo `FormError` (T028), para no duplicar el mensaje.
  - En `defaultOptions.queries`, agregar `retry: (n, e) => !(e instanceof ApiError && e.status === 429) && n < 3`. Se conservan `staleTime` y `refetchOnWindowFocus`.
  - *(Ajuste durante la implementación: la creación del `QueryClient`, `handleApiError` y `shouldRetry` viven en `frontend/src/lib/queryClient.ts`, para poder probarlas; `main.tsx` solo llama a `createQueryClient()`. Además, `FormError` no muestra los `TOO_MANY_REQUESTS`, porque ya sale el aviso global: un solo aviso.)*
  - Depende de T010 y T037.
- [X] T041 [US3] Verificar FR-017 en los formularios con texto largo:
  - En `frontend/src/features/chat/ConversationPage.tsx`, el campo del mensaje se vacía solo en `onSuccess` del envío (hoy, línea 35) y nunca en `onError`.
  - Revisar `frontend/src/features/listings/PublishPage.tsx` y `EditListingPage.tsx`: no deben reiniciar el formulario antes de la respuesta. Corregir solo si lo hacen.
  - Crear `frontend/tests/unit/chatKeepsText.test.tsx`: con `fetch` simulado que responde 429 `TOO_MANY_REQUESTS`, el texto escrito sigue en el campo y aparece el aviso.

  Depende de T040.
- [X] T042 [US3] En `deploy/.env.example`, agregar `RATE_LIMIT_USER_PER_MIN` y `RATE_LIMIT_ANON_PER_MIN` (contracts/configuration.md). En `deploy/README.md`, sección "Límites e IP real", explicar cómo bajar los límites en un entorno de pruebas para comprobarlos a mano (SC-005 y quickstart Historia 2, pasos 4 a 6). Depende de T029 y T031 (mismos archivos).

**Checkpoint**: `TestGeneralLimit`, `TestSensitiveLimits`, la suite de la spec 001 y Vitest
pasan. Las tres historias funcionan.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T043 [P] En `specs/001-marketplace-ciclistas/contracts/api.md`, sustituir la fila 429 de la tabla de errores por la de [contracts/rate-limits.md › Tabla de errores](contracts/rate-limits.md#tabla-de-errores-actualiza-001contractsapimd) y agregar un enlace a ese contrato en "Convenciones".
- [X] T044 [P] Revisión del Principio V:
  - `grep -rn "GmailAppPassword\|GMAIL_APP_PASSWORD" backend/`: solo debe aparecer en `config.go`, `main.go`, `mail.go` y las pruebas, **nunca** en una llamada a `slog`.
  - `grep -rn "SMTP" backend/ deploy/` solo debe devolver el aviso de compatibilidad (T015) y la documentación del aviso.
  - Con `APP_ENV=staging` y sin Gmail, una solicitud de restablecimiento no deja el enlace en el registro (FR-007).
  - Anotar el resultado en `specs/002-gmail-rate-limiting/checklists/baseline.md`.
- [X] T045 Revisión del Principio III: cada archivo cambiado figura en la tabla "Trazabilidad" de [plan.md](plan.md#constitution-check). Cualquier cambio sin un FR se revierte o se anota como propuesta.
- [X] T046 Lint y formato: `cd backend && golangci-lint run` (config en `backend/.golangci.yml`), `cd frontend && npm run lint` y `npx prettier --check src tests`. Corregir lo que se reporte.
- [X] T047 No regresión (FR-021, SC-007): ejecutar `go test ./...`, `npm test` y `npx playwright test`, y comparar con la línea base de T001 en `specs/002-gmail-rate-limiting/checklists/baseline.md`. Deben pasar las mismas pruebas más las nuevas.
- [ ] T048 Validación manual con [quickstart.md](quickstart.md):
  - Historia 1 con una cuenta de Gmail real y una contraseña de aplicación.
  - Historias 2 y 3 en la app.
  - VPS con Caddy, si está disponible.

  Marcar cada fila en `specs/002-gmail-rate-limiting/checklists/validation.md` (nuevo), indicando qué no se pudo probar y por qué.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: sin dependencias.
- **Foundational (Phase 2)**: depende de T001. Bloquea **US2 y US3**, pero **no US1**.
- **US1 (Phase 3)**: depende solo de T001. T012 depende de T009, y T015 de T003, por compartir
  archivo con la Fase 2. Si se hace US1 antes que la Fase 2, esas dos tareas se adaptan: se crea
  el archivo o se edita la versión actual.
- **US2 (Phase 4)**: depende de la Fase 2 completa.
- **US3 (Phase 5)**: depende de la Fase 2. Comparte archivos con US2 (`ratelimit_test.go`,
  `ratelimit.go`, `.env.example`, `README.md`), así que va **después** de US2.
- **Polish (Phase 6)**: depende de las historias que se vayan a entregar.

### Cadena de dependencias por archivo (tareas secuenciales)

| Archivo | Orden |
|---------|-------|
| `backend/internal/config/config.go` | T002 → T003 → T015 |
| `backend/internal/config/config_test.go` | T009 → T012 |
| `backend/internal/platform/httpx/ratelimit.go` | T006 → T034 |
| `backend/internal/app/app.go` | T007 → T035 → T036 |
| `backend/internal/app/stories.go` | T007 → T027 |
| `backend/tests/integration/ratelimit_test.go` | T024 → T032 |
| `frontend/src/main.tsx` | T040 (T041 lo verifica) |
| `deploy/.env.example` | T020 → T029 → T042 |
| `deploy/docker-compose.yml` | T021 → T030 |
| `deploy/README.md` | T022 → T031 → T042 |

### Within Each User Story

- Las pruebas se escriben primero y deben fallar antes de implementar.
- US1: `explain` y `background` → `mail.go` → `main.go`.
- US2: `service.go` y `reset.go` (T026) → `handler.go` (T025) → `stories.go` (T027).
- US3: middleware → montaje global → frontend → verificación del chat.

---

## Parallel Example: Phase 2

```text
Task: "T004 Counter en backend/internal/platform/cache/cache.go"
Task: "T005 TOO_MANY_REQUESTS y RetryAfter en backend/internal/platform/httpx/errors.go"
Task: "T010 ApiError.retryAfter en frontend/src/api/client.ts"
Task: "T011 formatWait en frontend/src/lib/format.ts"
```

## Parallel Example: User Story 1

```text
Task: "T013 explain_test.go"         Task: "T016 explain.go"
Task: "T014 background_test.go"      Task: "T017 background.go"
Task: "T020 .env.example (Gmail)"    Task: "T021 quitar mailpit"
Task: "T022 README Gmail"            Task: "T023 actualizar 001/quickstart.md"
```

## Parallel Example: User Story 2

```text
Task: "T028 FormError.tsx con tiempo de espera"
Task: "T029 .env.example (límites sensibles y red)"
Task: "T030 docker-compose APP_BIND"
```

## Parallel Example: User Story 3

```text
Task: "T033 rateLimitNotice.test.tsx"
Task: "T037 lib/rateLimit.ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. T001 (línea base).
2. Fase 3 (US1). No necesita la Fase 2.
3. **Validar**: quickstart Historia 1 con Gmail real. `go test ./...` pasa.
4. Publicar: ya se puede operar sin servidor de correo propio.

### Incremental Delivery

1. T001 → US1 → publicar (MVP).
2. Fase 2 → US2 → publicar. Se cierra la falla de IP falsificable y se protegen login,
   recuperación y registro.
3. US3 → publicar. La API queda lista para el cliente móvil.
4. Fase 6 en cada entrega: como mínimo T046 y T047.

### Recomendación de commits

Un commit por tarea o grupo lógico. Antes de cada publicación, comprobar que `git diff 6de8f94`
solo contiene cambios trazables al plan (T045).

---

## Notes

- [P] = archivos distintos y sin dependencias pendientes.
- Total: **48 tareas**. Setup 1 · Foundational 10 · US1 12 · US2 8 · US3 11 · Polish 6.
- Ninguna tarea toca migraciones ni modelos de dominio de la spec 001.
- Si una prueba de la spec 001 falla tras T008, el problema está en los límites del arnés, no en
  la prueba. No se cambia la prueba original.
