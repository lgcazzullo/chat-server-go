# 09: Rate limiting de los flujos de Identidad

**What to build:** los intentos de registro, inicio de Sesión, reenvío de verificación y recuperación de password se limitan por IP y por email normalizado, para frenar la fuerza bruta y el spam de mails (ADR-0005, ADR-0010; historias 43–44 de la spec).

**Blocked by:** 02, 03, 07

**Status:** ready-for-agent

- [ ] El puerto `RateLimiter` tiene una implementación in-memory con umbrales y ventanas configurables.
- [ ] Al superar el umbral en login (por IP o por email), la respuesta es 429 `rate_limited` con el header `Retry-After`.
- [ ] Lo mismo vale para register, resend-verification y forgot-password.
- [ ] Al avanzar el FakeClock más allá de la ventana, se puede volver a intentar.
- [ ] La clave por email usa el email normalizado: `Ana@X.com` y `ana@x.com` comparten cuota.
- [ ] El 429 se devuelve igual exista o no el email, para no abrir una vía de enumeración.
- [ ] Por defecto, el harness e2e usa un limiter permisivo; estos tests construyen el server con umbrales bajos.
- [ ] Infraestructura diferida desde 01: override de `RateLimiter` en `bootstrap.Options` y opción del harness para inyectarlo.
