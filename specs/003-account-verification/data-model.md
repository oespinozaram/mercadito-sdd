# Data Model: Verificación de la cuenta al registrarse

**Feature**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

Migración nueva: `backend/migrations/0006_email_verification.sql`.

---

## 1. Usuario (`users`, existente)

| Campo nuevo | Tipo | Reglas |
|-------------|------|--------|
| `email_verified_at` | `timestamptz NULL` | `NULL` = sin verificar. Sin valor por defecto: toda cuenta nueva nace sin verificar (FR-005). |

- **Uso completo** = `role = 'admin' OR email_verified_at IS NOT NULL` (FR-017). Se calcula en
  `Sessions.Lookup` (`Principal.EmailVerified`) y en `users.Me` (`emailVerified`).
- La migración pone `now()` a todas las filas existentes (FR-020). No toca `status`,
  `unlock_status` ni ninguna otra columna.
- No aparece en `PublicUser` ni en las vistas del administrador (FR-021).

## 2. Enlace de verificación (`email_verifications`, nueva)

| Campo | Tipo | Reglas |
|-------|------|--------|
| `user_id` | `uuid` PK, FK a `users` `ON DELETE CASCADE` | Una fila por usuario: un enlace nuevo reemplaza al anterior (FR-007). |
| `token_hash` | `bytea NOT NULL UNIQUE` | SHA-256. El token no se guarda. |
| `expires_at` | `timestamptz NOT NULL` | Emisión + 24 h. |
| `created_at`, `updated_at` | `timestamptz NOT NULL` | `updated_at` cambia con cada reenvío. |

`Down`: elimina la tabla y la columna.

## 3. Estados

```text
registro ──► sin verificar ──(enlace vigente + botón)──► verificada   (no hay regreso)
                  │  ▲
                  └──┘ reenviar: enlace nuevo, el anterior deja de servir
```

Es independiente de los demás estados. Para cada acción se exigen **todas** las condiciones:

| Acción | Correo verificado | Además |
|--------|:---:|--------|
| Buscar, filtrar, editar perfil, avalar, calificar, reportar | Sí | Lo de hoy |
| Publicar | Sí | Desbloqueado |
| Chatear y promocionar como tienda | Sí | Tienda aprobada |
| Listado (zona + vecinas) y detalle | No | — |
| Ver quién soy, cerrar sesión, reenviar | No | Sesión |

Restablecer la contraseña y suspender o reactivar una cuenta no cambian `email_verified_at`.

## 4. Resultado de usar un enlace

| Situación | Resultado |
|-----------|-----------|
| No existe, o fue sustituido | `VERIFICATION_LINK_INVALID` |
| La cuenta ya está verificada (aunque el enlace haya vencido) | `alreadyVerified: true`, sin cambios |
| `expires_at <= now` | `VERIFICATION_LINK_INVALID` |
| Vigente | `email_verified_at = now`, `alreadyVerified: false` |

La fila se lee con `FOR UPDATE` dentro de una transacción: dos clics simultáneos dan un "verificado"
y un "ya estaba verificado".

## 5. Datos de registro

| Campo | Reglas |
|-------|--------|
| `RiderInput.passwordConfirm` y `ShopInput.passwordConfirm` | Obligatorio e idéntico a `password`, sin recortar espacios. Si no, `fields.passwordConfirm = "Las contraseñas no coinciden."` Se valida después de la longitud. No se guarda. |

Uso del dato (Principio V): solo comparar.

## 6. Configuración y contador

| Elemento | Valor |
|----------|-------|
| `VerifyLimits.EmailPerHour` | `RATE_LIMIT_VERIFY_EMAIL_PER_HOUR`, entero mayor a 0, por defecto 3. |
| `VerifyLimits.IPPerHour` | `RATE_LIMIT_VERIFY_IP_PER_HOUR`, entero mayor a 0, por defecto 20. |
| `VerifyLimits.EmailsPerDay` | `RATE_LIMIT_VERIFY_EMAILS_PER_DAY`, entero mayor a 0, por defecto 150. |
| `rl:verify:{userID}` (Redis) | Reenvíos de la cuenta; ventana de 1 h. |
| `rl:verify-ip:{ip}` (Redis) | Reenvíos de la red que pasaron el límite de la cuenta; ventana de 1 h. |
| `rl:verify-day` (Redis) | Correos de verificación de toda la app (registros y reenvíos); ventana de 24 h. |

`VerifyLimits` es una estructura aparte de `RateLimits`, en `Config.VerifyLimits`, con su propio
`WithDefaults()` que usa `app.New` ([research.md §7](research.md#7-límite-de-reenvíos)). Los
contadores solo guardan conteos; sin Redis dejan pasar, como los demás.
