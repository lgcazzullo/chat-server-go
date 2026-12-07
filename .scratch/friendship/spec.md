# Spec: Amistad (Solicitudes de amistad, Amistades y Unfriend)

Status: needs-triage

## Problem Statement

Un Usuario registrado todavía no tiene manera de indicar con quién quiere conversar. La regla central del producto es que sólo conversan Usuarios que son amigos entre sí, así que falta la relación que habilita una Conversación. Esa relación tiene que nacer del consentimiento de ambos: nadie puede escribirle a otro sin que el otro lo haya aceptado. Rechazar no debe exponer a quien rechaza ni invitar a que el otro insista, y desarmar la relación tiene que ser simple.

## Solution

Una API HTTP de Amistad para Usuarios con Sesión que permite:

- enviarle una Solicitud de amistad a otro Usuario verificado, identificado por su ID (obtenido antes con `GET /users/:username`);
- aceptar, rechazar o cancelar Solicitudes;
- listar los amigos, las Solicitudes recibidas y las enviadas;
- terminar una Amistad (Unfriend).

Si los dos Usuarios se solicitan mutuamente, la Amistad se forma sola (Solicitud cruzada). El rechazo es silencioso. Hay límites contra el envío masivo y contra insistirle a una misma persona. Las reglas de fondo están en el ADR-0006, con sus precisiones.

## User Stories

### Enviar
1. Como Usuario, quiero enviarle una Solicitud de amistad a otro Usuario por su ID, para que podamos llegar a conversar.
2. Como Usuario, quiero que solicitarle a un ID inexistente o a un Usuario sin verificar responda `404 not_found` en los dos casos, porque ninguno de los dos puede ser mi amigo.
3. Como Usuario, quiero que solicitarme a mí mismo responda `validation_error`.
4. Como Usuario, quiero que solicitarle a alguien que ya es mi amigo responda `409 already_friends`.
5. Como Usuario que reenvía una Solicitud que ya tiene abierta, quiero recibir la misma Solicitud, como pendiente, sin que se cree otra, para que un reintento del cliente no me perjudique.
6. Como Usuario, quiero que, si el otro ya me había solicitado, mi Solicitud forme la Amistad al instante (Solicitud cruzada).
7. Como Usuario que rechazó a alguien y cambió de opinión, quiero que solicitarle forme la Amistad, porque su Solicitud rechazada cuenta como cruzada.
8. Como Usuario, quiero que una Solicitud sea sólo el pedido, sin texto, para que nadie pueda usarla para escribirme sin mi consentimiento.

### Responder
9. Como destinatario, quiero aceptar una Solicitud pendiente, para que se forme la Amistad.
10. Como destinatario, quiero rechazar una Solicitud sin que quien la envió se entere (Rechazo silencioso).
11. Como destinatario, quiero que una Solicitud que rechacé deje de aparecer en mis recibidas.
12. Como destinatario, quiero que aceptar o rechazar una Solicitud que ya no está pendiente para mí (cancelada, rechazada o aceptada) responda `404 not_found`.
13. Como Usuario, quiero que actuar sobre una Solicitud ajena, o sobre una que no existe, responda `404 not_found`, para no revelar nada.

### Cancelar
14. Como remitente, quiero cancelar una Solicitud mientras la vea pendiente, aunque en realidad haya sido rechazada.
15. Como remitente que canceló, quiero poder volver a solicitarle a esa persona.

### Listar
16. Como Usuario, quiero listar a mis amigos con `{id, username}` y la fecha desde la que somos amigos.
17. Como Usuario, quiero listar las Solicitudes que recibí y siguen pendientes, con `{id, username}` de quien las envió.
18. Como Usuario, quiero listar las Solicitudes que envié, todas como pendientes (también las rechazadas), con `{id, username}` del destinatario.
19. Como Usuario, quiero que las tres listas estén paginadas por cursor, de más reciente a más antigua.

### Unfriend
20. Como Usuario, quiero terminar una Amistad sin que la otra parte reciba un aviso.
21. Como Usuario, quiero poder volver a solicitarle amistad a alguien después de un Unfriend. Si la Amistad se vuelve a formar, su "amigos desde" es la fecha nueva.
22. Como Usuario, quiero que hacer Unfriend con alguien que no es mi amigo responda `404 not_found`.

