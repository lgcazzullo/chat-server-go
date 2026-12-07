# 01: Enviar una Solicitud de amistad

**What to build:** un Usuario con Sesión le envía una Solicitud de amistad a otro Usuario verificado, identificado por su ID. Es el primer corte vertical de la feature `friendship`: incluye el esqueleto `internal/friendship/{domain,app,adapters}`, la migración de `friend_requests` y `friendships`, el puerto `UserDirectory` satisfecho desde `bootstrap` y las primitivas del driver e2e (historias 1, 2, 3 y 8 de la spec; ADR-0001, ADR-0006).

**Blocked by:** —

**Status:** ready-for-agent

- [ ] `POST /friend-requests {user_id}` con Bearer → 201 `{id, to:{id,username}, status:"pending", created_at}`.
- [ ] Un `user_id` inexistente o de un Usuario sin verificar → 404 `not_found`, con la misma respuesta en los dos casos.
- [ ] Solicitarse a uno mismo, o un `user_id` mal formado → 400 `validation_error`.
- [ ] El body no acepta texto: los campos desconocidos se ignoran y no aparecen en la respuesta.
- [ ] Sin Bearer → 401 `unauthorized`.
- [ ] `friendship` no importa `identity`. El puerto `friendship/app.UserDirectory` (`IsVerifiedUser`, `PublicProfiles`) se satisface en `bootstrap` con casos de uso nuevos de Identidad, que usan sólo tipos de `shared`. El test de arquitectura sigue en verde.
- [ ] La autenticación Bearer se comparte sin importar `identity`. Recomendación: mover la verificación del token de acceso y el middleware a `platform` (por ejemplo `platform/httpx`) y que ambas features los usen.
- [ ] La migración crea `friend_requests` (con UNIQUE sobre el par canónico `least/greatest`) y `friendships` (PK `(user_a, user_b)` con `CHECK user_a < user_b`), según la spec.
- [ ] El driver e2e expone `SendFriendRequest` y un escape a HTTP crudo para estos endpoints.
