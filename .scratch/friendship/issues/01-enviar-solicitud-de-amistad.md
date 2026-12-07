# 01: Enviar una Solicitud de amistad

**What to build:** un Usuario con Sesión le envía una Solicitud de amistad a otro Usuario verificado, identificado por su ID. Es el primer corte vertical de la feature `friendship`: incluye el esqueleto `internal/friendship/{domain,app,adapters}`, la migración de `friend_requests` y `friendships`, el puerto `UserDirectory` satisfecho desde `bootstrap` y las primitivas del driver e2e (historias 1, 2, 3 y 8 de la spec; ADR-0001, ADR-0006).

**Blocked by:** —

**Status:** ready-for-agent

- [x] `POST /friend-requests {user_id}` con Bearer → 201 `{id, to:{id,username}, status:"pending", created_at}`.
- [x] Un `user_id` inexistente o de un Usuario sin verificar → 404 `not_found`, con la misma respuesta en los dos casos.
- [x] Solicitarse a uno mismo, o un `user_id` mal formado → 400 `validation_error`.
- [x] El body no acepta texto: los campos desconocidos se ignoran y no aparecen en la respuesta.
- [x] Sin Bearer → 401 `unauthorized`.
- [x] `friendship` no importa `identity`. El puerto `friendship/app.UserDirectory` (`IsVerifiedUser`, `PublicProfiles`) se satisface en `bootstrap` con casos de uso nuevos de Identidad, que usan sólo tipos de `shared`. El test de arquitectura sigue en verde.
- [x] La autenticación Bearer se comparte sin importar `identity`. Recomendación: mover la verificación del token de acceso y el middleware a `platform` (por ejemplo `platform/httpx`) y que ambas features los usen.
- [x] La migración crea `friend_requests` (con UNIQUE sobre el par canónico `least/greatest`) y `friendships` (PK `(user_a, user_b)` con `CHECK user_a < user_b`), según la spec.
- [x] El driver e2e expone `SendFriendRequest` y un escape a HTTP crudo para estos endpoints.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Bearer en `platform/httpx`.** `httpx.RequireBearer(verifier, clock)` verifica el JWT y deja un `httpx.Principal`; `bootstrap` arma un solo middleware y se lo pasa a `identityhttp.Register` y a `friendshiphttp.Register`. Se borraron `identity/app.Service.Authenticate` y `Verify` del puerto `AccessTokenIssuer`, que quedaron sin uso. `identity/app.Principal` sigue existiendo: el handler de Identidad lo copia desde `httpx.Principal`, porque `app` no debe depender de HTTP.
- **`httpx.BindJSON`.** El `bind` de Identidad se movió a `platform/httpx` para que ambas features lo compartan (no lo pedía el ticket).
- **Identidad**: casos de uso nuevos `IsVerifiedUser(id)` y `PublicProfiles(ids)` (nueva query `FindUsersByIDs`). `SendRequest` llama a los dos, así que lee al destinatario dos veces; se dejó así porque `PublicProfiles` en lote es lo que van a necesitar los listados (ticket 03).
- **sqlc**: `sqlc.yaml` tiene un target por feature y `make generate` corre `sqlc generate -f sqlc.yaml` en lugar de `go generate ./...` (se quitó el `//go:generate` de identity). CLAUDE.md actualizado.
- **Migración**: además de lo pedido, `CHECK (sender_id <> recipient_id)` y `CHECK status IN ('pending','rejected')`. No se crearon índices para los listados; quedan para el ticket 03.
- **Sin lock por par** todavía: el insert es simple y el índice UNIQUE protege el par. El lock llega con el ticket 02.
- **Hueco conocido hasta los tickets 02/06**: volver a solicitar dentro de un par con una Solicitud abierta (en cualquier dirección) viola el índice único y responde 500.
- **Remitente sin verificar**: no se chequea; hoy no puede tener Sesión, porque el login lo exige.
- `created_at` se trunca a microsegundos en el dominio, para que la respuesta coincida con lo que guarda Postgres.
- Tests: sólo e2e por el driver (el seam de la spec); no se agregaron tests unitarios de dominio.
