# 07: Recuperación de password

**What to build:** un Usuario que olvidó su password pide un mail de recuperación y define una nueva con el token recibido. Eso revoca todas sus Sesiones y, si su email no estaba verificado, lo verifica. Pedir la recuperación no revela si el email existe (ADR-0005; historias 33–38 de la spec).

**Blocked by:** 05

**Status:** ready-for-agent

- [ ] `POST /auth/forgot-password` → 202 tanto para un email existente como para uno inexistente, con cuerpos idénticos. Sólo el existente recibe un mail con el token.
- [ ] Un pedido nuevo invalida el token de recuperación anterior.
- [ ] `POST /auth/reset-password` con token válido y `new_password` válida → 204. La password vieja deja de funcionar y la nueva funciona.
- [ ] Reusar el token → 400 `invalid_token`. Usarlo con el FakeClock 61 min después → 400 `invalid_token`.
- [ ] Después del reset, los refresh de todas las Sesiones previas → 401 `invalid_refresh_token`, y se publica `SessionRevoked` por cada una.
- [ ] Un Usuario registrado sin verificar que completa el reset puede iniciar Sesión.
- [ ] El driver e2e expone `ForgotPassword`, `ResetFromMail`.
