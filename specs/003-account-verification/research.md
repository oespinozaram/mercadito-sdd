# Research: Verificación de la cuenta al registrarse

**Feature**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · **Fecha**: 2026-12-01

Cada decisión parte del código actual (specs 001 y 002). No quedan puntos por aclarar.

---

## 1. Dónde se guarda que el correo está verificado

- **Decision**: columna `users.email_verified_at timestamptz NULL`. `NULL` = sin verificar.
- **Rationale**: es un dato independiente del estado de la cuenta, y guarda "desde cuándo".
- **Alternatives considered**: un valor nuevo en `user_status` (`unverified`). Se descarta porque
  una tienda puede estar a la vez "En revisión" y sin verificar, y porque muchas consultas filtran
  por `status = 'active'`.

## 2. Cuentas que ya existen

- **Decision**: la migración `0006` agrega la columna y, en la misma transacción, pone `now()` a
  **todas** las filas existentes, sin importar rol o estado (FR-020). No envía correos.
- **Rationale**: es la decisión Q3-A. Una sola sentencia que no se repite.
- **Alternatives considered**: comparar `created_at` con la fecha de publicación en el código.
  Deja una fecha fija en el código para siempre.

## 3. Administradores

- **Decision**: la exención se resuelve **por rol** al calcular el dato:
  `(role = 'admin' OR email_verified_at IS NOT NULL)`, en `Sessions.Lookup` y en `users.Me`.
- **Rationale**: `seed-admin` y el arnés de pruebas insertan administradores con SQL sin la columna;
  así no hay que tocarlos (FR-017).

## 4. Enlace de verificación

- **Decision**: tabla `email_verifications` con **una fila por usuario** (`user_id` es la llave
  primaria). Pedir otro enlace sobrescribe el anterior con `INSERT … ON CONFLICT DO UPDATE`. Se guarda
  solo el hash, con `httpx.NewToken` y `httpx.HashToken`, como en el restablecimiento. Vigencia: 24 h
  según `Clock`.
- **Rationale**: "solo sirve el más reciente" (FR-007) sale de la llave primaria, sin código que
  invalide enlaces y sin carreras con el doble clic.
- **Uso único**: no hace falta `used_at`. Con la cuenta ya verificada, el enlace solo responde "ya
  estaba verificado" (FR-009) y no cambia nada.
- **Alternatives considered**:
  - Reusar `password_reset_tokens` con una columna de tipo. Mezcla dos vigencias y permitiría, por
    error, usar un enlace de un tipo para el otro.
  - Enlace firmado sin tabla. Requiere un secreto nuevo y no permite invalidar el anterior.

## 5. Confirmar con un botón

- **Decision**: el enlace abre `/verificar?token=…` en la SPA, que muestra el botón. Solo el botón
  hace `POST /auth/verification/confirm`. No pide sesión (FR-008).
- **Rationale**: los programas de correo que abren enlaces hacen `GET`; aquí un `GET` no cambia nada.
  Además, la cabecera anti-CSRF ya es obligatoria en los `POST`.
- **Límite**: le basta el límite general. El token tiene 256 bits y no se puede adivinar.

## 6. Envío del correo

- **Decision**: se usa el `mail.Sender` existente, en texto plano. El enlace se guarda en la **misma
  transacción** que crea la cuenta y el correo se envía **después** de confirmarla. Un error de envío
  se registra y no cambia la respuesta 201 (FR-011).
- **Rationale**: `mail.Background` ya envía aparte y registra el motivo en español, sin destinatario
  ni cuerpo. En desarrollo sin Gmail, `Mailer` ya escribe el enlace en el registro.
- **Alternatives considered**: enviar dentro de la transacción. Un Gmail lento bloquearía el registro
  y un fallo lo revertiría.

## 7. Límite de reenvíos

- **Decision**: tres contadores de ventana fija, en este orden, dentro del handler de reenvío:

  | Contador | Clave | Límite | Cuenta |
  |----------|-------|--------|--------|
  | Cuenta | `rl:verify:{userID}` | 3 / h | Solo reenvíos |
  | Red | `rl:verify-ip:{ip}` | 20 / h | Solo reenvíos que pasaron el de la cuenta |
  | Día (global) | `rl:verify-day` | 150 / 24 h | Registros y reenvíos que pasaron los anteriores |

  - Reenvío: `httpx.Limit` en los tres; el que se supera responde `RATE_LIMITED` con `retryAfter`, y
    **no se emite un enlace nuevo**, así que el anterior sigue sirviendo. `FormError` ya muestra
    "Podrás intentarlo de nuevo en …".
  - Registro: `Cache.Hit` sobre el del día. Si se supera, no se envía y se registra un aviso sin
    datos personales; la respuesta 201 no cambia.
  - Cuenta ya verificada: 204 sin enviar ni contar.
  - `password/forgot` no toca estos contadores (FR-022).
