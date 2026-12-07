# 06: Cambio de password

**What to build:** un Usuario con Sesión cambia su password presentando la actual. Todas sus Sesiones quedan revocadas (ADR-0004; historias 31–32 de la spec).

**Blocked by:** 05

**Status:** ready-for-agent

- [x] `POST /auth/change-password` con `current_password` correcta y `new_password` válida → 204.
- [x] `current_password` incorrecta → 401 `invalid_credentials`. `new_password` fuera de 8–128 → 400 `validation_error`.
- [x] Después del cambio, el login con la password vieja → `invalid_credentials` y con la nueva → 200.
- [x] Después del cambio, los refresh de todas las Sesiones previas, incluida la que hizo el cambio, → 401 `invalid_refresh_token`. Se publica `SessionRevoked` por cada una.
- [x] El driver e2e expone `ChangePassword`.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- Orden de validación: primero `new_password` (400 `validation_error`, con detalle en `new_password`) y después `current_password` (401 `invalid_credentials`). Si las dos están mal, responde 400. El ticket no fijaba precedencia.
- Una `current_password` fuera de la política se verifica igual contra el hash. No se corta antes como en el login, porque acá no hay enumeración que proteger. El resultado es el mismo: `invalid_credentials`.
- Se permite que la nueva password sea igual a la actual. La spec no lo prohíbe.
- Compare-and-swap: el UPDATE del hash filtra por el hash que se verificó (`WHERE password_hash = current_hash`). Si un cambio concurrente gana la carrera, el perdedor recibe `invalid_credentials`, porque la password que presentó ya no es la actual. Esto no estaba en la spec.
- El cambio de hash y la revocación de todas las Sesiones van en una sola transacción, en `UserRepository.ChangePassword(userID, currentHash, newHash, now) ([]SessionID, err)`. Es el repo de Usuarios el que revoca, no `SessionRepository`, para que sea atómico. Los eventos se publican después del commit, uno por Sesión activa revocada (incluida la que hizo el cambio). Las ya revocadas no se vuelven a publicar.
- `revoke_reason` nuevo: `password_change`.
- Sin migración nueva. Query nueva: `ReplacePasswordHash`.
- El token de acceso sigue vigente hasta que vence, igual que después del logout. Queda documentado en `TestTheAccessTokenOutlivesAPasswordChangeUntilItExpires`.
- Tests en `test/e2e/change_password_test.go`. Además de los criterios cubren:
  - los bordes de la política (8 y 128);
  - la falta de Bearer o un Bearer inválido;
  - que un cambio rechazado no revoca ni cambia nada;
  - que no afecta las Sesiones de otro Usuario.
- Driver: `User.ChangePassword(new)`, que actualiza `User.Password`. También `API.ChangePassword` y `API.ChangePasswordWithAuthorization`. En el harness: `H.PostJSONWithAuthorization`. Los requests crudos pasan ahora por un único `request(method, path, authorization, body)`.
- Quedan sin hacer dos observaciones de la revisión de estándares, por ser de alcance mayor: un tipo `PasswordHash` en lugar de `string` y renombrar `PostWithAuthorization` a algo que diga que no lleva body.
