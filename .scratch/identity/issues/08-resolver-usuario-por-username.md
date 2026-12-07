# 08: Resolver Usuario por Username

**What to build:** un Usuario con Sesión obtiene los datos públicos (id, username) de otro Usuario a partir de su Username. Es la base para enviar Solicitudes de amistad. El Email de acceso nunca se expone (ADR-0002; historias 40–42 de la spec).

**Blocked by:** 03

**Status:** ready-for-agent

- [x] `GET /users/:username` con Bearer → 200 `{id, username}`, y la respuesta no contiene el email.
- [x] La búsqueda no distingue mayúsculas: `/users/Bob` resuelve a `bob`.
- [x] Un username inexistente → 404 `not_found`.
- [x] Sin Bearer → 401 `unauthorized`.
- [x] El caso de uso queda expuesto de forma que otra feature lo pueda consumir mediante un puerto declarado por ella (ADR-0001), sin importar `identity`.
- [x] El driver e2e expone `Lookup`.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- Caso de uso `app.Service.LookupByUsername(ctx, raw) (app.PublicProfile, error)`. `PublicProfile{ID shared.UserID, Username string}` sólo usa tipos de `shared` y built-ins, así que un puerto de otra feature (p. ej. `friendship/app.UserDirectory`) se satisface con un adaptador fino en `bootstrap` sin importar `identity`. Todavía no hay consumidor, así que el criterio queda cubierto por diseño, no por un test. El "no existe" es `domain.ErrUserNotFound`; el adaptador de `bootstrap` tendrá que traducirlo al error o `found=false` que declare la feature consumidora.
- **Abierto:** un username mal formado (largo, charset) o reservado responde 404 `not_found`, no 400 `validation_error`, y no consulta la DB. Ningún Usuario puede tenerlo, así que "no existe" es lo consistente con la historia 42. La spec no lo dice.
- **Abierto:** un Usuario sin verificar sí se resuelve. El Username ya es público (el register responde `username_taken`, historia 5). Si Amistad no debe dejar invitar a cuentas sin verificar, se puede filtrar acá o en esa feature.
- Repo: `UserRepository.FindByUsername` con la query nueva `FindUserByUsername` (fila completa, como `FindByID`; el handler sólo serializa `id` y `username`). Sin migración nueva.
- Tests en `test/e2e/lookup_test.go`: los criterios, más el Usuario sin verificar, usernames mal formados y reservados, y el token de acceso vencido. Comprobados con mutaciones: sin normalizar mayúsculas, con el email en la respuesta, sin mapear el 404 y con la ruta fuera de `requireBearer`, falla el test correspondiente.
- Driver: `User.Lookup`, `API.Lookup`, `API.LookupWithAuthorization` y el tipo `driver.PublicProfile`.
