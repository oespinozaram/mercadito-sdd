# Contrato REST: Mercadito Biker API v1

**Base**: `/api/v1` (mismo dominio que el frontend) · **Formato**: JSON en UTF-8, excepto las subidas de archivos, que usan `multipart/form-data`.

## Convenciones

- **Autenticación**: cookie `mb_session`, que es HttpOnly. Niveles de acceso: 🌐 público · 🔑 con sesión · 🏪 tienda aprobada · 🚲 ciclista/mecánico · 🔓 ciclista/mecánico desbloqueado · 🛡️ administrador.
- **CSRF**: todo `POST`, `PATCH`, `PUT` y `DELETE` debe enviar el encabezado `X-Requested-With: mercadito`.
- **Dinero**: los montos van como `priceCents` (entero). La API **no** da formato; el frontend lo muestra como `$1,250.00 MXN`.
- **Fechas**: ISO-8601 en UTC.
- **Paginación**: se usan `?page=1&pageSize=20` (máximo 50). La respuesta tiene la forma `{ items: [...], page, pageSize, total }`.
- **Errores** (mensajes siempre en es-MX):

  ```json
  { "error": { "code": "LISTING_HAS_CONVERSATIONS", "message": "Esta publicación ya tiene conversaciones; puedes cerrarla para que quede en tu historial.", "fields": { "price": "El precio debe ser mayor a $0.00 MXN" } } }
  ```

  | Código HTTP | Cuándo |
  |-------------|--------|
  | 400 | Validación (`fields` trae el detalle) |
  | 401 | Sin sesión (`AUTH_REQUIRED`) |
  | 403 | Sin permiso: `NOT_UNLOCKED`, `SHOP_CANNOT_SELL`, `SHOP_PENDING_REVIEW`, `ADMIN_ONLY` |
  | 404 | No existe, o no es visible para quien pregunta |
  | 409 | Conflicto de estado: `LISTING_NOT_ACTIVE`, `ALREADY_RATED`, `ALREADY_ENDORSED`, `LISTING_HAS_CONVERSATIONS`, `PROMOTION_ALREADY_PENDING` |
  | 429 | `RATE_LIMITED` (acciones sensibles) · `TOO_MANY_REQUESTS` (límite general). Siempre con `retryAfter`. Ver [002/contracts/rate-limits.md](../../002-gmail-rate-limiting/contracts/rate-limits.md) |

- **Límites de peticiones** (desde la spec 002): toda ruta `/api/*` y `/ws` cuenta para un límite general por cuenta o por IP, y publica los encabezados `RateLimit-Limit`, `RateLimit-Remaining` y `RateLimit-Reset`. El login, la recuperación de contraseña y el registro tienen además límites propios. Contrato completo: [002/contracts/rate-limits.md](../../002-gmail-rate-limiting/contracts/rate-limits.md).
- **Caché**: los endpoints marcados con ♻️ sirven su respuesta desde la caché Redis cuando la petición es anónima o no depende de la sesión (ver [research.md §5](../research.md)).

### Tipos compartidos

```ts
Zone           { id, name, active, neighborIds: number[] }
PublicUser     { id, role: "rider"|"shop", displayName, label?: "ciclista"|"mecanico",
                 photoUrl?, zone: {id,name}, endorsementCount?, ratingAvg?, ratingCount,
                 salesCount?, // shop agrega: address, phone, businessName, logoUrl
               }
ListingCard    { id, title, priceCents, zone: {id,name}, publishedAt, thumbUrl, isPromoted }
Listing        { ...ListingCard, description, category, condition, status,
                 photos: [{id,url,thumbUrl,position}], seller: PublicUser,
                 viewer: { isSeller, canStartChat, conversationId? } }
ShopPromoCard  { id, shop: {id,businessName,logoUrl,zone}, title, description, imageUrl }
```

`PublicUser` **nunca** incluye el `email` ni el `phone` de un ciclista o mecánico (FR-006, FR-008).

---

## Autenticación y cuenta

