# 09: Rate limiting del envío de Solicitudes

**What to build:** limitar la creación de Solicitudes por Usuario y por par, para frenar el envío masivo y el ciclo de cancelar y reenviar contra una misma persona (historias 24, 25 y 26 de la spec; precisión anti-spam del ADR-0006).

**Blocked by:** 05, 06

**Status:** ready-for-agent

- [ ] El rate limiter in-memory sale de `identity/adapters/ratelimit` a un paquete compartible (por ejemplo `platform/ratelimit`). Identidad sigue funcionando igual: sus tests de rate limiting siguen en verde.
- [ ] `friendship/app` declara su propio puerto `RateLimiter` (`Allow`/`Refund`), y `bootstrap` lo satisface. Se suma un override en `bootstrap.Options` y en el harness.
- [ ] Config `RATE_LIMIT_FRIEND_REQUESTS` (default `20/1h`, clave por Usuario) y `RATE_LIMIT_FRIEND_REQUESTS_PER_PAIR` (default `3/24h`, clave por remitente→destinatario). Se documentan en `CLAUDE.md`.
- [ ] Al superar cualquiera de los dos límites → 429 `rate_limited` con `Retry-After`. Al avanzar el FakeClock más allá de la ventana, se puede volver a solicitar.
- [ ] Cancelar y reenviar 4 veces a la misma persona en 24 h → la cuarta responde 429, aunque el límite por Usuario tenga margen.
- [ ] No consumen cuota (se hace `Refund`): un reenvío idempotente, una Solicitud cruzada, ni un envío que falla con 400, 404, 409 `already_friends` o 409 `too_many_pending_requests`.