### Anti-spam
23. Como Usuario, quiero que nadie pueda tener más de 100 Solicitudes salientes abiertas (las rechazadas cuentan). La que supera el tope responde `409 too_many_pending_requests`.
24. Como Usuario, quiero que nadie pueda crear más de 20 Solicitudes por hora (configurable). La que supera el límite responde `429 rate_limited` con `Retry-After`.
25. Como Usuario, quiero que nadie pueda solicitarme más de 3 veces en 24 h (configurable), para que cancelar y reenviar no sirva para insistir.
26. Como Usuario, quiero que los reenvíos idempotentes y las Solicitudes cruzadas no cuenten para los límites 24 y 25.

### Concurrencia
27. Como Usuario, quiero que, si los dos nos solicitamos al mismo tiempo, el resultado sea una sola Amistad y nunca dos Solicitudes cruzadas pendientes.
28. Como Usuario, quiero que, si acepto una Solicitud al mismo tiempo que el remitente la cancela, gane una sola de las dos operaciones y la otra responda `404`.

## Implementation Decisions

Respeta los ADR-0001, 0006, 0011 y 0012.

### Módulos

**Feature `friendship`** (`internal/friendship/{domain,app,adapters}`). No importa `identity`.

- `domain` concentra:
  - la Solicitud de amistad, con estado `pending` o `rejected`. Aceptar y cancelar no son estados que se guarden, porque cierran la Solicitud;
  - la Amistad, identificada por el par canónico `(user_a < user_b)`;
  - las reglas de transición: quién puede aceptar, rechazar o cancelar, y la Solicitud cruzada;
  - errores tipados.
- `app` expone los casos de uso `SendRequest`, `AcceptRequest`, `RejectRequest`, `CancelRequest`, `ListIncoming`, `ListOutgoing`, `ListFriends` y `Unfriend`. Declara los puertos que consume:
  - `FriendshipRepository`, que agrupa Solicitudes y Amistades y permite operar sobre un par dentro de una transacción serializada;
  - `UserDirectory`, con `IsVerifiedUser(id)` y `PublicProfiles(ids)`;
  - `RateLimiter`, con la semántica `Allow`/`Refund` que ya usa Identidad;
  - `Clock` e `IDGenerator`, que vienen de `shared`.
- `adapters/http`: handlers con el mismo middleware Bearer y el mismo formato de error que Identidad.
- `adapters/pg`: sqlc, migración propia.

**Identidad** suma un caso de uso que devuelve los perfiles públicos de un lote de IDs, y otro (o el mismo) que dice si un ID es de un Usuario verificado. **`bootstrap`** los adapta a `friendship/app.UserDirectory`.

**Rate limiting.** La implementación in-memory actual se reutiliza; `friendship/app` sólo declara su propio puerto. Las claves son `user:<id>` y `pair:<from>:<to>`. Se llama a `Allow` antes de crear la Solicitud y a `Refund` si el envío termina siendo un reenvío idempotente, una Solicitud cruzada o un error. Config: `RATE_LIMIT_FRIEND_REQUESTS` (default `20/1h`) y `RATE_LIMIT_FRIEND_REQUESTS_PER_PAIR` (default `3/24h`), en el mismo formato `<attempts>/<window>`.

### Modelo de datos (conceptual)

- **friend_requests**: guarda sólo las Solicitudes abiertas.
  - `id` (UUIDv7)
  - `sender_id`
  - `recipient_id`
  - `status` (`pending` | `rejected`)
  - `created_at`
  - Un índice UNIQUE sobre `(least(sender_id, recipient_id), greatest(sender_id, recipient_id))` garantiza a lo sumo una Solicitud abierta por par.
  - Aceptar y cancelar borran la fila.
- **friendships**:
  - `user_a`, `user_b`, con `user_a < user_b` y PK sobre el par
  - `created_at` ("amigos desde")
  - Unfriend borra la fila.