| Método y ruta | Acceso | Cuerpo / parámetros | Respuesta | FR |
|---------------|--------|---------------------|-----------|----|
| `POST /auth/register/rider` | 🌐 | `{ email, password, displayName, label, phone, zoneId }` | 201 `Me` y abre sesión | FR-001, FR-003 |
| `POST /auth/register/shop` | 🌐 | multipart: `email, password, businessName, address, phone, zoneId, logo?` | 201 `Me` (con `status: "pending_review"`) | FR-002 |
| `POST /auth/login` | 🌐 | `{ email, password }` | 200 `Me` · 401 `INVALID_CREDENTIALS` · 403 `ACCOUNT_SUSPENDED` · 429 | |
| `POST /auth/logout` | 🔑 | | 204 | |
| `GET /auth/me` | 🔑 | | 200 `Me` | |
| `POST /auth/password/forgot` | 🌐 | `{ email }` | 202 siempre, exista o no el correo | FR-005 |
| `POST /auth/password/reset` | 🌐 | `{ token, newPassword }` | 204 · 400 `TOKEN_INVALID_OR_EXPIRED` | FR-005 |

```ts
Me { id, email, role, status, zone, unlockStatus?, endorsementCount?, minEndorsements?,
     profile: { displayName, label, phone, photoUrl } | { businessName, address, phone, logoUrl } }
```

La contraseña debe tener al menos 8 caracteres.

## Perfil

| Método y ruta | Acceso | Cuerpo | Respuesta | FR |
|---------------|--------|--------|-----------|----|
| `PATCH /me/profile` | 🔑 | campos editables del perfil y `zoneId` (solo zonas activas) | 200 `Me` | FR-004 |
| `PUT /me/photo` | 🔑 | multipart `photo` (en una tienda, es el logotipo) | 200 `Me` | FR-001, FR-002 |
| `GET /users/{id}` ♻️ | 🌐 | | 200 `PublicUser` | FR-006, FR-007 |
| `GET /users/{id}/history` | 🌐 | paginado | 200 `ListingCard[]` vendidas o cerradas, en solo lectura | FR-021 |
| `GET /users/{id}/ratings` | 🌐 | paginado | 200 `[{ stars, comment, raterName, createdAt }]` | FR-039 |
| `GET /shops/{id}/promotions` | 🌐 | | 200 `ShopPromoCard[]` vigentes | FR-007 |

## Zonas y configuración pública

| Método y ruta | Acceso | Respuesta | FR |
|---------------|--------|-----------|----|
| `GET /zones` ♻️ | 🌐 | 200 `Zone[]`; agrega `?forRegistration=true` para recibir solo zonas activas | FR-003, FR-024 |
| `GET /payment-info` ♻️ | 🔑 | 200 `{ listingPromoPriceCents, shopPromoMonthlyPriceCents, paymentInstructions }` | FR-040, FR-041 |

## Avales

| Método y ruta | Acceso | Respuesta | FR |
|---------------|--------|-----------|----|
| `POST /users/{id}/endorsement` | 🔓 | 201 `{ endorsementCount }` · 403 `NOT_UNLOCKED` · 409 `ALREADY_ENDORSED` · 400 `CANNOT_ENDORSE_SELF` / `TARGET_NOT_RIDER` | FR-010 |
| `DELETE /users/{id}/endorsement` | 🚲 | 204 | FR-011 |
| `GET /users/{id}/endorsement` | 🔑 | 200 `{ endorsedByMe: boolean, canEndorse: boolean, reason?: "NOT_UNLOCKED"|"CANNOT_ENDORSE_SELF"|"TARGET_NOT_RIDER" }`. No se cachea, porque depende de quien mira | FR-010, FR-011 |
| `GET /me/unlock-status` | 🚲 | 200 `{ unlockStatus, endorsementCount, minEndorsements, missing }` | FR-013 |

## Publicaciones y búsqueda

