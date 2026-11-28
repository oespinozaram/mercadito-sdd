# Data Model: Mercadito Biker v1

**Fecha**: 2026-11-26 · **Plan**: [plan.md](plan.md) · **Spec**: [spec.md](spec.md)

## Convenciones

- Base de datos PostgreSQL 18, con el esquema definido en migraciones SQL (goose) y mapeado con GORM.
- Las claves primarias son `uuid` (v7, ordenables por tiempo), excepto en `zones` y `settings`.
- Las fechas son `timestamptz`, se guardan en UTC y se muestran en `America/Mexico_City`.
- El dinero se guarda en **centavos** (`bigint`) y la moneda es siempre MXN (FR-022).
- `citext` se usa para los correos (comparación sin distinguir mayúsculas).
- Las columnas `created_at` y `updated_at` existen en todas las tablas; se omiten en las listas de abajo.

---

## Entidades

### zones — Zona (FR-003, FR-045)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | serial PK | |
| name | text | obligatorio, único, de 2 a 80 caracteres (por ejemplo "Tepic") |
| active | bool | `true` por defecto. Si es `false`, la zona no aparece para registrarse, pero sigue disponible para filtrar y para los usuarios existentes |

**zone_neighbors** (`zone_id`, `neighbor_id`) con PK compuesta. Se guardan **ambas direcciones** para que la relación sea recíproca. Hay un `CHECK (zone_id <> neighbor_id)`.

No se permite borrar una zona que tenga usuarios (FK `RESTRICT`).

### users — Usuario (FR-001, FR-002, FR-009, FR-049)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| email | citext | obligatorio, único, formato válido |
| password_hash | text | bcrypt; nunca se expone |
| role | enum `rider`, `shop`, `admin` | |
| status | enum `active`, `pending_review`, `rejected`, `suspended` | `rider` empieza en `active`; `shop` empieza en `pending_review` |
| zone_id | int FK → zones | obligatorio para `rider` y `shop` |
| unlock_status | enum `locked`, `endorsements`, `admin`, `revoked` | solo tiene sentido para `rider`; empieza en `locked` |

**Desbloqueado** significa `unlock_status IN ('endorsements','admin')`. Solo un usuario desbloqueado puede publicar (FR-009) y avalar (FR-010).

### rider_profiles — Perfil Ciclista/Mecánico (FR-001, FR-006, FR-008)

| Campo | Tipo | Reglas |
|-------|------|--------|
| user_id | uuid PK/FK → users | |
| display_name | text | obligatorio, de 2 a 80 caracteres |
| label | enum `ciclista`, `mecanico` | obligatorio |
| phone | text | obligatorio, 10 dígitos (México). **Privado**: solo lo ven el propio usuario y el administrador (FR-008) |
| photo_path | text, nulo | |

### shop_profiles — Perfil Tienda (FR-002, FR-007, FR-047)

| Campo | Tipo | Reglas |
|-------|------|--------|
| user_id | uuid PK/FK → users | |
| business_name | text | razón social, obligatoria, de 2 a 120 caracteres |
| address | text | obligatoria. Es pública (FR-007) |
| phone | text | obligatorio, 10 dígitos. Es público (FR-007) |
| logo_path | text, nulo | |
| reviewed_by | uuid FK → users, nulo | administrador que aprobó o rechazó |
| reviewed_at | timestamptz, nulo | |

### sessions — Sesión

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| user_id | uuid FK | |
| token_hash | bytea | único; es el SHA-256 del token de la cookie |
| expires_at | timestamptz | 30 días; se renueva con el uso |

Al suspender a un usuario se borran todas sus sesiones.

### password_reset_tokens — Token de restablecimiento (FR-005)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| user_id | uuid FK | |
| token_hash | bytea | único |
| expires_at | timestamptz | `created_at + 60 min` |
| used_at | timestamptz, nulo | si tiene valor, el token ya no sirve |

### endorsements — Aval (FR-010, FR-011)

| Campo | Tipo | Reglas |
|-------|------|--------|
| endorser_id | uuid FK → users | debe ser un `rider` activo y desbloqueado al momento de avalar |
| endorsee_id | uuid FK → users | debe ser un `rider` |

La PK es (`endorser_id`, `endorsee_id`), lo que garantiza un aval por par, y hay un `CHECK (endorser_id <> endorsee_id)`. Retirar un aval borra la fila.

**Conteo válido** = avales cuyo `endorser` tiene `status='active'` y está desbloqueado.

