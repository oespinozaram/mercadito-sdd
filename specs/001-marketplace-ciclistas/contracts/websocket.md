# Contrato de tiempo real: `/ws`

**Propósito**: avisar en menos de 3 s (SC-004) de los mensajes nuevos y de los cambios en el contador de no leídos (FR-032, FR-036).

**Principio**: el socket **solo notifica, en un sentido**: va del servidor al cliente. Los mensajes se envían por REST (`POST /api/v1/conversations/{id}/messages`). La fuente de verdad es siempre la API REST y PostgreSQL.

## Conexión

- URL: `wss://{dominio}/ws` (en desarrollo, `ws://`).
- Autenticación: la cookie `mb_session` que el navegador ya envía. Sin una sesión válida, el servidor responde 401 y no abre el socket.
- El servidor verifica `Origin`: solo acepta el dominio propio.
- Keepalive: el servidor envía un ping cada 25 s. Si no recibe el pong en 10 s, cierra la conexión.
- Varias pestañas pueden estar conectadas a la vez; todas reciben los eventos del usuario.
- Al suspender una cuenta, el servidor cierra sus sockets con el código `4001` ("cuenta suspendida").

## Reconexión (cliente)

- El cliente espera 1 s, 2 s, 4 s y así sucesivamente, hasta un máximo de 30 s.
- Al reconectar, vuelve a pedir `GET /me/unread-count` y la conversación abierta, para recuperar lo que se haya perdido.

## Eventos del servidor al cliente

Todos tienen la forma `{ "type": string, "data": object }`.

### `message.new`

Se envía al **otro participante** de la conversación (a todas sus pestañas) y también a las demás pestañas de quien envió el mensaje.

```json
{ "type": "message.new",
  "data": { "message": { "id": "…", "conversationId": "…", "senderId": "…", "body": "¿Sigue disponible?", "createdAt": "2026-11-26T18:02:11Z" },
            "listingId": "…" } }
```

### `unread.updated`

Se envía al usuario cuyo contador cambió: porque le llegó un mensaje, o porque marcó una conversación como leída desde otra pestaña.

```json
{ "type": "unread.updated", "data": { "conversationsWithUnread": 3 } }
```

### `conversation.readonly`

Se envía a los participantes cuando la publicación pasa a `sold` o `closed`, para que la UI deshabilite el campo de mensaje (FR-035).

```json
{ "type": "conversation.readonly", "data": { "conversationId": "…", "listingStatus": "sold" } }
```

## Eventos del cliente al servidor

No hay. Lo que el cliente envíe por el socket se ignora, excepto los pong del keepalive.

## Garantías y límites

- La entrega es al menos una vez **solo si hay conexión**. Un usuario desconectado no recibe eventos, pero verá los mensajes como no leídos al volver, porque se calculan desde PostgreSQL.
- El hub vive en memoria y hay una sola instancia de la app (ver [research.md §8](../research.md)).
- El WebSocket nunca incluye datos privados de terceros, como el teléfono o el correo.
