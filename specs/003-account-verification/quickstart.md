# Quickstart: validar la verificación de la cuenta

**Feature**: [spec.md](spec.md) · Contrato: [contracts/api.md](contracts/api.md) ·
Datos: [data-model.md](data-model.md)

Para levantar la app: [001/quickstart.md](../001-marketplace-ciclistas/quickstart.md).

## Requisitos previos

1. La prueba pendiente de Gmail de la 002 (T048), terminada.
2. `deploy/.env` con `GMAIL_ADDRESS` y `GMAIL_APP_PASSWORD`.
3. Un correo real que puedas revisar. Con Gmail, `tucuenta+prueba1@gmail.com`,
   `tucuenta+prueba2@gmail.com`, etc. llegan a la misma bandeja y cuentan como cuentas distintas.
4. Zonas Tepic y Xalisco (vecinas) y una tercera no vecina, con publicaciones activas en las tres.
5. Para poder crear muchas cuentas: `RATE_LIMIT_REGISTER_PER_HOUR=100`, solo en el entorno de prueba
   (el valor normal es 20 por hora y red).
6. **Antes de actualizar**, para la Historia 5: un ciclista, un mecánico y una tienda en revisión.

## Pruebas automáticas

```bash
cd backend && go test ./...         # requiere Docker
cd frontend && npm test             # ejecutar desde C:\… con mayúscula
cd frontend && npx playwright test  # ver el aviso
```

> **Aviso**: corre los e2e **solo** en el entorno aislado de
> [research.md §13](research.md#13-verificar-cuentas-en-e2e) (`COMPOSE_PROJECT_NAME=mb-e2e`, puerto
> 18080, Gmail vacío). Registran correos `@e2e.mx`; con Gmail configurado se enviarían correos reales
> a un dominio ajeno, y sin el proyecto se tocaría tu base real.

**Resultado esperado**: todo pasa. Los únicos cambios en pruebas anteriores son los de
[research.md §12](research.md#12-pruebas-de-specs-anteriores).

## Historia 1: verificar el correo

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Regístrate como ciclista con un correo real, con cronómetro. | Pantalla "Revisa tu correo" con tu dirección. Aviso fijo arriba. | Esc. 1, SC-001 |
| 2 | Revisa tu bandeja. Repite el registro hasta completar 10 cuentas con direcciones `+pruebaN`. | Los 10 correos llegan en menos de 2 min cada uno, en español, de "Mercadito Biker". | Esc. 2, SC-002 |
| 3 | Abre el enlace en el teléfono, sin sesión, y **no** pulses nada. Recarga en la computadora. | Sigue sin verificar. | FR-008 |
| 4 | En el teléfono pulsa "Verificar mi correo". Recarga en la computadora y busca. | Confirmación. La computadora ya busca, sin volver a entrar. Menos de 5 min en total. | Esc. 3 y 4, SC-001, SC-007 |
| 5 | Vuelve a abrir el enlace y pulsa el botón. | "Tu correo ya estaba verificado". | Esc. 5 |
| 6 | Abre `/verificar?token=inventado` y pulsa el botón. | "Este enlace de verificación ya no sirve…" y cómo pedir otro. | Esc. 6 |
| 7 | Registra una tienda. | Pide confirmar la contraseña y verificar el correo, igual. | SC-010 |

El vencimiento a las 24 horas se comprueba con las pruebas automáticas (reloj simulado).

## Historia 2: uso limitado

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Con una cuenta sin verificar de Tepic, abre Explorar. | Publicaciones de Tepic y Xalisco, con páginas. Sin buscador ni filtro. | Esc. 1 y 2, SC-005 |
| 2 | Abre una publicación. | Se ve el detalle. El botón de chat te pide verificar. | Esc. 4 |
| 3 | Abre `/?q=cadena` y `/?zones=1`. | Aviso de verificación; sin resultados. | Esc. 3, SC-005 |
| 4 | Abre el perfil del vendedor, Publicar, Mensajes y Mi cuenta; reporta la publicación. | Siempre el aviso, con opción de reenviar. | Esc. 4 |
| 5 | Como administrador, desbloquea la cuenta. Intenta publicar; verifica y vuelve a intentar. | Primero no; después sí. | Esc. 5 |
| 6 | Cierra sesión y vuelve a entrar sin haber verificado. | Entra con el mismo uso limitado. | Esc. 6 |
| 7 | Sin sesión, abre Explorar, una publicación y `/?q=cadena`. | Listado de las tres zonas; detalle; invitación a entrar, sin resultados. | Esc. 7 y 8, SC-005 |
| 8 | Con `APP_ENV=development` y Gmail **vacío** (en producción la app no arranca así), crea 10 cuentas `pruebaN@ejemplo.invalid`. Con cada una, y después de cerrar su sesión, intenta buscar, filtrar, chatear y publicar. | Ninguna puede, ni con su sesión ni sin ella. | SC-003 |
| 9 | Tienda aprobada sin verificar: intenta promocionarte. Verifica. Con otra, verifica sin aprobar. | Primero pide verificar; después sí. La otra ve "En revisión". | Esc. 9 y 10 |

## Historia 3: confirmar contraseña

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Contraseñas distintas, 10 intentos. | Los 10: "Las contraseñas no coinciden." junto al campo; lo demás se conserva; no llega correo. | Esc. 1, SC-004 |
| 2 | Confirmación vacía. | El mismo error. | Esc. 3 |
| 3 | Iguales, de 5 caracteres. | El error de longitud de siempre. | Esc. 4 |
| 4 | Corrige con el mismo correo. | Se crea la cuenta. | Esc. 2, SC-004 |

## Historia 4: reenviar

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Pulsa "Reenviar correo" 4 veces. | 3 confirmaciones y 3 correos; la cuarta muestra cuánto esperar. | Esc. 1 y 2, SC-006 |
| 2 | Usa el enlace del primer correo y después el del último. | El primero no sirve; el último sí. | Esc. 1, SC-006 |
| 3 | Ya verificada, navega. | Sin aviso ni reenvío. | Esc. 3 |
| 4 | Con `RATE_LIMIT_VERIFY_IP_PER_HOUR=2` y tres cuentas, pide un reenvío con cada una. | La tercera ve cuánto esperar. | Esc. 4 |
| 5 | En un entorno de prueba **recién creado** (sin registros previos, que ya habrían gastado el tope), con `RATE_LIMIT_VERIFY_EMAILS_PER_DAY=2`. Registra 3 cuentas tuyas, pide el reenvío con la tercera y recupera la contraseña de la primera. | Llegan 2 correos de verificación. La tercera se crea y su reenvío muestra la espera en horas. El de recuperación sí llega. | Esc. 5, SC-011 |

## Historia 5: cuentas anteriores

| # | Pasos | Resultado esperado | Valida |
|---|-------|--------------------|--------|
| 1 | Actualiza la app y entra con el ciclista y el mecánico. | Sin aviso; buscan y conservan todo. | Esc. 1, SC-009 |
| 2 | Aprueba la tienda que estaba en revisión. | Queda activa sin verificar. | Esc. 2, SC-009 |

## Regresión

Recorre con una cuenta verificada: buscar, publicar, chatear, avalar, calificar, promocionar,
recuperar la contraseña y administrar. Todo igual que antes (SC-008). Prueba también el administrador:
no ve el aviso (FR-017).