- No hay FK a `users` desde otra feature. Las features se referencian sólo por ID (ADR-0001). La existencia del Usuario se valida por `UserDirectory`.
- Toda escritura sobre un par toma primero un lock transaccional por par canónico, por ejemplo `pg_advisory_xact_lock` sobre un hash del par. Así quedan serializadas las Solicitudes cruzadas simultáneas y la carrera entre aceptar y cancelar.

### Contrato HTTP (JSON, todo con Bearer)

| Método y ruta | Body | Éxito |
|---|---|---|
| POST `/friend-requests` | `user_id` | 201 `{request}` si la crea · 200 `{request}` si ya existía (siempre `pending`) · 200 `{friendship}` si fue cruzada |
| GET `/friend-requests/incoming?cursor=` | — | 200 `{items:[{id, from:{id,username}, created_at}], next_cursor}` |
| GET `/friend-requests/outgoing?cursor=` | — | 200 `{items:[{id, to:{id,username}, status:"pending", created_at}], next_cursor}` |
| POST `/friend-requests/:id/accept` | — | 200 `{friendship}` |
| POST `/friend-requests/:id/reject` | — | 204 |
| DELETE `/friend-requests/:id` | — | 204 |
| GET `/friends?cursor=` | — | 200 `{items:[{user:{id,username}, since}], next_cursor}` |
| DELETE `/friends/:user_id` | — | 204 |

La forma de `request` es `{id, to:{id,username}, status:"pending", created_at}`. La de `friendship` es `{user:{id,username}, since}`.

Códigos nuevos:

| Código | Status | Cuándo |
|---|---|---|
| `already_friends` | 409 | Se solicita a alguien que ya es amigo. |
| `too_many_pending_requests` | 409 | El remitente ya tiene 100 Solicitudes salientes abiertas. |

Se reutilizan `validation_error` (ID mal formado o solicitud a uno mismo), `not_found`, `unauthorized` y `rate_limited`.

### Eventos

En esta spec no se publican. Los eventos que Mensajería o el WebSocket necesiten (`Unfriended`, `FriendshipFormed`, …) se agregan en sus specs, cuando tengan consumidor.

## Testing Decisions

- Usa el mismo seam que Identidad: el driver e2e por actor contra el server in-process (ADR-0011). Todos los criterios se verifican ahí y sólo por comportamiento observable.
- El driver suma `SendFriendRequest`, `Accept`, `Reject`, `Cancel`, `Incoming`, `Outgoing`, `Friends` y `Unfriend`, además de un helper `MakeFriends(a, b)`.
- Los tests del rechazo silencioso comparan la respuesta y la vista de `outgoing` del remitente antes y después del rechazo: tienen que ser idénticas.
- Los tests de rate limiting arman el server con umbrales bajos y avanzan el `FakeClock`.
- Los tests de concurrencia (historias 27 y 28) lanzan las dos operaciones en paralelo varias veces y comprueban que el resultado es uno solo.
- Los tests unitarios de dominio (transiciones, par canónico) se permiten como apoyo.

## Out of Scope

- Bloqueo de Usuarios (ADR-0006).
- Notificaciones en tiempo real y eventos de dominio (llegan con WebSocket y Mensajería).
- Texto en la Solicitud, vencimiento de Solicitudes e historial de Amistades pasadas.
- Búsqueda de Usuarios que no sea por Username exacto (ya está resuelta en Identidad).
- Rate limiting distribuido (ADR-0010).

## Further Notes

- Decisiones tomadas al sintetizar que no salieron del grilling, para confirmar en la revisión:
  - aceptar y cancelar borran la fila de la Solicitud en vez de guardar un estado final;
  - la serialización por par se hace con advisory lock;
  - el tope de 100 se chequea dentro de la transacción del par, no con un lock por remitente, así que dos envíos simultáneos a destinatarios distintos podrían superarlo por muy poco. Se acepta;
  - `validation_error` cubre también un `user_id` mal formado;
  - la forma exacta de los cuerpos JSON y del cursor.
- Glosario: Amistad, Solicitud de amistad, Solicitud cruzada, Rechazo silencioso, Unfriend (ver `GLOSSARY.md`).
