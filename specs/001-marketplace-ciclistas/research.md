# Research: Mercadito Biker v1

**Fecha**: 2026-11-26 · **Plan**: [plan.md](plan.md)

Este documento resuelve las decisiones técnicas abiertas del plan. Cada una tiene el formato Decisión / Justificación / Alternativas consideradas.

---

## 1. Stack y forma de despliegue

- **Decisión**: Backend en Go con un frontend React compilado e incrustado con `go:embed` en el mismo binario. La imagen Docker es multi-stage (node → go → distroless). `docker compose` levanta `app`, `postgres` y `redis`.
- **Justificación**: El usuario eligió Go + React y "Docker en cualquier lado". Con un solo contenedor y un solo dominio no hace falta CORS, la cookie de sesión se configura de forma trivial y el mismo artefacto sirve para un VPS, Railway, Render o Fly.io.
- **Alternativas consideradas**:
  - Frontend servido por Nginx en un contenedor aparte: es un servicio más y además obliga a configurar el proxy.
  - Frontend en un CDN con la API en otro dominio: requiere CORS y cookies cross-site, y es más difícil de publicar.

## 2. Framework HTTP

- **Decisión**: Gin.
- **Justificación**: Es el framework de Go más usado. Trae enrutamiento por grupos (público / sesión / admin), binding JSON y multipart con validación (`go-playground/validator`) y middlewares listos. Eso significa menos código propio que con la librería estándar.
- **Alternativas consideradas**:
  - `net/http` con el enrutamiento de Go 1.22+: obliga a escribir a mano el binding y la validación.
  - chi y Echo: son equivalentes, pero tienen menos ejemplos y comunidad.
  - Fiber: no usa `net/http`, lo que complica el WebSocket y las pruebas.

## 3. ORM y migraciones

- **Decisión**: GORM v2 con el driver pgx para el acceso a datos, y **goose** con migraciones SQL embebidas que se ejecutan al arrancar. No se usa `AutoMigrate` en producción.
- **Justificación**: El usuario pidió ORM, y GORM es el estándar de facto en Go. Las migraciones en SQL dan control sobre lo que GORM no expresa bien: extensiones (`unaccent`, `pg_trgm`), índices GIN, restricciones `CHECK` y columnas generadas.
- **Alternativas consideradas**:
  - ent: obliga a generar código y es más complejo.
  - sqlc: no es un ORM.
  - `AutoMigrate`: no versiona y es riesgoso para cambiar columnas en producción.

## 4. Búsqueda sin distinguir mayúsculas ni acentos (FR-025)

- **Decisión**:
  - Una función SQL `immutable_unaccent()` y una columna generada `search_text = immutable_unaccent(lower(title || ' ' || description))`, con un índice GIN `pg_trgm`.
  - La consulta parte el texto buscado en palabras normalizadas y exige que **todas** aparezcan (`search_text LIKE '%palabra%'` por palabra).
  - Las promociones de tienda guardan `keywords text[]` ya normalizadas y coinciden con `keywords && ARRAY[palabras_buscadas]`.
  - Orden: `is_promoted DESC, published_at DESC`.
- **Justificación**: Con 10,000 publicaciones, trigramas + LIKE responde en milisegundos. Resuelve los acentos ("bálero" = "balero") y no requiere un motor de búsqueda aparte. Exigir todas las palabras evita resultados que no se buscaron (FR-027).
- **Alternativas consideradas**:
  - Búsqueda de texto completo `tsvector` en español: su derivación de raíces (stemming) puede mezclar términos y su comportamiento cuesta más explicarlo.
  - Elasticsearch o Meilisearch: un servicio más, injustificado en v1.
  - Singularizar plurales ("cadenas" → "cadena"): no está en la spec, así que se descarta por el Principio III. Se anota como posible propuesta futura.

## 5. Estrategia de caché (Redis)

- **Decisión**: Caché de lectura (cache-aside) con **claves versionadas**:

  | Qué se cachea | Clave | Vida (TTL) | Cuándo se invalida |
  |---------------|-------|------------|--------------------|
  | Resultados de búsqueda pública (incluye promociones de tienda) | `search:{v}:{sha1(q,zonas,página)}` | 60 s | Se incrementa `search:v` al crear, editar, cambiar de estado, ocultar o eliminar una publicación, al activar una promoción y al suspender o reactivar un usuario |
  | Zonas y vecinas | `zones:all` | 24 h | Se borra la clave en cualquier cambio de zonas |
  | Configuración (precios, mínimo de avales, instrucciones) | `settings` | 24 h | Se borra la clave al guardar |
  | Resumen de perfil público (avales, promedio, ventas) | `profile:{userId}` | 5 min | Se borra al recibir un aval o una calificación, al editar el perfil y al vender |
  | Límite de intentos | `rl:login:{ip}`, `rl:reset:{email}` | 15 min | Expira solo |

  - **No** se cachea nada que dependa de la sesión: chat, no leídos, "mis publicaciones" ni datos de administración.
  - Las fotos se sirven con `Cache-Control: public, max-age=31536000, immutable`, porque sus nombres son UUID que nunca se reutilizan.
  - En el cliente, TanStack Query guarda los datos 30 s y se invalida tras cada mutación propia.
