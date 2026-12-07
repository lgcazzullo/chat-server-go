# 05: Logout y logout-all

**What to build:** un Usuario cierra la Sesión del dispositivo actual o cierra todas sus Sesiones. Los refresh tokens de las Sesiones revocadas dejan de funcionar y cada revocación se publica como evento (ADR-0004, ADR-0007; historias 26–29 de la spec).

**Blocked by:** 04

**Status:** ready-for-agent

- [x] `POST /auth/logout` con Bearer → 204. Después, el refresh de esa Sesión → 401 `invalid_refresh_token`.
- [x] Logout en la Sesión A no afecta a la Sesión B del mismo Usuario: su refresh sigue funcionando.
- [x] `POST /auth/logout-all` → 204, y los refresh de todas las Sesiones del Usuario → 401 `invalid_refresh_token`.
- [x] Cada Sesión revocada publica un `SessionRevoked`. Logout-all publica uno por Sesión.
- [x] Sin Bearer → 401 `unauthorized`.
- [x] Queda documentado en el test que el token de acceso sigue válido hasta que vence (aceptado en la spec).
- [x] El driver e2e expone `Logout`, `LogoutAll`.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- Logout es idempotente: con el token de acceso todavía vigente, un logout sobre una Sesión ya revocada responde 204, no cambia nada y no vuelve a publicar `SessionRevoked`. Logout-all solo revoca (y publica) las Sesiones activas; las ya revocadas conservan su `revoked_at` y su `revoke_reason` originales.
- Logout-all incluye la Sesión desde la que se llama.
- `revoke_reason` nuevos: `logout` y `logout_all` (junto a `refresh_reuse` del 04). Siguen siendo strings sin tipo, como en el 04.
- `SessionRepository` gana:
  - `Revoke(userID, sessionID, now, reason) (revoked bool, err)`. Filtra también por `user_id` como defensa, aunque el `sid` venga de un JWT firmado.
  - `RevokeAll(userID, now, reason) ([]SessionID, err)`, con `UPDATE … RETURNING id` para publicar un evento por cada Sesión revocada.
  - Los eventos se publican después de que el UPDATE commitea.
- Sin migración nueva.
- Tests en `test/e2e/logout_test.go`. El test de autorización cubre además un Bearer inválido (`not-a-jwt`), y no solo la falta de Bearer. El token de acceso sigue funcionando en `/me` después del logout y se rechaza a los +16 min.
- Driver: `User.Logout()`, `User.LogoutAll()`, `API.Logout`/`LogoutAll` y sus variantes `…WithAuthorization`. Harness: `H.PostWithAuthorization`.
