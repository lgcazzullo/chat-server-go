# 02: Aceptar una Solicitud y formar la Amistad

**What to build:** el destinatario acepta una Solicitud pendiente y se forma la Amistad. Desde ese momento, solicitarle a ese Usuario responde `already_friends` (historias 4, 9, 12 y 13 de la spec).

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] `POST /friend-requests/:id/accept` hecho por el destinatario → 200 `{user:{id,username}, since}`, donde `user` es el remitente.
- [ ] Después de aceptar, cualquiera de los dos que le solicite al otro → 409 `already_friends`.
- [ ] Aceptar dos veces la misma Solicitud → 404 `not_found` la segunda vez, porque aceptar cierra la Solicitud.
- [ ] Que el remitente, o un tercero, acepte la Solicitud → 404 `not_found`.
- [ ] Un `:id` inexistente o mal formado → 404 `not_found`.
- [ ] Toda escritura sobre un par toma un lock transaccional por par canónico (por ejemplo `pg_advisory_xact_lock`). Los tickets siguientes lo reutilizan.
- [ ] El driver expone `Accept` y el helper `MakeFriends(a, b)`.