| Método y ruta | Acceso | Cuerpo / parámetros | Respuesta | FR |
|---------------|--------|---------------------|-----------|----|
| `GET /listings` ♻️ | 🌐 | `?zones=1,2&q=cadena&page=1` (`zones` es obligatorio) | 200 `{ items: ListingCard[], page, pageSize, total, shopPromotions: ShopPromoCard[] (máx. 3) }`. Orden: promocionadas primero y luego `publishedAt` descendente | FR-023 a FR-028, FR-044 |
| `GET /listings/{id}` | 🌐 | | 200 `Listing`. Una publicación `reserved` llega con `canStartChat:false`. Una `sold` o `closed` llega sin conversaciones para quien no participó. Una oculta por moderación da 404 (excepto al administrador) | FR-021, FR-029 |
| `POST /listings` | 🔓 | multipart: `title, description, category, condition, priceCents, photos[1..10]` | 201 `Listing` · 403 `NOT_UNLOCKED` / `SHOP_CANNOT_SELL` | FR-014, FR-015 |
| `PATCH /listings/{id}` | dueño | campos de texto o precio | 200 `Listing` · 409 si está `sold` o `closed` | FR-017 |
| `POST /listings/{id}/photos` | dueño | multipart `photos[]` (el total no puede pasar de 10) | 200 `Listing` | FR-014 |
| `DELETE /listings/{id}/photos/{photoId}` | dueño | (no se puede quitar la última foto) | 200 `Listing` | FR-014 |
| `DELETE /listings/{id}` | dueño | | 204 · 409 `LISTING_HAS_CONVERSATIONS` | FR-018 |
| `POST /listings/{id}/reserve` | dueño | | 200 `Listing` | FR-019 |
| `POST /listings/{id}/reactivate` | dueño | | 200 `Listing` | FR-019 |
| `POST /listings/{id}/sell` | dueño | `{ buyerId }` (debe tener conversación en la publicación) | 200 `Listing` · 400 `BUYER_NOT_IN_CONVERSATIONS` | FR-020 |
| `POST /listings/{id}/close` | dueño | | 200 `Listing` | FR-020 |
| `GET /me/listings` | 🚲 | `?status=active,reserved,sold,closed` | 200 `ListingCard[]` con `status` y `moderationHidden` | |

## Chat

| Método y ruta | Acceso | Cuerpo | Respuesta | FR |
|---------------|--------|--------|-----------|----|
| `POST /listings/{id}/conversations` | 🔑 (una tienda debe estar aprobada) | | 201 o 200 `Conversation` (crea la conversación o devuelve la existente) · 409 `LISTING_NOT_ACTIVE` · 400 `CANNOT_CHAT_OWN_LISTING` | FR-030, FR-031 |
| `GET /conversations` | 🔑 | paginado; `?listingId=` opcional (solo el vendedor de esa publicación ve todas sus conversaciones; un comprador ve solo la suya) | 200 `Conversation[]`, de la más reciente a la más antigua | FR-020, FR-033 |
| `GET /conversations/{id}/messages` | participante | `?before={messageId}&limit=50` | 200 `Message[]` · 404 si no participa | FR-033, FR-034 |
| `POST /conversations/{id}/messages` | participante | `{ body }` | 201 `Message`; además emite el evento WebSocket `message.new` · 409 `CONVERSATION_READ_ONLY` | FR-032, FR-035 |
| `POST /conversations/{id}/read` | participante | | 204; además emite `unread.updated` | FR-036 |
| `GET /me/unread-count` | 🔑 | | 200 `{ conversationsWithUnread }` | FR-036 |

```ts
Conversation { id, listing: ListingCard & {status}, counterpart: PublicUser,
               lastMessage?: Message, unread: boolean, readOnly: boolean }
Message      { id, conversationId, senderId, body, createdAt }
```

El canal de tiempo real está en [websocket.md](websocket.md).

## Calificaciones

| Método y ruta | Acceso | Cuerpo | Respuesta | FR |
|---------------|--------|--------|-----------|----|
| `GET /me/pending-ratings` | 🔑 | | 200 `[{ listing: ListingCard, counterpart: PublicUser }]` | FR-038 |
| `POST /listings/{id}/ratings` | comprador o vendedor de una publicación `sold` | `{ stars: 1..5, comment? }` | 201 · 409 `ALREADY_RATED` · 403 `NOT_A_PARTICIPANT` | FR-037 |

## Promociones

