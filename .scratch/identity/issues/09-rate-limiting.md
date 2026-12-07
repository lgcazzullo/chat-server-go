# 09: Rate limiting de los flujos de Identidad

**What to build:** los intentos de registro, inicio de Sesión, reenvío de verificación y recuperación de password se limitan por IP y por email normalizado, para frenar la fuerza bruta y el spam de mails (ADR-0005, ADR-0010; historias 43–44 de la spec).

**Blocked by:** 02, 03, 07

**Status:** ready-for-agent

- [x] El puerto `RateLimiter` tiene una implementación in-memory con umbrales y ventanas configurables.
- [x] Al superar el umbral en login (por IP o por email), la respuesta es 429 `rate_limited` con el header `Retry-After`.
- [x] Lo mismo vale para register, resend-verification y forgot-password.
- [x] Al avanzar el FakeClock más allá de la ventana, se puede volver a intentar.
- [x] La clave por email usa el email normalizado: `Ana@X.com` y `ana@x.com` comparten cuota.
- [x] El 429 se devuelve igual exista o no el email, para no abrir una vía de enumeración.
- [x] Por defecto, el harness e2e usa un limiter permisivo; estos tests construyen el server con umbrales bajos.
- [x] Infraestructura diferida desde 01: override de `RateLimiter` en `bootstrap.Options` y opción del harness para inyectarlo.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- Puerto `app.RateLimiter.Allow(now, keys...) (retryAfter, ok)`, en `identity/app/ports.go`. Cada `RateLimitKey` es `{Action, Scope (ip|email), Value}`. Recibe `now` del `Clock` del servicio, así el `FakeClock` también mueve las ventanas. Si alguna clave no tiene cuota, no se cuenta ninguna: un intento rechazado no gasta la cuota de la otra clave.
- Adapter `identity/adapters/ratelimit.InMemory` con ventana fija por clave. La ventana arranca en el primer intento. Las ventanas vencidas se barren cada tanto, como mucho una vez por ventana. En el borde entre dos ventanas pueden pasar hasta 2× el límite.
- El servicio controla el límite (`countAttempt`) después de validar el formato y antes de cualquier consulta a la DB. Así el 429 es igual exista o no el email. Los pedidos mal formados (400) no gastan cuota, porque no hashean ni mandan mails.
- `Retry-After` va en segundos enteros, redondeado hacia arriba y como mínimo 1.
- **Abierto:** cada flujo (register, login, resend-verification, forgot-password) tiene su propia cuota por IP y por email. La spec no dice si la cuota se comparte entre flujos.
- **Abierto:** también cuentan los intentos exitosos. Con el default de 5/15m por email, un Usuario que inicia Sesión 6 veces en 15 minutos queda limitado.
- **Abierto (config):** `RATE_LIMIT_PER_IP` (default `20/15m`) y `RATE_LIMIT_PER_EMAIL` (default `5/15m`), con el formato `<intentos>/<ventana>`. La spec sólo dice que los umbrales vienen de config. Los defaults y el formato son míos.
- **Abierto (deploy):** `SetTrustedProxies(nil)`. La IP es la del peer de la conexión, para que un cliente no elija su IP con `X-Forwarded-For`. Detrás de un reverse proxy todos los clientes compartirían la cuota por IP. Para eso haría falta configurar los proxies de confianza, que hoy no se puede. Tampoco se agrupan las IPv6 por /64.
- No se limitan verify-email ni reset-password, porque sus tokens tienen 256 bits. Refresh tampoco.
- Harness: `e2e.WithRateLimits(perIP, perEmail)` arma el server con el limiter real y umbrales bajos. El default es el mismo limiter con `e2e.Unlimited`, en vez de un fake permisivo, para que el wiring real corra en todos los tests. Para inyectar otra implementación está `bootstrap.Options.RateLimiter`. El harness no lo expone, porque ningún test lo necesitó.
- `e2e.Response` ahora expone `Header`.
- Tests en `test/e2e/rate_limit_test.go`. Están comprobados con mutaciones: sin normalizar el email, sin clave por email, con `Retry-After` en 0, sin reiniciar la ventana, sin contar intentos y con un `retryAfter` fijo, falla el test correspondiente.
