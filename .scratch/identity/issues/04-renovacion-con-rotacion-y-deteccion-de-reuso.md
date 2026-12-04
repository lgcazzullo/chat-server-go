# 04: Renovación con rotación y detección de reuso

**What to build:** el cliente canjea su refresh token por un par nuevo sin volver a pedir la password. Cada canje invalida el refresh anterior. Si alguien presenta un refresh ya usado, se revoca toda esa Sesión (ADR-0004; historias 23–25, 29 de la spec).

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] `POST /auth/refresh` con un refresh vigente → 200 con un par nuevo y el mismo `session_id`.
- [ ] El token de acceso nuevo funciona en `/me`, incluso después de avanzar el FakeClock 16 min desde el login original.
- [ ] Reusar un refresh ya canjeado → 401 `invalid_refresh_token`. A partir de ahí, el refresh más reciente de esa Sesión también responde `invalid_refresh_token`, porque la Sesión quedó revocada.
- [ ] Revocar una Sesión por reuso no afecta a las otras Sesiones del Usuario.
- [ ] Un refresh tras 30 días sin uso (FakeClock) → 401 `invalid_refresh_token`. Un refresh inexistente → lo mismo.
- [ ] La rotación es atómica: dos canjes concurrentes del mismo refresh producen como máximo un éxito.
- [ ] La revocación por reuso publica `SessionRevoked{SessionID, UserID}` por `EventPublisher`; el e2e lo verifica con un suscriptor de prueba.
- [ ] El driver e2e expone `Refresh`.
- [ ] Infraestructura diferida desde 01: puerto `EventPublisher` en `shared` con implementación in-memory, y la forma de suscribirse desde un test.
