# Research: Envío de correo con Gmail y límite de peticiones

**Feature**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · **Fecha**: 2026-11-28

Cada decisión parte del código actual de la spec 001 (`backend/internal/platform/mail`,
`backend/internal/platform/httpx/session.go`, `backend/internal/platform/cache`). Lo que no cambia se
indica explícitamente para no romper la funcionalidad anterior (FR-021).

---

## 1. Cómo enviar por Gmail con contraseña de aplicación

- **Decision**: seguir usando `wneessen/go-mail` (ya es dependencia) contra `smtp.gmail.com:587` con
  **STARTTLS obligatorio** (`TLSMandatory`) y autenticación **PLAIN**. El usuario SMTP es la
  dirección de Gmail, y la contraseña es la contraseña de aplicación. Host, puerto, política TLS y
  tipo de autenticación quedan **fijos en el código** como constantes, no en la configuración
  (FR-002). Se usa un tiempo de espera de conexión y envío de **15 s**.
- **Rationale**: es la forma documentada por Google para clientes SMTP con contraseña de
  aplicación. Reusar la librería existente no agrega dependencias (Principio I). Con STARTTLS
  obligatorio, la contraseña nunca viaja sin cifrar. Hoy se usa `TLSOpportunistic`, que con Gmail
  funciona, pero permitiría un degradado.