- **Por qué los tres**: con solo el de cuenta, una red llega a 80 correos por hora (20 registros y 60
  reenvíos) y agota unos 500 diarios en 6 horas. Con el de red son 40 por hora: 12.5 horas. Solo el
  tope diario lo impide, venga el abuso de donde venga, mientras Redis esté disponible.
- **Por qué 150**: con ventana fija pueden salir dos topes en menos de 24 horas. Con 150 el peor caso
  son 300 y quedan unos 200 de 500. Con 300 serían 600, más que la cuota. Una ventana móvil daría más
  margen, pero con más código; el volumen actual no lo justifica (Principio I).
- **Orden**: de lo particular a lo general, para que una persona insistente no gaste el límite de
  quienes comparten su red.
- **Configuración**: `RATE_LIMIT_VERIFY_EMAIL_PER_HOUR`, `RATE_LIMIT_VERIFY_IP_PER_HOUR` y
  `RATE_LIMIT_VERIFY_EMAILS_PER_DAY`, en **`config.VerifyLimits`, aparte de `config.RateLimits`**,
  con su propio `WithDefaults()`.
- **Por qué aparte**: `config_test.go › TestRateLimitsDefaults` (002) compara `RateLimits` completo.
  Agregarle campos la haría fallar, y no se puede modificar (FR-019).
- **Mensaje de espera largo**: `formatWait` hoy diría "en 1380 minutos". Se agregan las horas solo
  para esperas **mayores a 3600 s**; los casos actuales no cambian.
- **Riesgos aceptados**: hasta 3 reenvíos por hora al correo ajeno que alguien registre; y que agotar
  el tope diario detenga las verificaciones nuevas. Ambos se ajustan por configuración.
- **Alternatives considered**: solo el límite por red (no garantiza la cuota); `RateLimitIP` como
  middleware (contaría también a las cuentas verificadas y a los que frena el límite de la cuenta).

## 8. Cómo se impide el uso sin verificar

- **Decision**: un middleware `httpx.RequireVerified()`: con sesión sin verificar responde 403
  `EMAIL_NOT_VERIFIED`; **sin sesión deja pasar**. Se monta en dos sitios:
  1. En el grupo `session`, después de `RequireSession`. Así toda ruta con sesión, actual o futura,
     queda protegida **por defecto**.
  2. En las 4 rutas públicas de perfil: `GET /users/:id`, `/users/:id/history`,
     `/users/:id/ratings` y `/shops/:id/promotions` (FR-014). El visitante las conserva.
- **Excepciones**: un grupo nuevo `account` (solo `RequireSession`) con `GET /auth/me`,
  `POST /auth/logout` y `POST /auth/verification/resend`.
- **`/ws`**: no pasa por el grupo; `ServeWS` comprueba lo mismo y responde 403.
- **Inmediatez** (FR-016): `Lookup` lee el dato en cada petición; no hay caché que invalidar.
- **Orden**: una tienda sin verificar y en revisión recibe primero `EMAIL_NOT_VERIFIED`.
- **Alternatives considered**: comprobar en cada servicio. Más código y fácil de olvidar.

## 9. Listado sin buscar ni filtrar

- **Decision**: la misma ruta `GET /listings`. El handler decide según quién llama:

  | Quién | `q` o `zones` presentes | Sin ellos |
  |-------|-------------------------|-----------|
  | Verificado o administrador | Como hoy | 400 `VALIDATION`, como hoy |
  | Sin verificar | 403 `EMAIL_NOT_VERIFIED` | Su zona y vecinas |
  | Visitante | 401 `AUTH_REQUIRED` | Todas las zonas |

  `q` de solo espacios y `zones` vacío cuentan como ausentes. `page` siempre se permite.
- **Todas las zonas**: `Search` con la lista vacía omite la condición de zona. Un verificado nunca
  llega con la lista vacía (400), así que la clave de caché no se confunde.
- **Vecinas**: método nuevo `zones.Service.WithNeighbors`, sobre la lista que ya está en caché.
- **Rechazar en vez de ignorar**: SC-005 pide el aviso, y un cliente móvil necesita distinguirlo.
- **Alternatives considered**: una ruta nueva `/listings/recent`. Duplica orden, tarjetas y caché.

## 10. Confirmación de contraseña

- **Decision**: campo `passwordConfirm` en ambos registros. Se compara en **dos lugares**:
  - En la web, antes de enviar, con el mismo mensaje.
  - En el servidor, después de validar la longitud: `VALIDATION` con `fields.passwordConfirm`.
- **Rationale**: el servidor es la garantía (FR-002, también para el cliente móvil). La comparación
  en la web evita gastar el límite de 20 registros por hora y red con cada error de dedo.
- No se recortan espacios ni se cambia de mayúsculas. No se guarda.

## 11. La web

