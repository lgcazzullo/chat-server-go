# 04: Renovación con rotación y detección de reuso

**What to build:** el cliente canjea su refresh token por un par nuevo sin volver a pedir la password. Cada canje invalida el refresh anterior. Si alguien presenta un refresh ya usado, se revoca toda esa Sesión (ADR-0004; historias 23–25, 29 de la spec).

**Blocked by:** 03

**Status:** ready-for-agent

- [x] `POST /auth/refresh` con un refresh vigente → 200 con un par nuevo y el mismo `session_id`.
- [x] El token de acceso nuevo funciona en `/me`, incluso después de avanzar el FakeClock 16 min desde el login original.
- [x] Reusar un refresh ya canjeado → 401 `invalid_refresh_token`. A partir de ahí, el refresh más reciente de esa Sesión también responde `invalid_refresh_token`, porque la Sesión quedó revocada.
- [x] Revocar una Sesión por reuso no afecta a las otras Sesiones del Usuario.
- [x] Un refresh tras 30 días sin uso (FakeClock) → 401 `invalid_refresh_token`. Un refresh inexistente → lo mismo.
- [x] La rotación es atómica: dos canjes concurrentes del mismo refresh producen como máximo un éxito.
- [x] La revocación por reuso publica `SessionRevoked{SessionID, UserID}` por `EventPublisher`; el e2e lo verifica con un suscriptor de prueba.
- [x] El driver e2e expone `Refresh`.
- [x] Infraestructura diferida desde 01: puerto `EventPublisher` en `shared` con implementación in-memory, y la forma de suscribirse desde un test.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- `POST /auth/refresh` responde con la misma forma que el login (comparten `writeTokens`). Un `refresh_token` vacío → 401 `invalid_refresh_token`, no `validation_error`, igual que `verify-email` con token vacío → `invalid_token`.
- Regla de dominio `RefreshToken.Redeemable(session, now)`, evaluada en este orden:
  1. Sesión revocada → `invalid_refresh_token`. Así un reuso se procesa una sola vez y `SessionRevoked` se publica una sola vez.
  2. Token ya usado → reuso: se revoca la Sesión (`revoke_reason = refresh_reuse`) y se publica `SessionRevoked`. Al cliente le llega `invalid_refresh_token`.
  3. Vencido (30 días desde que se emitió; cada rotación emite uno con vencimiento nuevo) → `invalid_refresh_token`. Un token usado y además vencido cuenta como reuso si la Sesión sigue activa.
- Atomicidad: `SessionRepository.Rotate` bloquea con `SELECT … FOR UPDATE` la fila del token y la de su Sesión. Después marca `used_at` e inserta el nuevo, en una sola transacción. La revocación por reuso se commitea en esa misma transacción, y el evento se publica después del commit.
- **Decidido (se mantiene la spec, sin ventana de gracia):** dos canjes concurrentes del mismo refresh (por ejemplo, un cliente que reintenta) dan un éxito, y el segundo ve el token usado y **revoca la Sesión**, con lo que el par recién emitido también muere. Es lo que pide la spec ("presentar un token con `used_at` ya cargado se trata como reuso"). Se descartó una ventana de gracia de pocos segundos.
- Límite del test de concurrencia: el e2e manda 10 canjes simultáneos y verifica como máximo un éxito, pero pasa aunque se quite el `FOR UPDATE`, porque por HTTP los pedidos no llegan a solaparse dentro de la transacción (se probó). Es un smoke test: la atomicidad descansa en el lock y no tiene un test que la haga fallar.
- `EventPublisher` en `shared`:
  - puerto `Publish(ctx, Event)`, best effort, sin error;
  - evento `SessionRevoked{SessionID, UserID}`;
  - implementación `InMemoryEventBus`, síncrona y en orden de suscripción, con `Subscribe` que devuelve la función para desuscribirse.
- `bootstrap.Options.Events` recibe el `*shared.InMemoryEventBus` concreto, no el puerto, porque quien se suscribe necesita `Subscribe`.
- Harness: `H.Events` (un `EventRecorder` suscripto al bus del test). Driver: `User.Refresh()` (actualiza los tokens y falla si cambia el `session_id`), `API.Refresh` y `Driver.RevokedSessions()`.
- Sin migración nueva: `used_at`, `revoked_at` y `revoke_reason` ya existían desde `00003`.
