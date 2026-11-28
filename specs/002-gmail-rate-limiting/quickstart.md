# Quickstart: validar el correo con Gmail y los límites de peticiones

**Feature**: [spec.md](spec.md) · Contratos: [rate-limits.md](contracts/rate-limits.md),
[configuration.md](contracts/configuration.md)

Para levantar la app se usa la guía de la spec 001
([001/quickstart.md](../001-marketplace-ciclistas/quickstart.md)). Aquí solo se describe lo que
cambia y cómo comprobarlo **usando la app** (Principio IV).

## Requisitos previos

1. Una cuenta de Gmail del proyecto con **verificación en dos pasos** activada.
2. Una **contraseña de aplicación** generada en <https://myaccount.google.com/apppasswords>, con el
   nombre "Mercadito Biker". Google la muestra una sola vez, con 16 letras.
3. En `deploy/.env`: `GMAIL_ADDRESS=…` y `GMAIL_APP_PASSWORD=…`. Hay que borrar las líneas `SMTP_*`
   antiguas.
4. Un usuario registrado cuyo correo puedas revisar.

## Pruebas automáticas (no regresión)

```bash
cd backend && go test ./...        # unitarias + integración (requiere Docker)
cd frontend && npm test            # Vitest
cd frontend && npx playwright test # e2e de la spec 001, sin cambios
```

**Resultado esperado**: todas pasan, incluidas las pruebas de la spec 001 (FR-021, SC-007).

## Historia 1: correo con Gmail

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Arranca la app con solo `GMAIL_ADDRESS` y `GMAIL_APP_PASSWORD` como datos de correo. | Arranca sin errores. | SC-001, FR-001/002 |
| 2 | En la app: "¿Olvidaste tu contraseña?" y escribe el correo del usuario. | Mensaje de confirmación. En menos de 2 min llega un correo en español de "Mercadito Biker", desde la cuenta de Gmail. | SC-002, FR-003/004 |
| 3 | Abre el enlace del correo, define una nueva contraseña y entra con ella. | Entra con la nueva y la anterior ya no sirve. | Esc. 2 |
| 4 | Cambia `GMAIL_APP_PASSWORD` por un valor incorrecto, reinicia y repite el paso 2. Después pon la correcta, reinicia y repite el paso 2. | Con la incorrecta: el mismo mensaje de confirmación, el resto de la app funciona y el correo no llega. Con la correcta: el correo sí llega. | SC-008 |
| 5 | Con `APP_ENV=production`, borra `GMAIL_APP_PASSWORD` y arranca. | La app no abre en el navegador. | FR-006 |
| 6 | Con `APP_ENV=development` y ambas variables vacías, repite el paso 2. | No llega correo, y el flujo sigue funcionando con el enlace del registro (ver la comprobación técnica). | FR-007 |

**Comprobación técnica opcional de la Historia 1** (para quien opera la app; no forma parte de los
criterios de éxito, Principio IV). Con `docker compose -f deploy/docker-compose.yml logs app`:

- **Paso 4**: aparece "Gmail rechazó las credenciales…" y **nunca** la contraseña (FR-005).
- **Paso 5**: aparece "falta la variable GMAIL_APP_PASSWORD…" (FR-006).
- **Paso 6**: aparecen el asunto y el cuerpo con el enlace. Con `APP_ENV=staging`, solo el asunto
  (FR-007).
- **Al arrancar**: aparece "correo modo=gmail" o "modo=registro". Si quedan variables `SMTP_*` en
  el `.env`, aparece el aviso de que ya no se usan (FR-022).

## Historia 2: acciones sensibles

Pasos 1 a 3 con los valores por defecto, desde el mismo navegador:

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Intenta entrar con el correo de Ana y una contraseña incorrecta 11 veces. Luego, desde el mismo navegador, entra con el correo y la contraseña correctos de Beto. | En el intento 11: "Demasiados intentos. Podrás intentarlo de nuevo en …" Beto entra sin problema. | Esc. 1, FR-010, SC-003 |
| 2 | Solicita restablecer la contraseña del mismo correo 6 veces seguidas. | Las 6 veces ves el mensaje de confirmación normal, pero llegan como máximo 3 correos. | Esc. 3, SC-003, FR-011, FR-020 |
| 3 | Desde otra red o dispositivo, solicita restablecer el mismo correo. | Mensaje de confirmación normal, pero no llega un 4º correo en esa hora. | Esc. 3, FR-020 |

Pasos 4 a 6: pasar 20 solicitudes a mano es lento. Para eso, en un entorno de pruebas pon
`RATE_LIMIT_FORGOT_PER_HOUR=3` y `RATE_LIMIT_REGISTER_PER_HOUR=3`, y reinicia (igual que SC-005).

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 4 | Solicita restablecer la contraseña 4 veces, cada una con un correo distinto. | La 4ª: "Demasiados intentos. Podrás intentarlo de nuevo en …" | Esc. 2, FR-011 |
| 5 | Crea 4 cuentas seguidas desde el mismo navegador. | La 4ª se rechaza con el mismo aviso. Lo que escribiste en el formulario sigue ahí. | Esc. 4, FR-012, FR-017 |
| 6 | Espera el tiempo indicado y repite la acción. | Funciona normal. | Esc. 5 |

## Historia 3: límite general

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Con los valores por defecto, usa la app a mano durante 30 min: buscar, abrir publicaciones, chatear y publicar. | Nunca aparece el aviso de espera. | SC-004 |
| 2 | En un entorno de pruebas, pon `RATE_LIMIT_USER_PER_MIN=20` y `RATE_LIMIT_ANON_PER_MIN=20`, y reinicia. Navega rápido entre búsquedas y publicaciones. | Aparece "Estás haciendo demasiadas acciones muy rápido…" con "Podrás continuar en N segundos." Aparece **un solo** aviso y la pantalla no se rompe. | SC-005, FR-015/017 |
| 3 | En el mismo entorno, empieza a escribir un mensaje de chat y provoca el aviso. | El texto escrito sigue en el campo. Al terminar la cuenta regresiva, se envía normal. | FR-017 |
| 4 | Mientras el usuario A está limitado, el usuario B usa la app desde otro dispositivo. | B no ve el aviso. | SC-006 |
| 5 | El usuario A entra en dos dispositivos y navega rápido en ambos. | El aviso aparece tras ~20 peticiones **sumadas** entre los dos. | Esc. 4 |

**Comprobación técnica opcional** (para quien desarrolle, no forma parte de los criterios):

```bash
curl -si http://localhost:8080/api/v1/zones | grep -i ratelimit
# RateLimit-Limit: 300 · RateLimit-Remaining: 299 · RateLimit-Reset: 60
curl -si http://localhost:8080/api/v1/no-existe | grep -ci ratelimit   # 3: también cuenta (FR-013)
curl -si http://localhost:8080/healthz | grep -ci ratelimit            # 0: no cuenta (FR-019)
```

## Despliegue en VPS (IP real, FR-018)

1. En `deploy/.env`: `TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` y `APP_BIND=127.0.0.1`.
2. `docker compose -f deploy/docker-compose.yml --profile vps up -d --build`.
3. Desde la red Wi-Fi, agota el límite de login con el correo de Ana (11 intentos fallidos).
   Después, desde datos móviles, entra como Ana con la contraseña correcta.
   **Esperado**: desde datos móviles entra. El límite no se comparte a través de Caddy.
4. Desde fuera del servidor, `http://IP-del-servidor:8080` **no responde**. Solo responde
   `https://tudominio.mx`.