- **Decision**:
  - `Me.emailVerified` (verdadero para administradores).
  - `VerifyEmailBanner` en `AppLayout`: visible en toda la app mientras falte verificar, con el
    correo y "Reenviar correo".
  - Ruta de diseño `VerifiedOnly`, que envuelve las pantallas bloqueadas. Con sesión sin verificar
    muestra `VerifyEmailNotice` en su lugar (correo, reenviar, **cerrar sesión**, porque el botón de
    hoy está en `/cuenta`). Sin sesión no cambia nada.
  - `/verifica-tu-correo`: destino tras registrarse; muestra `VerifyEmailNotice`.
  - `/verificar`: botón y resultado.
  - `ExplorePage`: buscador y filtro solo con uso completo. Si la URL trae `q` o `zones` y no hay uso
    completo, no pide resultados: muestra el aviso y un enlace al listado.
  - `ListingDetailPage`: el botón de chat invita a verificar. Reportar muestra el error de la API.
  - El tiempo real, los no leídos y las calificaciones pendientes se piden solo con uso completo.
- **Rationale**: una sola ruta de diseño evita tocar cada pantalla.

## 12. Pruebas de specs anteriores

Se respeta FR-019 así:

| Caso | Qué pasa | Solución | ¿Cambia una prueba? |
|------|----------|----------|---------------------|
| Cuentas creadas por el arnés | Quedarían sin verificar | `CreateRider` y `CreateShop` las marcan verificadas | No (arnés) |
| Registros directos sin `passwordConfirm` | 400 | `Client.JSON` y `Client.Multipart` lo completan en `/auth/register/*` si falta; `c.Raw` y `c.Send` no | No (arnés) |
| `Mail.Count()` y `LastToken` tras registrar | Contarían el correo nuevo | `CaptureMail` guarda los de verificación en una lista aparte, por asunto | No (arnés) |
| `us2`, `us5`, `us8`, `us9`, `us10`, `perf_search`: buscan sin sesión | 401 | Un cliente verificado hace la búsqueda; el visitante conserva el resto | **Sí** (excepción autorizada) |
| `us6` y `privacy`: `GET /listings?zones=1` sin sesión | 401 | Verificado en `us6`; `GET /listings` sin filtro en `privacy` | **Sí** (excepción autorizada) |
| e2e: "Elige tus zonas para ver publicaciones" para el visitante | Ya no existe | Comprueba la regla nueva | **Sí** (excepción autorizada) |
| e2e: función auxiliar `register()` | Busca una sola etiqueta "Contraseña" y espera el buscador al registrarse | Llena ambos campos (`exact: true`), verifica la cuenta y vuelve a `/` | **Sí** (excepción autorizada, FR-019 b) |

- En `us2`, `us9` y `us10` el reloj avanza 30 días o más: el cliente que busca debe volver a iniciar
  sesión, como ya hace Ana en `us2`.
- Quien busca es una cuenta que la prueba **ya crea** (por ejemplo, Beto), no una nueva: así no
  cambian los conteos de usuarios ni las listas del administrador. En `perf_search`, que no crea
  ninguna, se agrega un ciclista.
- Modificar la auxiliar `register()` es inevitable: la propia feature cambia el formulario y lo que
  sigue al registro. El dueño del producto lo autorizó (FR-019 b).

## 13. Verificar cuentas en e2e

- **Decision**: la auxiliar marca la cuenta con `psql` dentro del contenedor `postgres`
  (`docker compose exec -T`). Exige `COMPOSE_PROJECT_NAME` y que el `UPDATE` afecte exactamente 1
  fila. La web del enlace se prueba con Vitest y el recorrido completo, con integración y a mano.
- **Por qué exigir el proyecto**: sin él, Compose usa el proyecto por defecto, que es el de la base
  real. Con `go run` se indica el proyecto de los contenedores que se levantaron.
- **Entorno aislado**: proyecto `mb-e2e` con un *override* temporal fuera del repo: puerto
  `!override` a `127.0.0.1:18080:8080`, `APP_ENV=development`, `APP_URL=http://localhost:18080`,
  `SESSION_SECURE=false`, Gmail vacío. Se comprobó con `docker compose config` (5.8.1): puerto,
  volúmenes y Gmail quedan separados sin tocar `deploy/.env`.
- **Aviso**: los e2e registran correos `@e2e.mx`. Con Gmail configurado se enviarían **correos
  reales** a un dominio ajeno y rebotarían.
- **Alternatives considered**: leer el enlace del registro (depende de cómo se arrancó la app); una
  ruta de API solo para pruebas (riesgo en producción).

## 14. Comprobar la migración

- **Decision**: una prueba crea una base aparte en el mismo contenedor, migra hasta la 5, inserta un
  ciclista, una tienda en revisión y una cuenta suspendida, migra a la 6 y comprueba que todas están
  verificadas y con el mismo estado. Cubre SC-009 sin afectar a las demás pruebas.