| Método y ruta | Acceso | Cuerpo | Respuesta | FR |
|---------------|--------|--------|-----------|----|
| `POST /listings/{id}/promotion-requests` | dueño, con la publicación `active` | | 201 `{ id, status:"pending", priceCents, paymentInstructions }` · 409 `PROMOTION_ALREADY_PENDING` | FR-040, FR-042 |
| `POST /shop/promotions` | 🏪 | multipart: `title, description, keywords (separadas por comas), months (1-12), image` | 201 `{ id, status:"pending", totalCents, paymentInstructions }` | FR-041, FR-042 |
| `GET /me/promotions` | 🔑 | | 200 `[{ id, type:"listing"|"shop", title, status, derivedStatus:"pending"|"active"|"expired"|"rejected", endsAt? }]` | FR-040, FR-041 |

## Reportes

| Método y ruta | Acceso | Cuerpo | Respuesta | FR |
|---------------|--------|--------|-----------|----|
| `POST /reports` | 🔑 | `{ targetType:"listing"|"user", targetId, reason }` | 201 | FR-048 |

---

## Administración (🛡️, prefijo `/admin`)

| Método y ruta | Cuerpo / parámetros | Respuesta | FR |
|---------------|---------------------|-----------|----|
| `GET /admin/zones` | | `Zone[]` con `userCount` | FR-045 |
| `POST /admin/zones` | `{ name }` | 201 `Zone` | FR-045 |
| `PATCH /admin/zones/{id}` | `{ name?, active? }` | 200 `Zone` | FR-045 |
| `PUT /admin/zones/{id}/neighbors` | `{ neighborIds: number[] }` (se guardan de forma recíproca) | 200 `Zone` | FR-045 |
| `DELETE /admin/zones/{id}` | | 204 · 409 `ZONE_HAS_USERS` | FR-045 |
| `GET /admin/users` | `?q=&role=&status=&page=` | `AdminUserRow[]` | FR-046 |
| `GET /admin/users/{id}` | | Ficha completa: perfil con teléfono, `unlockStatus`, avales dados y recibidos, publicaciones (todos los estados), compras, ventas, calificaciones y promociones | FR-046 |
| `GET /admin/users/{id}/conversations` | | `Conversation[]` | FR-046 |
| `GET /admin/conversations/{id}/messages` | | `Message[]` | FR-033 |
| `POST /admin/users/{id}/unlock` | `{ action: "grant"|"revoke"|"reset" }` | 200 | FR-012 |
| `POST /admin/users/{id}/suspend` · `/reactivate` | | 200 | FR-049 |
| `POST /admin/shops/{id}/approve` · `/reject` | | 200 | FR-047 |
| `POST /admin/listings/{id}/hide` · `/unhide` | | 200 | FR-049 |
| `GET /admin/reports` | `?status=open|resolved` | `Report[]` con enlace a lo reportado | FR-048 |
| `POST /admin/reports/{id}/resolve` | `{ resolution: "confirmed_fraud"|"confirmed_other"|"dismissed" }` | 200 | FR-049, SC-010 |
| `GET /admin/promotions` | `?type=listing|shop&status=pending|active|expired|rejected` | Lista | FR-051 |
| `POST /admin/promotions/{type}/{id}/activate` · `/reject` | | 200 (`activatedAt`, `endsAt`) | FR-042, FR-051 |
| `GET /admin/settings` · `PUT /admin/settings` | `{ minEndorsements, listingPromoPriceCents, shopPromoMonthlyPriceCents, paymentInstructions }` | 200 | FR-050 |
| `GET /admin/metrics` | `?from=&to=` | `{ soldCount, soldWithRatingCount, ratedSalesWithConfirmedFraud, ratedSalesFraudPct, confirmedFraudReports }` | SC-009, SC-010 |

---

## Archivos estáticos

| Ruta | Descripción |
|------|-------------|
| `GET /uploads/{uuid}.jpg` · `GET /uploads/{uuid}_thumb.jpg` | Fotos ya procesadas (sin EXIF). Se sirven con `Cache-Control: public, max-age=31536000, immutable` |
| `GET /*` | Frontend embebido. Cualquier ruta desconocida que no empiece con `/api`, `/ws` o `/uploads` devuelve `index.html` (enrutamiento de la SPA) |
| `GET /healthz` | 200 `{ db:"ok", cache:"ok"|"degraded" }`, para el PaaS o un monitor |
