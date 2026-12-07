# 06: Solicitud cruzada y reenvío idempotente

**What to build:** reenviar una Solicitud que ya está abierta devuelve la existente. Solicitarle a quien ya tenía una Solicitud abierta hacia uno, pendiente o rechazada, forma la Amistad al instante (historias 5, 6, 7 y 27 de la spec; ADR-0006).

**Blocked by:** 04

**Status:** ready-for-agent

- [x] Si A reenvía a B una Solicitud pendiente → 200 con la misma Solicitud (mismo `id`, `status:"pending"`), y no se crea otra.
- [x] Si A reenvía a B una Solicitud que B rechazó → la misma respuesta 200, idéntica a la del caso pendiente.
- [x] Si B le solicita a A mientras la Solicitud de A está pendiente → 200 `{user:{id,username}, since}`. Se forma la Amistad y ya no queda ninguna Solicitud abierta en el par.
- [x] Si B le solicita a A después de haber rechazado la Solicitud de A → también forma la Amistad.
- [x] Si A y B se solicitan en paralelo (repetido N veces) → siempre termina en una única Amistad, sin Solicitudes abiertas, y ninguna de las dos llamadas falla.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Todo bajo el lock del par.** `SendRequest` toma `InPair` como antes y, después de chequear la Amistad, busca la Solicitud abierta del par en cualquier dirección (`PairTx.FindOpenRequest`, query nueva `FindOpenFriendRequestInPair`, que filtra por `least/greatest` igual que el índice UNIQUE). Sin Solicitud abierta, la crea (201); si es del mismo remitente, la devuelve (200); si es del otro, la borra y crea la Amistad (200). Así la carrera de solicitudes simultáneas queda serializada y el UNIQUE ya no se viola: se cierra el hueco del 500 que dejó anotado el ticket 01.
- **Regla en el dominio**: `FriendRequest.RequestedAgainBy(by, now)` decide entre reenvío (`by` es el remitente) y Solicitud cruzada (`by` es el destinatario, pendiente o rechazada), y en ese caso devuelve la Amistad a formar. No distingue estados: la rechazada también cruza (historia 7).
- **`app.SendResult` con `Outcome`** (`SendCreated`, `SendResent`, `SendCrossed`), que el handler traduce a 201 / 200 `{request}` / 200 `{friendship}`. Pensado también para los tickets 08 y 09: sólo `SendCreated` debe contar para el tope y los rate limits (y el `Refund` sale del `Outcome`).
- **Rechazo silencioso en el reenvío**: la Solicitud que se devuelve es la fila guardada (mismo `id` y `created_at`) y el handler siempre la muestra `pending`. El test compara byte a byte la respuesta del reenvío antes y después del rechazo (con el reloj avanzado entre medio).
- **Respuesta de la cruzada**: `{user, since}` con `user` = quien había enviado la Solicitud original y `since` = el momento del envío cruzado (mismo `now` que el resto de `SendRequest`).
- **Ya amigos tiene prioridad**: si ya son amigos responde 409 `already_friends` antes de mirar Solicitudes (no puede haber ambas a la vez, pero el orden quedó explícito).
- **Carrera**: 20 pares distintos que se solicitan en paralelo; en cada uno se exige un 201 y un 200 `{friendship}` con el otro Usuario, una sola Amistad en ambas listas y ninguna Solicitud abierta. No hace falta escalonar: el lock serializa y cualquier orden da el mismo resultado final.
- **Tests**: e2e por el driver para los cinco criterios (archivo nuevo `test/e2e/cross_friend_request_test.go`, siguiendo la convención de un archivo por ticket) y unitarios de dominio de `RequestedAgainBy`. El driver suma `User.ResendFriendRequest` (exige 200 `{request}`) y `User.RequestBack` (exige 200 `{friendship}`).
- **Refactor menor**: `toFriendshipJSON` en el handler, compartido por aceptar, listar amigos y la cruzada.
