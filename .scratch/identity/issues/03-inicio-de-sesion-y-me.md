# 03: Inicio de Sesión y `/me`

**What to build:** un Usuario verificado inicia Sesión con email y password. Recibe un token de acceso de 15 min y un refresh token, y con el Bearer consulta su perfil. Cada login crea una Sesión independiente (ADR-0004, ADR-0005; historias 18–22, 30, 39 de la spec).

**Blocked by:** 02

**Status:** ready-for-agent

- [x] `POST /auth/login` con credenciales válidas y email verificado → 200 `{access_token, refresh_token, token_type:"Bearer", expires_in, session_id}`.
- [x] El login no distingue mayúsculas en el email.
- [x] Email inexistente, password incorrecta y email sin verificar → 401 `invalid_credentials`, con cuerpos idénticos entre sí.
- [x] Un email inexistente también ejecuta un hash ficticio, para que el tiempo de respuesta no delate si el email existe.
- [x] Dos logins del mismo Usuario devuelven `session_id` distintos y ambos tokens funcionan.
- [x] `GET /me` con Bearer válido → 200 `{id, username, email}`. Sin Bearer o con uno malformado → 401 `unauthorized`.
- [x] Con el FakeClock 16 min después del login, `GET /me` → 401 `unauthorized`.
- [x] El middleware Bearer deja UserID y SessionID disponibles para los handlers (`SessionID` UUIDv7 se agrega a `shared` en este ticket).
- [x] El driver e2e expone `Login`, `RegisterVerified(username)`, `Me`.
- [x] El driver pasa a ser por actor (ADR-0011): `RegisterVerified` devuelve un handle de Usuario que guarda su Sesión (`alice.Me()`), y las acciones de alto nivel verifican el status dentro del driver, así los tests de journey no dependen del wire format. Las acciones de `Register`/`VerifyFromMail`/`ResendVerification` del ticket 02 se adaptan a esa forma; los tests de contrato siguen usando respuestas crudas.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- Login con un email mal formado → 400 `validation_error` (criterio de ADR-0005 para pedidos mal formados). Un email bien formado pero inexistente → 401 `invalid_credentials`.
- Login sin distinguir caso: el email se normaliza con `domain.ParseEmail`, igual que en register.
- Anti-enumeración por timing: un email desconocido verifica la password contra un hash ficticio, calculado al construir el servicio con el mismo hasher (mismos parámetros de costo). Un email sin verificar también verifica la password antes de responder `invalid_credentials`. No hay test de timing: no se puede afirmar de forma estable en e2e.
- JWT en `internal/platform/jwt` con `golang-jwt/jwt/v5`: HS256 fijado (sin confusión de algoritmo), `exp` obligatorio, claims `sub` y `sid`, hora del `Clock` inyectado.
- **Config nueva:** `JWT_SECRET` es obligatorio y tiene que tener al menos 32 bytes. `bootstrap.New(pool, Secrets, Options)` ahora devuelve `(http.Handler, error)`. El harness usa un secreto fijo de test.
- `POST /auth/login` crea la Sesión y su primer refresh token (SHA-256, 30 días) en una sola transacción. Migración `00003`: `sessions` (`revoked_at`, `revoke_reason`) y `refresh_tokens` (`used_at`), que van a usar 04 y 05.
- **Diferido:** las columnas informativas `user_agent` / `ip` de `sessions` (modelo de datos de la spec) no se agregaron: ningún ticket las pide todavía.
- Middleware Bearer: acepta `Bearer <token>` (esquema sin distinguir mayúsculas) y deja un `app.Principal{UserID, SessionID}` en el contexto Gin. Hoy vive en `identity/adapters/http`; cuando otra feature lo necesite habrá que moverlo o exponerlo.
- Si `/me` recibe un token válido de un Usuario que ya no existe, responde 401 `unauthorized`.
- Driver por actor (`test/e2e/driver`):
  - Las acciones de alto nivel (`Register`, `VerifyFromMail`, `ResendVerification`, `Login`, `RegisterVerified`, `User.Me`, `User.Login`) verifican el status adentro.
  - `d.API.*` devuelve respuestas crudas para los tests de contrato.
  - `User.Login()` abre otra Sesión del mismo Usuario, como desde otro dispositivo.
  - Los tests del 02 se adaptaron a esta forma.
- Agregado tras la revisión: todo body tiene un tope de 64 KiB (`httpx.LimitBody`, global en bootstrap). Si se supera, responde 413 `payload_too_large`, un código nuevo que ya figura en la tabla de la spec. El login rechaza sin hashear una password fuera de la política (8–128) con `invalid_credentials`, la misma respuesta que una password incorrecta. Así nadie puede ocupar los turnos del hasher con passwords enormes.
