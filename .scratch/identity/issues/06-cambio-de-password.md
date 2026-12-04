# 06: Cambio de password

**What to build:** un Usuario con Sesión cambia su password presentando la actual. Todas sus Sesiones quedan revocadas (ADR-0004; historias 31–32 de la spec).

**Blocked by:** 05

**Status:** ready-for-agent

- [ ] `POST /auth/change-password` con `current_password` correcta y `new_password` válida → 204.
- [ ] `current_password` incorrecta → 401 `invalid_credentials`. `new_password` fuera de 8–128 → 400 `validation_error`.
- [ ] Después del cambio, el login con la password vieja → `invalid_credentials` y con la nueva → 200.
- [ ] Después del cambio, los refresh de todas las Sesiones previas, incluida la que hizo el cambio, → 401 `invalid_refresh_token`. Se publica `SessionRevoked` por cada una.
- [ ] El driver e2e expone `ChangePassword`.