- **Justificación**: Incrementar la versión deja obsoletas todas las búsquedas con una sola operación, sin tener que rastrear qué clave depende de qué publicación. Una publicación nueva aparece de inmediato (SC-002) y el TTL de 60 s acota cuánto tarda en reflejarse el vencimiento de una promoción.
- **Alternativas consideradas**:
  - TTL sin versión: una publicación nueva tardaría hasta 60 s en aparecer.
  - Invalidar clave por clave: es frágil.
  - Cachear también respuestas privadas: riesgo de filtrar datos (Principio V).
- **Si Redis falla**: la app sigue funcionando y consulta PostgreSQL directamente (la caché es opcional).

## 6. Autenticación y sesiones

- **Decisión**:
  - Sesiones del lado del servidor en la tabla `sessions` de PostgreSQL. Se genera un token aleatorio de 32 bytes y en la base solo se guarda su hash SHA-256.
  - Cookie `mb_session` con HttpOnly, Secure, SameSite=Lax y 30 días de vigencia deslizante.
  - Protección CSRF: las peticiones que modifican datos deben llegar con `Content-Type: application/json` o multipart **y** con el encabezado `X-Requested-With: mercadito`.
  - Contraseñas con bcrypt (cost 12).
- **Justificación**: Es lo más simple y seguro para una SPA en el mismo dominio. Permite cerrar sesión de verdad y que una suspensión expulse al usuario de inmediato (FR-049), cosa que un JWT no permite.
- **Alternativas consideradas**:
  - JWT: no se puede revocar sin una lista negra.
  - Sesiones en Redis: se perderían si Redis se reinicia, y Redis aquí es solo caché.
  - OAuth (Google o Facebook): no lo pide la spec.

## 7. Restablecimiento de contraseña (FR-005)

- **Decisión**:
  - Token aleatorio de un solo uso, del que solo se guarda el hash, con vigencia de **60 minutos**.
  - Se envía por SMTP con go-mail. La configuración SMTP viene del entorno, y en desarrollo se usa **Mailpit**.
  - La respuesta es la misma exista o no el correo, para no revelar qué cuentas existen.
  - Límite de 3 solicitudes por correo cada 15 minutos.
- **Justificación**: Es el estándar de la industria. El SMTP genérico funciona con cualquier proveedor (Brevo, SES, Mailgun, Gmail SMTP).
- **Alternativas consideradas**: SDKs de un proveedor concreto, que atan al proveedor.

## 8. Tiempo real (chat y no leídos)

- **Decisión**:
  - Endpoint `GET /ws` con coder/websocket, autenticado con la cookie de sesión.
  - Un **hub en memoria** guarda `userId → conexiones`, porque un usuario puede tener varias pestañas abiertas.
  - Los mensajes **se envían por REST** (`POST /conversations/{id}/messages`). El servidor los guarda y luego empuja `message.new` y `unread.updated` a los participantes conectados.
  - El cliente se reconecta con espera exponencial y, al reconectar, vuelve a pedir los datos por REST.
- **Justificación**: Toda la validación y la persistencia pasan por un solo camino (REST), que es más fácil de probar. El WebSocket solo notifica y el historial siempre está en PostgreSQL (FR-034).
- **Alternativas consideradas**:
  - Enviar los mensajes por el socket: obliga a duplicar la validación y los errores.
  - Fan-out con Redis pub/sub entre instancias: hoy no se necesita porque hay una sola instancia. Se anota como el paso a seguir si se escala.
  - Server-Sent Events: viable, pero WebSocket es más directo para el chat.

## 9. Fotos (FR-014)

- **Decisión**:
  - Formatos aceptados: JPEG, PNG y WebP, de hasta 5 MB cada uno.
  - Se verifica el tipo real por sus primeros bytes, no por la extensión.
  - Cada foto se decodifica y se **re-codifica** a JPEG con calidad 82 en dos tamaños: hasta 1600 px y miniatura de 400 px. La recodificación **elimina EXIF y GPS**.
  - Se guardan en el volumen `/data/uploads/{uuid}.jpg` y se sirven en `/uploads/...`.