### listings — Publicación (FR-014 a FR-021, FR-025 a FR-029)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| seller_id | uuid FK → users | `rider` desbloqueado al momento de crear |
| zone_id | int FK → zones | se copia de la zona del vendedor y se actualiza si el vendedor cambia de zona |
| title | text | obligatorio, de 3 a 100 caracteres |
| description | text | obligatoria, de 10 a 2,000 caracteres |
| category | enum `bicicleta`, `componente`, `accesorio`, `ropa_equipo` | obligatoria |
| condition | enum `nuevo`, `usado` | obligatorio |
| price_cents | bigint | `> 0` y como máximo 10,000,000 (equivale a $100,000.00 MXN) |
| status | enum `active`, `reserved`, `sold`, `closed` | `active` al crear |
| moderation_hidden | bool | `false` por defecto. Si es `true`, la publicación está "Oculta por moderación" (FR-016): no sale en búsquedas ni en el perfil público |
| buyer_id | uuid FK → users, nulo | obligatorio si `status='sold'` |
| published_at | timestamptz | se usa para ordenar |
| closed_at | timestamptz, nulo | se llena al pasar a `sold` o `closed` |
| search_text | text, generada | `immutable_unaccent(lower(title||' '||description))`, con índice GIN `gin_trgm_ops` |

Índices: (`status`, `zone_id`, `published_at DESC`) y (`seller_id`, `status`).

**listing_photos**: `id` uuid, `listing_id` FK (`ON DELETE CASCADE`), `position` smallint (de 0 a 9; la 0 es la principal), `path`, `thumb_path`. Una publicación tiene de 1 a 10 fotos; la regla se valida en el servicio.

### conversations — Conversación (FR-031, FR-033, FR-035, FR-036)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| listing_id | uuid FK → listings | |
| buyer_id | uuid FK → users | no puede ser el vendedor |
| last_message_at | timestamptz, nulo | para ordenar la bandeja |
| buyer_last_read_at | timestamptz, nulo | |
| seller_last_read_at | timestamptz, nulo | |

Hay una restricción `UNIQUE (listing_id, buyer_id)`, que garantiza una conversación por comprador y publicación. El vendedor se obtiene de `listings.seller_id`.

**No leídos de un usuario** = número de conversaciones donde participa que tienen algún mensaje de la otra persona con `created_at` posterior a su `*_last_read_at`.

### messages — Mensaje (FR-032, FR-034)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK (v7) | |
| conversation_id | uuid FK | índice (`conversation_id`, `created_at`) |
| sender_id | uuid FK → users | debe ser el comprador o el vendedor de la conversación |
| body | text | de 1 a 2,000 caracteres, sin espacios al inicio ni al final |

Los mensajes **no se editan ni se borran** (FR-034): no existen endpoints para hacerlo.

### ratings — Calificación (FR-037, FR-039)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| listing_id | uuid FK → listings | la publicación debe estar en `status='sold'` |
| rater_id | uuid FK → users | debe ser el `seller_id` o el `buyer_id` de la publicación |
| ratee_id | uuid FK → users | la otra parte |
| stars | smallint | `CHECK (stars BETWEEN 1 AND 5)` |
| comment | text, nulo | hasta 500 caracteres |

Hay una restricción `UNIQUE (listing_id, rater_id)`, que permite una calificación por participante (FR-037).

**Calificación pendiente** = publicación `sold` en la que participo sin una fila propia en `ratings`.

### listing_promotions — Promoción de publicación (FR-040, FR-042, FR-043)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| listing_id | uuid FK → listings | la publicación debe estar `active` al solicitar |
| price_cents | bigint | se copia de `settings` al solicitar |
| status | enum `pending`, `active`, `rejected` | |
| activated_at, ends_at | timestamptz, nulo | `ends_at = activated_at + 30 días` |
| reviewed_by | uuid FK, nulo | |

Solo puede haber una solicitud `pending` o una promoción vigente por publicación a la vez.

**Vigente** = `status='active' AND ends_at > now()`. **Vencida** = `status='active' AND ends_at <= now()`; no se guarda, se deriva.

### shop_promotions — Promoción de tienda (FR-041, FR-042, FR-044)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| shop_id | uuid FK → users | `role='shop'`, `status='active'` |
| title | text | de 3 a 100 caracteres |
| description | text | de 10 a 1,000 caracteres |
| image_path | text | obligatoria |
| keywords | text[] | de 1 a 10 palabras **normalizadas** (minúsculas, sin acentos, sin repetidas), de 2 a 30 caracteres cada una. Índice GIN |
| months | smallint | de 1 a 12 |
| unit_price_cents | bigint | se copia de `settings` |
| total_cents | bigint | `unit_price_cents × months` |
| status | enum `pending`, `active`, `rejected` | |
| activated_at, ends_at | timestamptz, nulo | `ends_at = activated_at + 30 × months días` |
| reviewed_by | uuid FK, nulo | |

### reports — Reporte (FR-048, FR-049, SC-010)

