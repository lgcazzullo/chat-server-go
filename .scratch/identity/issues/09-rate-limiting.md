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

- Puerto `app.RateLimiter`, en `identity/app/ports.go`: `Allow(now, keys...) (retryAfter, ok)` y `Refund(now, keys...)`. Cada `RateLimitKey` es `{Action, Scope (ip|email), Value}`. Recibe `now` del `Clock` del servicio, así el `FakeClock` también mueve las ventanas. Si alguna clave no tiene cuota, no se cuenta ninguna: un intento rechazado no gasta la cuota de la otra clave.
- Adapter `identity/adapters/ratelimit.InMemory` con ventana fija por clave. La ventana arranca en el primer intento. Las ventanas vencidas se barren cada tanto, como mucho una vez por ventana. En el borde entre dos ventanas pueden pasar hasta 2× el límite.
- El servicio controla el límite (`countAttempt`) después de validar el formato y antes de cualquier consulta a la DB. Así el 429 es igual exista o no el email. Los pedidos mal formados (400) no gastan cuota, porque no hashean ni mandan mails.
- `Retry-After` va en segundos enteros, redondeado hacia arriba y como mínimo 1.
- **Abierto:** cada flujo (register, login, resend-verification, forgot-password) tiene su propia cuota por IP y por email. La spec no dice si la cuota se comparte entre flujos.
- **Resuelto:** en login, la cuota por email cuenta sólo los intentos fallidos y la cuota por IP cuenta todos. El intento por email se cuenta antes de verificar la password y se devuelve (`Refund`) si el login sale bien, así una ráfaga concurrente no se cuela antes del primer fallo. No abre enumeración: un email desconocido o sin verificar siempre falla, igual que una password incorrecta.
- **Agregado:** reset-password se limita sólo por IP (no hay email). Hashea la password nueva antes de buscar el token, así que sin límite cualquiera podía gastar CPU y memoria con tokens inventados.
- **Abierto (config):** `RATE_LIMIT_PER_IP` (default `20/15m`) y `RATE_LIMIT_PER_EMAIL` (default `5/15m`), con el formato `<intentos>/<ventana>`. La spec sólo dice que los umbrales vienen de config. Los defaults y el formato son míos.
- **Resuelto (deploy):** `TRUSTED_PROXIES`, una lista de IPs y CIDRs separados por comas, vacía por defecto. Sólo se cree el `X-Forwarded-For` de esos peers; si no, la IP es la del peer de la conexión. Las IPv6 se cuentan por su /64.
- No se limitan verify-email ni refresh: no hashean y sus tokens tienen 256 bits.
- Harness: `e2e.WithRateLimits(perIP, perEmail)` arma el server con el limiter real y umbrales bajos. El default es el mismo limiter con `e2e.Unlimited`, en vez de un fake permisivo, para que el wiring real corra en todos los tests. Para inyectar otra implementación está `bootstrap.Options.RateLimiter`. El harness no lo expone, porque ningún test lo necesitó.
- `e2e.Response` ahora expone `Header`. `e2e.WithTrustedProxies(cidrs...)`, `H.PostForwardedFor` y `API.LoginForwardedFor` sirven para los tests de proxies.
- Tests en `test/e2e/rate_limit_test.go`. Están comprobados con mutaciones: sin normalizar el email, sin clave por email, con `Retry-After` en 0, sin reiniciar la ventana, sin contar intentos, con un `retryAfter` fijo, sin `Refund`, con IPv6 por /128 y sin proxies de confianza, falla el test correspondiente.
