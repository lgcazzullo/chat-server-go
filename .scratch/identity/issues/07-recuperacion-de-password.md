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

## Comments

**Sugerencias desde el ticket 06** (no son requisitos; confirmar al implementar):

- Atomicidad del reset: consumir el token, verificar el email, reemplazar el hash y revocar todas las Sesiones en una sola transacción. Hacerlo con un `UserRepository.ResetPassword` que comparta con `UserRepository.ChangePassword` (ticket 06) un helper interno en `adapters/pg`. No introducir una abstracción de transacción en `app` para dos casos de uso.
- `revoke_reason` propio, `password_reset`, distinto de `password_change`, para distinguir en `sessions` un cambio voluntario de una recuperación.
- Los `revoke_reason` ya son cinco strings sin tipo (`refresh_reuse`, `logout`, `logout_all`, `password_change`, `password_reset`). Convertirlos en un tipo `RevokeReason` en `domain`.
