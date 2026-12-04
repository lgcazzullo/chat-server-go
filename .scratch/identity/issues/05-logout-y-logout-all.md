# 05: Logout y logout-all

**What to build:** un Usuario cierra la Sesión del dispositivo actual o cierra todas sus Sesiones. Los refresh tokens de las Sesiones revocadas dejan de funcionar y cada revocación se publica como evento (ADR-0004, ADR-0007; historias 26–29 de la spec).

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] `POST /auth/logout` con Bearer → 204. Después, el refresh de esa Sesión → 401 `invalid_refresh_token`.
- [ ] Logout en la Sesión A no afecta a la Sesión B del mismo Usuario: su refresh sigue funcionando.
- [ ] `POST /auth/logout-all` → 204, y los refresh de todas las Sesiones del Usuario → 401 `invalid_refresh_token`.
- [ ] Cada Sesión revocada publica un `SessionRevoked`. Logout-all publica uno por Sesión.
- [ ] Sin Bearer → 401 `unauthorized`.
- [ ] Queda documentado en el test que el token de acceso sigue válido hasta que vence (aceptado en la spec).
- [ ] El driver e2e expone `Logout`, `LogoutAll`.
