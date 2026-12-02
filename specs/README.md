# Estado del producto: Mercadito Biker

**Última actualización**: 2026-12-01

Cada carpeta de `specs/` es una feature con su spec, plan, tareas y validación. Las reglas que
aplican a todas están en [.specify/memory/constitution.md](../.specify/memory/constitution.md).

## Features

| # | Feature | Estado | Qué falta |
|---|---------|--------|-----------|
| [001](001-marketplace-ciclistas/spec.md) | Marketplace local de confianza para ciclistas | ✅ **Publicada.** Foto de la versión publicada en el commit `6de8f94` (2026-11-27) | — |
| [002](002-gmail-rate-limiting/spec.md) | Envío de correo con Gmail y límite de peticiones | 🟡 **Implementada, sin publicar.** 47 de 48 tareas, todas las pruebas pasan. Commit `a066558` | Validación manual con una cuenta de Gmail real (T048, ver [validation.md](002-gmail-rate-limiting/checklists/validation.md)) y publicación |
| [003](003-account-verification/spec.md) | Verificación de la cuenta al registrarse | 🟡 **Implementada, sin publicar.** Depende de la 002. Aún sin commit | Validación manual (ver [validation.md](003-account-verification/checklists/validation.md)), commit y publicación |

## Qué hace hoy el producto

**Publicado (001):**
- Registro de ciclistas, mecánicos y tiendas, con zonas.
- Publicación y búsqueda de piezas por zona, con precios en MXN.
- Chat en tiempo real entre comprador y vendedor.
- Estados de la publicación: apartada, vendida y cerrada.
- Avales entre personas para desbloquear la publicación.
- Calificaciones después de cada venta.
- Promociones de publicaciones y de tiendas.
- Reportes y panel de administración.
- Recuperación de contraseña por correo.

**Por publicar (002):**
- El correo de recuperación se envía por Gmail con solo dos datos de configuración.
- La API limita las peticiones, en preparación para un futuro cliente móvil.
- Las acciones sensibles (inicio de sesión, recuperación y registro) tienen límites propios.
- La IP de cada visitante ya no se puede falsificar.

**Por publicar (003):**
- El registro pide confirmar la contraseña y verificar el correo con un enlace de 24 horas.
- Sin verificar solo se ve el listado y el detalle. Buscar y filtrar exige cuenta verificada, también
  para el visitante sin sesión.
- Reenvíos limitados y un tope diario de correos de verificación, para cuidar la cuota de Gmail.
- Las cuentas que ya existían quedan verificadas.

## Fuera de alcance por ahora

Cliente móvil nativo, pagos en línea, envíos, notificaciones por correo (salvo la recuperación de
contraseña y la verificación de la cuenta), otros idiomas y monedas, y un panel para ver o ajustar los límites.

## Pendientes conocidos

- Antes de publicar la 003: confirmar la cuota diaria de la cuenta de Gmail y ajustar
  `RATE_LIMIT_VERIFY_EMAILS_PER_DAY` si no es de unos 500 correos.
- Para publicar la 002 hay que cambiar en `deploy/.env` las variables `SMTP_*` por `GMAIL_ADDRESS`
  y `GMAIL_APP_PASSWORD`. Pasos en [deploy/README.md](../deploy/README.md#correo-con-gmail).
- En un VPS con Caddy hay que configurar `TRUSTED_PROXIES` y `APP_BIND=127.0.0.1` (mismo README).
- Deuda técnica: 44 archivos del frontend sin formato de Prettier, que ya estaban así en la 001.
  `golangci-lint` no se ha ejecutado en esta máquina.