- **Alternatives considered**:
  - **Puerto 465 (TLS implícito)**: funciona igual, pero 587 es el recomendado y el más permitido
    por proveedores de VPS. Algunos bloquean 465 y 25.
  - **Gmail API con OAuth2**: requiere un proyecto en Google Cloud, una pantalla de consentimiento
    y la renovación de tokens. Es mucho más complejo, y el usuario pidió contraseña de aplicación
    de forma explícita.
  - **Mantener SMTP genérico + Gmail**: se descarta por la decisión de la spec (Assumptions: "se
    reemplaza, no se suma").

## 2. Formato de la contraseña de aplicación

- **Decision**: al cargar la configuración se **quitan los espacios** de `GMAIL_APP_PASSWORD`.
  Google la muestra como `abcd efgh ijkl mnop` y el operador suele copiarla así. Si, sin espacios,
  no tiene 16 caracteres, se registra un **aviso** al arrancar, sin detener la app.
- **Rationale**: evita el error de configuración más común, sin bloquear el arranque si Google
  cambia el formato en el futuro.
- **Alternatives considered**: rechazar el arranque si no mide 16. Se descarta porque es frágil
  ante cambios de Google y FR-006 solo exige que el dato esté presente.

## 3. Remitente

- **Decision**: `From` = `"{MAIL_FROM_NAME}" <{GMAIL_ADDRESS}>`, con `MAIL_FROM_NAME` =
  `Mercadito Biker` por defecto (FR-003). No se permite configurar otra dirección de remitente.
- **Rationale**: Gmail reescribe o rechaza un `From` distinto de la cuenta autenticada (salvo los
  alias verificados). Fijarlo a la cuenta evita correos marcados como suplantación.
- **Alternatives considered**: mantener `SMTP_FROM` libre. Se descarta porque provocaría fallos
  silenciosos de entrega con Gmail.

## 4. No bloquear la petición mientras Gmail responde

- **Decision**: el envío real se hace **en segundo plano**. Un decorador `mail.Background` envuelve
  al remitente de Gmail: `Send` regresa de inmediato y lanza el envío en una goroutine con su
  propio contexto (independiente de la petición HTTP) y un límite de 30 s. Si falla, se registra
  el motivo (§5). El decorador **solo se usa en `main.go`**. Las pruebas de integración siguen
  inyectando `CaptureMail`, que es síncrono, así que no cambian.
- **Rationale**:
  - Cumple el caso límite "Gmail no responde: la solicitud no se queda colgada más de unos
    segundos".
  - Quita una diferencia de tiempos que hoy existe: una cuenta registrada tarda más en responder
    porque se envía correo, y eso permite averiguar qué correos están registrados (Principio V,
    FR-020).
- **Alternatives considered**:
  - **Envío síncrono con 15 s de espera**: el usuario podría esperar 15 s y se mantiene la fuga de
    tiempos.
  - **Cola persistente (tabla y worker)**: excesivo para un correo ocasional (Principio I). Se
    acepta que un envío en curso se pierda si la app se reinicia en ese mismo segundo. El usuario
    puede volver a solicitarlo.

## 5. Mensajes para el operador cuando falla el envío

- **Decision**: una función pura `mail.Explain(err) string` traduce el error SMTP a un motivo en
  español. Se registra con `slog.Error("no se pudo enviar el correo", "motivo", ..., "asunto", ...)`.
  - `535` / `5.7.8` → "Gmail rechazó las credenciales: revisa GMAIL_ADDRESS y GMAIL_APP_PASSWORD
    (¿se revocó la contraseña de aplicación?)".
  - `5.4.5` / `550` con "limit" → "Gmail rechazó el envío por cuota diaria de la cuenta".
  - Tiempo agotado o error de red → "No se pudo conectar con Gmail (red o tiempo de espera)".
  - Cualquier otro → "Gmail rechazó el envío" + el código, si lo hay.

  **Nunca** se registran el destinatario completo, el cuerpo ni la contraseña. Los errores de
  go-mail no incluyen la contraseña.
- **Rationale**: cumple SC-008 y FR-005. Al ser una función pura, se prueba con errores simulados
  sin conectarse a Gmail.
- **Alternatives considered**: registrar el error crudo. Se descarta porque no es legible para
  quien opera la app.

## 6. Desarrollo sin Gmail y Mailpit

- **Decision**:
  - Sin `GMAIL_ADDRESS` y con `APP_ENV=development`, el `Mailer` **escribe en el registro** el
    asunto y el cuerpo del correo (FR-007, escenario 5 de la Historia 1). Así se puede copiar el
    enlace de restablecimiento.
  - Sin `GMAIL_ADDRESS` en cualquier otro entorno que no sea producción (por ejemplo, `staging`),
    solo se registra el asunto. Así, un entorno de pruebas expuesto a internet nunca deja tokens
    de restablecimiento en el registro (Principio V).
  - En producción la app no arranca sin los datos de Gmail (FR-006).
  - Se **elimina el servicio `mailpit`** del `docker-compose.yml`, porque ya no hay forma de
    apuntar el envío a otro servidor. El perfil `dev` deja de tener servicios propios:
    `--profile dev` sigue funcionando y no levanta nada extra.
- **Rationale**: es el Principio I. Mantener Mailpit exigiría volver a configurar servidor y puerto,
  justo lo que la spec quita.
- **Alternatives considered**: una variable oculta `MAIL_SMTP_HOST` para desarrollo. Se descarta
  porque reintroduce la configuración genérica (alcance fantasma, Principio III).

## 7. Compatibilidad con la configuración anterior

- **Decision**: si al arrancar existe alguna variable `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`,
  `SMTP_PASS` o `SMTP_FROM`, se registra un aviso: "Las variables SMTP_* ya no se usan; configura
  GMAIL_ADDRESS y GMAIL_APP_PASSWORD". **No** se usan sus valores.
- **Rationale**: quien actualice un `.env` existente se entera del cambio sin que la app falle en
  desarrollo. En producción, FR-006 ya obliga a configurar Gmail.

---

## 8. Algoritmo del límite

- **Decision**: **ventana fija** sobre Redis. Ya se usa hoy en `Cache.Hit`; se corrige y se amplía.
  Un solo `MULTI` ejecuta `INCR clave` → `EXPIRE clave ventana NX` → `PTTL clave` y devuelve
  `(conteo, tiempo restante)`. Con `EXPIRE ... NX`, la ventana empieza con la primera petición y no
  se alarga con las siguientes. Además, se corrige la carrera actual (si fallaba el `EXPIRE`
  separado, la clave quedaba sin vencimiento y bloqueaba para siempre).
- **Rationale**:
  - Es la opción más simple que ya existe en el código.
  - Da directamente lo que piden FR-015 y FR-016: lo que queda y cuándo se reinicia.
  - El defecto conocido de la ventana fija (hasta el doble de ráfaga en el borde entre ventanas) es
    irrelevante para proteger la app con estos valores.
- **Alternatives considered**:
  - **GCRA o token bucket (`go-redis/redis_rate`)**: más preciso, pero agrega una dependencia y
    lógica en Lua para un beneficio que aquí no se necesita.
  - **Límite en memoria del proceso**: se pierde el conteo entre reinicios y no coincide con lo que
    ya hace el login. Redis ya está.
  - **Limitar en Caddy**: no sabe quién tiene sesión (FR-013 cuenta por cuenta) y no existe en el
    despliegue PaaS.

## 9. Si Redis no está disponible

- **Decision**: **se deja pasar** (*fail-open*), igual que hoy. No se agregan encabezados de límite
  y se registra un aviso como mucho una vez por minuto.
- **Rationale**: la spec 001 definió Redis como no esencial: la app degrada sin caché. Bloquear
  todo el tráfico por una caída de Redis sería peor que el abuso que se quiere prevenir.
- **Alternatives considered**: *fail-closed*. Se descarta porque convierte una caída de Redis en
  una caída total de la app.

## 10. A quién se le cuenta cada límite

| Límite | Sujeto | Clave en Redis | Ventana |
|--------|--------|----------------|---------|
| General con sesión | ID de la cuenta | `rl:api:u:{userID}` | 1 min |
| General sin sesión | IP real | `rl:api:ip:{ip}` | 1 min |
| Inicio de sesión | IP real + correo normalizado | `rl:login:{ip}:{email}` (antes `rl:login:{ip}`) | 15 min |
| Restablecer (por red) | IP real | `rl:forgot:{ip}` | 1 h |
| Restablecer (por correo) | correo normalizado | `rl:reset:{email}` (ya existe; la ventana pasa de 15 min a 1 h) | 1 h |
| Registro | IP real | `rl:register:{ip}` (compartido entre ciclista y tienda) | 1 h |

- **Decision**:
  - El límite general corre como middleware **global del motor**, filtrado por ruta
    (`httpx.ForPaths`: prefijo `/api/` o `/ws` exacto). Va después de `LoadSession()`, para saber
    si hay cuenta, y **antes** de `RequireCSRFHeader()`. Así cuentan también las rutas `/api/*`
    inexistentes (el middleware del motor corre también en `NoRoute`) y los rechazos anti-CSRF
    (FR-013).
  - Los límites de restablecer por red y de registro corren como middleware de ruta, después del
    general.
  - El de login necesita el correo del cuerpo, así que se evalúa **dentro del handler**, después de
    leer el JSON, con `httpx.Limit(c, ca, key, limit, window) bool`, que responde el 429 y devuelve
    `false`.
  - El de restablecer por correo sigue dentro de `ForgotPassword` y es **silencioso**: responde
    202 igual (FR-020).
- **Rationale**:
  - Contar por cuenta hace que web y móvil compartan el límite (Historia 3, escenario 4). Contar
    por IP antes de la sesión es lo único disponible para visitantes.
  - **IP compartida (CGNAT)**: en México, los operadores móviles comparten una misma IP pública
    entre muchos clientes. Contar el login solo por IP bloquearía a todos tras 10 entradas, y
    contarlo por IP + correo protege a cada cuenta contra la fuerza bruta sin castigar a los
    demás. Por eso los límites por red de registro y recuperación suben a 20 por hora y el general
    sin sesión a 300 por minuto. Es más alto que el de 120 con sesión porque una IP puede agrupar
    a muchas personas, y una cuenta es una sola.
  - **Riesgo aceptado**: probar muchas cuentas distintas desde una misma IP (*credential
    stuffing*) solo lo frena el límite general sin sesión. Para la v1, con cuentas que no pueden
    publicar sin avales, se considera suficiente. Si aparece en el uso real, se propone por
    separado.

## 11. IP real detrás de Caddy o de un PaaS

- **Hallazgo**: `app.New` nunca llama a `SetTrustedProxies`, así que Gin **confía en cualquier
  `X-Forwarded-For`**. Cualquiera puede inventar su IP y saltarse el límite de login actual. Esto
  incumple FR-018 y se corrige aquí.
- **Decision**:
  - Nueva variable `TRUSTED_PROXIES` (lista de IP/CIDR separadas por comas). **Vacía por defecto =
    no confiar en nadie**: la IP es la del socket. Es correcto en desarrollo y cuando la app se
    expone directo.
  - `app.New` siempre llama `r.SetTrustedProxies(cfg.TrustedProxies)`. Si un valor es inválido, la
    app no arranca y lo indica.
  - **VPS con Caddy**: el `.env.example` y el README indican
    `TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8`, que son las redes internas de Docker.
    Además, `APP_BIND=127.0.0.1` publica el puerto 8080 solo en el propio servidor. Así, lo único
    que puede llegar a la app con un `X-Forwarded-For` es Caddy.
  - Caddy ya reemplaza el `X-Forwarded-For` entrante con la IP real del cliente, y no hay que
    tocar el `Caddyfile`.
  - **PaaS**: el README explica que hay que poner en `TRUSTED_PROXIES` el rango del balanceador del
    proveedor según su documentación.
- **Rationale**: con la configuración mínima, la IP no se puede falsificar en ninguno de los dos
  despliegues.
- **Alternatives considered**:
  - **Confiar siempre en `X-Forwarded-For`**: es el comportamiento actual y es inseguro.
  - **Fijar una subred a la red de Compose**: puede chocar con redes existentes en el servidor.
  - **`TrustedPlatform` de Gin (`Fly-Client-IP`, `CF-Connecting-IP`)**: es específico de cada
    proveedor. Se documenta como propuesta si se despliega en uno que lo requiera.

## 12. Qué cuenta y qué no

- **Decision**:
  - **Cuentan**: todo `/api/*`, exista la ruta o no, y `GET /ws` (abrir la conexión). Los cubre el
    mismo middleware global de §10, sin tocar la ruta de `/ws`.
  - **No cuentan** (FR-019): `/healthz`, `/uploads/*`, el frontend embebido (`NoRoute`) y los
    mensajes que ya viajan dentro de una conexión WebSocket abierta. Hoy el WebSocket solo empuja
    eventos y los mensajes de chat se envían por REST, así que también cuentan.
- **Rationale**: un solo filtro por prefijo decide qué cuenta. No hace falta una lista de
  excepciones.

## 13. Respuesta uniforme para cualquier cliente

- **Decision**:
  - **Encabezados en toda respuesta de `/api/*` y `/ws`** (FR-016), en formato de los borradores
    IETF `RateLimit` y separados: `RateLimit-Limit`, `RateLimit-Remaining` y `RateLimit-Reset` (en
    segundos).
  - **En el 429**: además, `Retry-After: {segundos}` y en el cuerpo `error.retryAfter` (entero,
    segundos, mínimo 1) (FR-015).
  - **Dos códigos**:
    - `TOO_MANY_REQUESTS` para el límite general: "Estás haciendo demasiadas acciones muy rápido.
      Espera un momento e inténtalo de nuevo."
    - `RATE_LIMITED` (sin cambios) para los sensibles: "Demasiados intentos. Espera unos minutos e
      inténtalo de nuevo."

  Detalle en [contracts/rate-limits.md](contracts/rate-limits.md).
- **Rationale**: un cliente móvil futuro solo necesita leer `429` + `Retry-After` (estándar HTTP),
  o `error.retryAfter` si prefiere el cuerpo. Mantener `RATE_LIMITED` no rompe a la web actual ni a
  la prueba existente de login.
- **Alternatives considered**: un único código. Se descarta porque la spec pide mensajes distintos
  para el abuso de acciones sensibles y para el uso excesivo general.

## 14. Valores ajustables

- **Decision**: solo se configuran las **cantidades**. Las ventanas quedan fijas en el código
  (1 min, 15 min, 1 h), porque la spec no pide cambiarlas.

  | Variable | Defecto |
  |----------|---------|
  | `RATE_LIMIT_USER_PER_MIN` | 120 |
  | `RATE_LIMIT_ANON_PER_MIN` | 300 |
  | `RATE_LIMIT_LOGIN_PER_15MIN` | 10 |
  | `RATE_LIMIT_FORGOT_PER_HOUR` | 20 |
  | `RATE_LIMIT_RESET_EMAIL_PER_HOUR` | 3 |
  | `RATE_LIMIT_REGISTER_PER_HOUR` | 20 |

  `config.Load` rechaza valores no numéricos o ≤ 0. `app.New` usa el valor por defecto cuando un
  campo llega en cero, para que el arnés de pruebas y `main` usen la misma regla.
- **Rationale**: cumple FR-014 con 6 variables. Permite SC-005 (bajar el general a 20 para probarlo
  a mano).
- **Alternatives considered**: configurar las ventanas. Se descarta por alcance fantasma.

## 15. Pruebas existentes (no regresión, FR-021)

- **Hallazgo**: `harness_test.go` construye `config.Config{AppURL: ...}` y registra muchos usuarios
  desde `127.0.0.1`. Con los valores por defecto, el límite de registro (20 por hora) y el general
  sin sesión (300 por minuto) romperían varias pruebas de la spec 001.
- **Decision**:
  - `NewEnv` fija límites altos (10,000) para todo, **excepto el de login, que se deja en 10** para
    que la prueba existente "demasiados intentos de login dan 429" siga validando el valor real.
    Esa prueba usa siempre el mismo correo (`ana@test.mx`), así que sigue siendo válida con el
    conteo por IP + correo.
  - Una variante `NewEnvWithConfig(t, cfg, opts...)` permite que las pruebas nuevas usen valores
    bajos, `TrustedProxies` y, con `WithoutRedis()`, una caché deshabilitada.
  - Redis ya se vacía por prueba (`FlushAll`), así que los contadores no se cruzan.

## 16. Web actual: mostrar el aviso sin perder lo escrito (FR-017)

- **Decision**:
  - `ApiError` agrega `retryAfter?: number`, leído de `error.retryAfter`.
  - TanStack Query: `retry` devuelve `false` si el estado es 429, para no empeorar la situación.
  - Un `QueryCache`/`MutationCache` con `onError` publica **solo los `TOO_MANY_REQUESTS`** a un
    pequeño estado global. Un componente `RateLimitNotice` en `AppLayout` muestra el mensaje con
    una cuenta regresiva ("Podrás continuar en 42 segundos.") y desaparece al llegar a cero.
  - Los `RATE_LIMITED` (login, recuperación y registro) los muestra solo `FormError`, como
    "Demasiados intentos. Podrás intentarlo de nuevo en 12 minutos.", para no duplicar el aviso.
    `formatWait(seconds)` ("en 45 segundos", "en 12 minutos") vive en `lib/format.ts`.
  - Los formularios no limpian sus campos ante un error. El chat ya vacía el campo solo en
    `onSuccess` (`ConversationPage.tsx`); se verifica con una prueba.
  - El WebSocket ya reconecta con espera de 1 a 30 s, así que un 429 al abrirlo no requiere
    cambios.
- **Rationale**: es un punto único de manejo y no hay que tocar cada pantalla.
- **Alternatives considered**: reintentar en automático tras `Retry-After`. Se descarta porque
  oculta el problema y la spec pide mostrar el mensaje.
