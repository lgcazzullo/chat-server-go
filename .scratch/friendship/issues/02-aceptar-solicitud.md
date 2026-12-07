# 02: Aceptar una Solicitud y formar la Amistad

**What to build:** el destinatario acepta una Solicitud pendiente y se forma la Amistad. Desde ese momento, solicitarle a ese Usuario responde `already_friends` (historias 4, 9, 12 y 13 de la spec).

**Blocked by:** 01

**Status:** ready-for-agent

- [x] `POST /friend-requests/:id/accept` hecho por el destinatario → 200 `{user:{id,username}, since}`, donde `user` es el remitente.
- [x] Después de aceptar, cualquiera de los dos que le solicite al otro → 409 `already_friends`.
- [x] Aceptar dos veces la misma Solicitud → 404 `not_found` la segunda vez, porque aceptar cierra la Solicitud.
- [x] Que el remitente, o un tercero, acepte la Solicitud → 404 `not_found`.
- [x] Un `:id` inexistente o mal formado → 404 `not_found`.
- [x] Toda escritura sobre un par toma un lock transaccional por par canónico (por ejemplo `pg_advisory_xact_lock`). Los tickets siguientes lo reutilizan.
- [x] El driver expone `Accept` y el helper `MakeFriends(a, b)`.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Puerto con transacción por par.** `FriendshipRepository` expone `FindRequest` (lectura sin lock) e `InPair(ctx, pair, fn)`, que abre una transacción, toma `pg_advisory_xact_lock(hashtextextended(least || ':' || greatest, 0))` y le pasa a `fn` un `PairTx` (`FindRequest`, `CreateRequest`, `DeleteRequest`, `AreFriends`, `CreateFriendship`). Toda escritura pasa por ahí; `SendRequest` también se movió a `InPair`. La clave se canonicaliza en SQL además de en Go (`domain.PairOf`), para que un llamador futuro con el par desordenado no tome otro lock.
- **Aceptar: leer, lockear, releer.** El lock es por par y el `:id` no dice el par, así que se lee la Solicitud sin lock para conocerlo y se relee bajo el lock (puede haberse cerrado entretanto). Remitente y destinatario de una Solicitud no cambian, así que el par leído sin lock es el correcto.
- **404 indistinguible.** `:id` mal formado, inexistente, ajeno (remitente o tercero) o rechazado devuelven el mismo `not_found` (`domain.ErrRequestNotFound`). El caso "rechazada" está en `FriendRequest.Accept`, pero su test e2e queda para el ticket 04, cuando exista rechazar.
- **Perfil del remitente antes de la transacción**, para que una falla al leerlo no deje la Amistad formada con un 500 que el cliente reintentaría hasta un 404.
- **`since`** se trunca a microsegundos, como `created_at` de la Solicitud.
- **Hueco conocido (sigue del ticket 01, lo cierra el 06):** volver a solicitar dentro de un par con una Solicitud abierta, en cualquier dirección, viola `friend_requests_pair_key` y responde 500. No se tradujo a un error de dominio porque el comportamiento correcto (reenvío idempotente / Solicitud cruzada) es del ticket 06.
- **Sin test de concurrencia del lock** todavía: las carreras (historias 27 y 28) las cubren los tickets 05 y 06.
- Tests: e2e por el driver (`Accept`, `MakeFriends`, `API.AcceptFriendRequest`) y un test unitario de dominio de `PairOf` en ambos órdenes, como apoyo.