- **Justificación**: Protege la ubicación del vendedor, que suele ir en las fotos tomadas con el teléfono (Principio V). Además, las páginas pesan menos en el teléfono.
- **Alternativas consideradas**:
  - S3 o R2: requiere una cuenta externa y SDK. Hoy no hace falta; se puede cambiar aislando `platform/storage`.
  - Guardar el original: expone datos de ubicación.

## 10. Reglas de desbloqueo por avales

- **Decisión**: `users.unlock_status` puede ser `locked`, `endorsements`, `admin` o `revoked`. El conteo solo incluye avales de usuarios activos y desbloqueados.
  - Al recibir un aval: si el estado es `locked` y el conteo llega al mínimo vigente, pasa a `endorsements`.
  - Al retirarse un aval o suspenderse quien avaló: si el estado es `endorsements` y el conteo queda bajo el mínimo vigente, pasa a `locked`.
  - El administrador puede otorgar (`admin`), revocar (`revoked`) o restablecer (`locked`, con recálculo).
  - Cambiar el mínimo **no** recalcula a nadie de forma retroactiva.
- **Justificación**: Cubre FR-009 a FR-013 y el caso límite "cambiar el mínimo no desbloquea ni bloquea a nadie de forma retroactiva" sin un proceso en segundo plano.
- **Alternativas consideradas**: Calcular el desbloqueo en cada consulta con el mínimo vigente, lo que contradice ese caso límite.

## 11. Promociones y vencimiento

- **Decisión**:
  - La promoción vigente se determina con `status='active' AND ends_at > now()`. "Vencida" no se guarda: se deriva.
  - `ends_at = activated_at + (30 días × meses)`.
  - Al activar una promoción se incrementa `search:v`.
- **Justificación**: No necesita tareas programadas (Principio I). El vencimiento es exacto en la base de datos, y en la búsqueda cacheada se refleja como máximo en 60 s.
- **Alternativas consideradas**: Un cron que marque las promociones vencidas, que es un proceso más.

## 12. Frontend y diseño responsivo

- **Decisión**:
  - React 19 + Vite + TypeScript + Tailwind CSS v4, diseñado primero para teléfono (*mobile-first*): una columna de base y rejilla de 2 a 4 columnas desde `md` en adelante.
  - React Router con rutas en español.
  - TanStack Query para los datos del servidor.
  - Formularios con estado controlado y validación sencilla (los errores del servidor ya llegan en es-MX).
  - Formato de moneda y fechas centralizado en `src/lib/format.ts`.
  - Barra inferior de navegación en el teléfono (Explorar, Publicar, Mensajes con contador, Mi cuenta).
- **Justificación**: Es lo mínimo que da una SPA rápida en el teléfono con caché en el cliente.
- **Alternativas consideradas**:
  - Next.js: el render en servidor exige Node en producción y rompe "un solo binario Go".
  - Redux: innecesario con TanStack Query.
  - Librerías de componentes pesadas (MUI): más peso en el teléfono.

## 13. Pruebas

- **Decisión**:
  - **Integración en Go** con testcontainers (PostgreSQL y Redis reales): un archivo por historia de usuario que prueba los escenarios de aceptación vía HTTP.
  - **Unitarias** en Go para las reglas puras (desbloqueo, transiciones de estado, normalización de palabras, cálculo de vigencias).
  - **Vitest** para el formato MXN y los componentes clave.
  - **Playwright** para los flujos de punta a punta, con perfiles de teléfono y escritorio.
- **Justificación**: Las pruebas de integración contra servicios reales detectan errores de SQL y GORM que los mocks esconden.
- **Alternativas consideradas**: Mocks del ORM, que dan una falsa seguridad.

## 14. Publicación en internet

- **Decisión**:
  - **VPS**: `docker compose --profile vps up -d` con Caddy, que obtiene el certificado HTTPS automáticamente para el dominio configurado en `.env`.
  - **PaaS** (Railway, Render, Fly.io): se despliega la imagen `app`, se conectan PostgreSQL y Redis gestionados por el proveedor y se monta un volumen persistente en `/data/uploads`.
  - Las migraciones se ejecutan solas al arrancar.
  - El primer administrador se crea con el comando `api seed-admin`, que lee el correo y la contraseña del entorno.
- **Justificación**: Es el mismo artefacto en todos los destinos, con un solo comando para publicar.
- **Alternativas consideradas**: Kubernetes: desproporcionado para la v1.
