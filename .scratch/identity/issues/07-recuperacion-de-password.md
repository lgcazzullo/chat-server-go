# 07: Recuperación de password

**What to build:** un Usuario que olvidó su password pide un mail de recuperación y define una nueva con el token recibido. Eso revoca todas sus Sesiones y, si su email no estaba verificado, lo verifica. Pedir la recuperación no revela si el email existe (ADR-0005; historias 33–38 de la spec).

**Blocked by:** 05

**Status:** ready-for-agent

- [x] `POST /auth/forgot-password` → 202 tanto para un email existente como para uno inexistente, con cuerpos idénticos. Sólo el existente recibe un mail con el token.
- [x] Un pedido nuevo invalida el token de recuperación anterior.
- [x] `POST /auth/reset-password` con token válido y `new_password` válida → 204. La password vieja deja de funcionar y la nueva funciona.
- [x] Reusar el token → 400 `invalid_token`. Usarlo con el FakeClock 61 min después → 400 `invalid_token`.
- [x] Después del reset, los refresh de todas las Sesiones previas → 401 `invalid_refresh_token`, y se publica `SessionRevoked` por cada una.
- [x] Un Usuario registrado sin verificar que completa el reset puede iniciar Sesión.
- [x] El driver e2e expone `ForgotPassword`, `ResetFromMail`.

## Comments

**Sugerencias desde el ticket 06** (no son requisitos; confirmar al implementar):

- Atomicidad del reset: consumir el token, verificar el email, reemplazar el hash y revocar todas las Sesiones en una sola transacción. Hacerlo con un `UserRepository.ResetPassword` que comparta con `UserRepository.ChangePassword` (ticket 06) un helper interno en `adapters/pg`. No introducir una abstracción de transacción en `app` para dos casos de uso.
- `revoke_reason` propio, `password_reset`, distinto de `password_change`, para distinguir en `sessions` un cambio voluntario de una recuperación.
- Los `revoke_reason` ya son cinco strings sin tipo (`refresh_reuse`, `logout`, `logout_all`, `password_change`, `password_reset`). Convertirlos en un tipo `RevokeReason` en `domain`.

**Implementado.** Decisiones y desvíos a revisar:

- Se siguieron las tres sugerencias del ticket 06:
  - `UserRepository.ResetPassword(hash, newHash, now) (UserID, []SessionID, err)` consume el token, verifica el email (`COALESCE`, no pisa una verificación previa), reemplaza el hash y revoca todas las Sesiones en una sola transacción. Los eventos se publican después del commit.
  - `revoke_reason` nuevo: `password_reset`.
  - Tipo `domain.RevokeReason` para los cinco motivos. Los puertos `Revoke`/`RevokeAll` ahora lo reciben en lugar de `string`.
- Lo que comparten `ChangePassword` y `ResetPassword` en `adapters/pg` es `revokeUserSessions`. Lo que comparten `VerifyEmail` y `ResetPassword` es un helper nuevo, `consumeOneTimeToken`.
- Orden de locks: `consumeOneTimeToken` busca el dueño del token sin lock (query nueva `FindOneTimeTokenOwner`), bloquea la fila del Usuario (`LockUser`) y recién después consume el token. Es el mismo orden que `OneTimeTokenRepository.Replace`, así un reset y un forgot-password concurrentes no pueden trabarse. Esto cambia también `VerifyEmail` (ticket 02), sin cambiar su comportamiento. No hay test que reproduzca el deadlock.
- Query nueva `SetPasswordHash`: reemplaza el hash sin compare-and-swap, porque la recuperación no conoce la password actual. Sin migración nueva.
- Orden de validación, igual que en el cambio de password: primero `new_password` (400 `validation_error`) y después el token. Una password inválida no quema el token. Token vacío más password inválida responde `validation_error`.
- Forgot-password manda el mail a cualquier Usuario existente, verificado o no (historia 37). No invalida el token de verificación: cada propósito se reemplaza por separado.
- Si el mail falla, forgot-password igual responde 202 (best effort, como en la verificación).
- **Abierto (anti-enumeración por tiempo):** el cuerpo y el status son idénticos, pero un email existente cuesta más (transacción y envío del mail sincrónico) que uno inexistente. Pasa lo mismo en `resend-verification`. La spec sólo pide igualar el tiempo en el login. Con un proveedor de mail real convendría enviar de forma asincrónica o igualar los tiempos. Queda para decidir, quizás junto con el ticket 09.
- **Carrera login / cambio de password (corregida, también afecta al ticket 06):** un login que verificaba la password vieja mientras un reset o un cambio hacía commit creaba una Sesión que la revocación no veía, con un refresh válido por 30 días.
  - `SessionRepository.Create` recibe ahora el hash que verificó el login. Antes de insertar, toma `FOR SHARE` la fila del Usuario sólo si ese hash sigue siendo el suyo (query nueva `LockUserWithPasswordHash`). Si no lo es, responde `invalid_credentials`.
  - Si el reset o el cambio hace commit primero, el login falla. Si el login toma el lock primero, el `UPDATE users` espera y la revocación posterior incluye la Sesión nueva.
  - `FOR SHARE` no serializa logins concurrentes entre sí.
  - Tests en `test/e2e/password_race_test.go`: 20 logins concurrentes con el reset y con el cambio. Fallaban en todas las corridas antes de la corrección. Driver: `Driver.TryLogin`.
- Tests en `test/e2e/password_recovery_test.go`. Además de los criterios, cubren:
  - el borde de 59 min;
  - token desconocido o vacío;
  - que un token de verificación no sirve para el reset;
  - que forgot-password no invalida la verificación;
  - la política de password, y que un reset rechazado no revoca, no cambia la password y no quema el token;
  - el email mal formado y el mail que falla;
  - las Sesiones de otro Usuario.
  Cada grupo se comprobó con una mutación: sin verificar el email, sin revocar, con TTL de 2 h y consumiendo el propósito equivocado, los tests fallan.
- Driver: `Driver.ForgotPassword`, `Driver.ResetFromMail`, `LatestRecoveryToken`, `RecoveryTokens`, `API.ForgotPassword` y `API.ResetPassword`. En el código conviven "recovery" (recuperación) y "reset" (el nombre que fija la spec para el endpoint y el driver).