| Campo | Tipo | Reglas |
|-------|------|--------|
| id | uuid PK | |
| reporter_id | uuid FK → users | |
| target_type | enum `listing`, `user` | |
| target_listing_id | uuid FK, nulo | obligatorio si `target_type='listing'` |
| target_user_id | uuid FK, nulo | obligatorio si `target_type='user'` |
| reason | text | de 10 a 1,000 caracteres |
| status | enum `open`, `resolved` | |
| resolution | enum `confirmed_fraud`, `confirmed_other`, `dismissed`, nulo | obligatorio al resolver. Sirve para medir SC-010 |
| resolved_by, resolved_at | | |

### settings — Configuración (FR-050)

Es una tabla de una sola fila (`id = 1`):

| Campo | Tipo | Valor por defecto |
|-------|------|-------------------|
| min_endorsements | smallint | 3 (de 1 a 20) |
| listing_promo_price_cents | bigint | 9,900 ($99.00 MXN) |
| shop_promo_monthly_price_cents | bigint | 29,900 ($299.00 MXN) |
| payment_instructions | text | texto en es-MX que edita el administrador |

---

## Relaciones (resumen)

```text
zones 1─* users                 zones *─* zones (zone_neighbors)
users 1─1 rider_profiles | shop_profiles
users *─* users (endorsements: endorser → endorsee)
users 1─* listings (seller)     listings 1─* listing_photos
listings 1─* conversations      conversations 1─* messages
listings 1─* ratings (máx. 2, solo si sold)
listings 1─* listing_promotions users(shop) 1─* shop_promotions
users 1─* reports (reporter)    reports → listing | user
```

---

## Transiciones de estado

### Publicación (`listings.status`), FR-016 a FR-021

```text
            reservar                    vender (elige comprador de sus conversaciones)
  active ───────────────► reserved ──────────────────────────────────► sold
    ▲  │◄──────────────────  │                                          (final)
    │  │      reactivar      │ cerrar
    │  │                     ▼
    │  └──── cerrar ───────► closed (final)
    │
    └── active ── vender ──► sold
```

| Desde | Acción | Hacia | Condiciones |
|-------|--------|-------|-------------|
| active | reservar | reserved | solo el vendedor |
| reserved | reactivar | active | solo el vendedor |
| active / reserved | vender | sold | `buyer_id` ∈ compradores con conversación en la publicación |
| active / reserved | cerrar | closed | sin comprador |
| active / reserved | eliminar | (borrada) | solo si **no** tiene conversaciones (FR-018) |
| cualquiera | ocultar / mostrar (admin) | (mismo estado) | cambia `moderation_hidden` |

Comportamiento según el estado:

- **Aparece en la búsqueda** solo si `status='active'`, `moderation_hidden=false` y el vendedor tiene `status='active'`.
- **Se pueden iniciar chats nuevos** solo si está `active`.
- **Se pueden enviar mensajes** si está `active` o `reserved`. En `sold` y `closed` las conversaciones son de solo lectura (FR-035).
- **Se puede editar** si está `active` o `reserved` (FR-017).

### Desbloqueo (`users.unlock_status`), FR-009 a FR-012

| Desde | Evento | Hacia |
|-------|--------|-------|
| locked | el conteo válido llega a ≥ `min_endorsements` vigente | endorsements |
| endorsements | el conteo válido baja de `min_endorsements` vigente | locked |
| cualquiera | el administrador otorga | admin |
| cualquiera | el administrador revoca | revoked (los avales ya no desbloquean) |
| admin / revoked | el administrador restablece | se recalcula: endorsements o locked |

Cambiar `min_endorsements` no dispara transiciones; solo afecta a los eventos futuros.

### Cuenta (`users.status`)

`pending_review` (tienda) → `active` (al aprobar) o `rejected` · `active` ↔ `suspended` (por el administrador).

Una cuenta suspendida no puede iniciar sesión; sus publicaciones no salen en búsquedas y sus avales no cuentan. Al suspender, se recalcula `unlock_status` de las personas que avaló.

### Promoción (`*_promotions.status`)

`pending` → `active` (el administrador confirma el pago; se fija `activated_at` y `ends_at`) o `rejected`. Que una promoción `active` esté vigente o vencida se deriva de `ends_at`.

---

## Reglas de validación clave (servicio)

| Regla | Origen |
|-------|--------|
| Registro solo con una `zone.active = true` | FR-003 |
| Una tienda (`role='shop'`) no puede crear publicaciones | FR-015 |
| Una tienda con `status≠active` no puede chatear ni solicitar promociones | US10-1 |
| No se puede avalar si quien avala no está desbloqueado; nadie se avala a sí mismo | FR-010 |
| No se puede iniciar una conversación sobre una publicación propia ni sobre una que no esté `active` | FR-031 |
| Un visitante sin sesión no puede iniciar un chat | FR-030 |
| De 1 a 10 fotos; JPEG, PNG o WebP; hasta 5 MB cada una | FR-014 |
| La búsqueda requiere al menos una zona | caso límite de la spec |
| El precio es `> 0` | caso límite de la spec |
