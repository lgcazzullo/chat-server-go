# Spec: Identidad (registro, verificación, Sesiones y recuperación)

Status: ready-for-agent

## Problem Statement

Hoy no hay forma de que una persona se convierta en Usuario del chat ni de que el sistema sepa quién está detrás de cada pedido. Sin identidad no se pueden aplicar las reglas centrales del producto: sólo los Usuarios registrados chatean y sólo con sus amigos. Además, la persona necesita usar el chat desde varios dispositivos, cerrar el acceso de un dispositivo perdido y recuperar el acceso si olvida su password, sin que nadie pueda averiguar qué emails están registrados.

## Solution

Una API HTTP de identidad que permite:

- registrarse con Email de acceso, Username y password;
- confirmar el email con un token enviado por mail;
- iniciar una Sesión por dispositivo, que entrega un token de acceso de vida corta y un refresh token rotativo;
- renovar, cerrar una Sesión o cerrar todas;
- cambiar la password o recuperarla por email;
- consultar el propio perfil y resolver un Username público.

Ninguna respuesta revela si un email está registrado. Los intentos abusivos se limitan.

## User Stories

### Registro
1. Como visitante, quiero registrarme con email, username y password, para convertirme en Usuario.
2. Como visitante, quiero que mi email se trate sin distinguir mayúsculas (`Ana@X.com` = `ana@x.com`), para no terminar con dos cuentas por error de tipeo.
3. Como visitante, quiero saber de inmediato si mi username no cumple el formato (3–20 caracteres `[a-z0-9_]`), para corregirlo antes de enviar.
4. Como visitante, quiero que mi username se guarde en minúsculas, para que nadie pueda registrar una variante con otras mayúsculas.
5. Como visitante, quiero saber si el username que elegí ya está tomado, para elegir otro. Los usernames son públicos, así que decirlo no filtra nada.
6. Como visitante, quiero que se rechacen los usernames reservados (`admin`, `system`, …), para que nadie se haga pasar por el sistema.
7. Como visitante, quiero saber si mi password no cumple la política (8–128 caracteres), para elegir una válida.
8. Como visitante que se registra con un email ya usado, quiero recibir la misma respuesta que cualquier registro, para que un tercero no pueda saber qué emails existen.
9. Como dueño de un email ya registrado, quiero recibir un aviso por mail cuando alguien intenta registrarse con mi email, para enterarme de intentos sospechosos.
10. Como Usuario, quiero que mi username sea inmutable, para que nadie pueda heredar mi identidad pública más adelante.

### Verificación de email
11. Como Usuario recién registrado, quiero recibir un mail con un token de verificación, para confirmar que el email es mío.
12. Como Usuario, quiero confirmar mi email presentando ese token, para poder iniciar Sesión.
13. Como Usuario, quiero que el token de verificación venza a las 24 h, para que un mail viejo filtrado no sirva.
14. Como Usuario, quiero que el token de verificación sirva una sola vez, para que no se pueda reutilizar.
15. Como Usuario, quiero pedir que se reenvíe la verificación, por si el mail no llegó o venció.
16. Como visitante, quiero que pedir un reenvío responda igual exista o no el email, para que no sirva para averiguar qué emails están registrados.
17. Como Usuario, quiero que un reenvío invalide los tokens de verificación anteriores, para que sólo el último sea válido.

### Inicio de Sesión
18. Como Usuario verificado, quiero iniciar Sesión con email y password, para obtener acceso a la API.
19. Como Usuario, quiero que cada inicio de Sesión cree una Sesión independiente, para usar varios dispositivos a la vez.
20. Como Usuario, quiero recibir un token de acceso de unos 15 minutos y un refresh token, para que, si me roban el token de acceso, sirva poco tiempo.
21. Como visitante, quiero que un email inexistente, una password incorrecta o un email sin verificar den exactamente el mismo error, para que nadie pueda deducir el estado de una cuenta.
22. Como Usuario, quiero que el login no distinga mayúsculas en el email, para no fallar por cómo lo tipeé.

### Renovación y revocación
23. Como cliente, quiero canjear el refresh token por un par nuevo antes de que venza el token de acceso, para mantener la Sesión sin pedir la password otra vez.
24. Como Usuario, quiero que cada renovación invalide el refresh token anterior (rotación), para que uno robado tenga una vida útil mínima.
25. Como Usuario, quiero que si alguien presenta un refresh token ya usado se revoque toda esa Sesión, para cortar el acceso a un atacante que lo copió.
26. Como Usuario, quiero cerrar la Sesión actual, para dejar de tener acceso desde este dispositivo.
27. Como Usuario, quiero cerrar todas mis Sesiones, para echar a cualquier dispositivo perdido o comprometido.
28. Como Usuario, quiero que cerrar una Sesión no afecte a las demás, para no desloguear mis otros dispositivos.
29. Como Usuario, quiero que el refresh token de una Sesión revocada deje de funcionar, para que la revocación sea efectiva.
30. Como cliente, quiero que un token de acceso vencido sea rechazado con un error claro, para saber que tengo que renovarlo.

### Cambio y recuperación de password
31. Como Usuario con Sesión, quiero cambiar mi password presentando la actual, para mantener mi cuenta segura.
32. Como Usuario, quiero que cambiar la password revoque todas mis Sesiones, para expulsar a quien pudiera conocer la anterior.
33. Como Usuario que olvidó su password, quiero pedir un mail de recuperación con mi email, para recuperar el acceso.
34. Como visitante, quiero que pedir la recuperación responda igual exista o no el email, para que no sirva para averiguar qué emails están registrados.
35. Como Usuario, quiero que el token de recuperación venza en 1 h y sirva una sola vez, para reducir el riesgo si el mail se filtra.
36. Como Usuario, quiero definir una nueva password con el token de recuperación, y que eso revoque todas mis Sesiones.
37. Como Usuario cuyo email no estaba verificado, quiero que completar la recuperación también verifique mi email, ya que probé que controlo el buzón.
38. Como Usuario, quiero que después de recuperar la password la anterior deje de funcionar.

### Perfil
39. Como Usuario con Sesión, quiero consultar mi propio perfil (id, username, email), para que el cliente me muestre mis datos.
40. Como Usuario con Sesión, quiero resolver otro Usuario por su Username y obtener sólo datos públicos (id, username), para después poder enviarle una Solicitud de amistad.
41. Como Usuario, quiero que nadie pueda ver mi Email de acceso a través de mi perfil público.
42. Como Usuario, quiero que buscar un username inexistente o con otras mayúsculas se resuelva de forma consistente (búsqueda sin distinguir mayúsculas; 404 si no existe).

### Abuso
43. Como operador, quiero limitar los intentos de login, registro, reenvío y recuperación, por IP y por email, para frenar la fuerza bruta y el spam de mails.
44. Como cliente limitado, quiero recibir un 429 con `Retry-After`, para saber cuándo reintentar.

### Operación
45. Como desarrollador, quiero que los errores tengan códigos estables, para que los clientes y los tests no dependan del texto.
46. Como desarrollador, quiero que el server se pueda construir con un reloj, un mailer y un rate limiter reemplazables, para probar las expiraciones y los mails sin esperas reales.

## Implementation Decisions

Respeta los ADR-0001 a 0005, el ADR-0011 y el ADR-0012.

### Módulos

**Feature `identity`**, organizada en `domain`, `app` y `adapters`.

- `domain` concentra:
  - el Usuario, con su estado (`active`, reservado para la baja futura);
  - los value objects `Email` y `Username`, que normalizan y validan, incluida la lista de reservados;
  - la política de password;
  - la Sesión y su familia de refresh tokens;
  - los tokens de un solo uso (verificación y recuperación);
  - errores tipados.

  No importa nada de infraestructura.
- `app` expone casos de uso de interfaz chica: `Register`, `VerifyEmail`, `ResendVerification`, `Login`, `Refresh`, `Logout`, `LogoutAll`, `ChangePassword`, `ForgotPassword`, `ResetPassword`, `GetMe`, `LookupByUsername`. Declara los puertos que consume:
  - `UserRepository`
  - `SessionRepository`
  - `OneTimeTokenRepository`
  - `PasswordHasher`
  - `AccessTokenIssuer` (emitir y verificar)
  - `Mailer`
  - `RateLimiter`
  - `EventPublisher`
  - `Clock` e `IDGenerator`, que vienen de `shared`
- `adapters/http`: handlers Gin, un middleware de autenticación Bearer y la traducción de errores de dominio a códigos HTTP.
- `adapters/pg`: repositorios con sqlc y transacciones donde haga falta, por ejemplo para rotar el refresh token.

**Paquetes compartidos.**

- `shared`: `UserID` y `SessionID` (UUIDv7), y los puertos `Clock`, `IDGenerator` y `EventPublisher` junto con su evento `SessionRevoked`.
- `platform`: config, pool pgx, firma JWT (HS256 con secreto de config; claims `sub`=UserID, `sid`=SessionID, `exp`), hasher argon2id y migraciones goose embebidas.
- `bootstrap` (composition root, ver ADR-0001): arma el wiring con una función de construcción que acepta overrides de `Clock`, `Mailer` y `RateLimiter`. La usan tanto `cmd/server` como el harness e2e.

### Modelo de datos (conceptual)

- **users**:
  - `id` (UUIDv7)
  - `email` (normalizado, UNIQUE)
  - `username` (normalizado, UNIQUE)
  - `password_hash`
  - `email_verified_at` (nullable)
  - `status`
  - `created_at`
- **sessions**:
  - `id`
  - `user_id`
  - `created_at`
  - `revoked_at` (nullable)
  - `revoke_reason`
  - `user_agent` / `ip` (informativos)
- **refresh_tokens**:
  - `token_hash` (UNIQUE)
  - `session_id`
  - `issued_at`
  - `expires_at`
  - `used_at` (nullable)

  Presentar un token con `used_at` ya cargado se trata como reuso y revoca la Sesión.
- **one_time_tokens**:
  - `token_hash` (UNIQUE)
  - `user_id`
  - `purpose` (`verify_email` | `reset_password`)
  - `expires_at`
  - `used_at`

  Al emitir uno nuevo se invalidan los vigentes del mismo propósito.

Los tokens opacos (refresh, verificación, recuperación) se generan con 32 bytes aleatorios, se entregan en base64url y se guardan como SHA-256.

### Vencimientos y límites
- Token de acceso: 15 min.
- Refresh token: 30 días de inactividad. Cada rotación emite uno nuevo con un vencimiento nuevo.
- Verificación: 24 h. Recuperación: 1 h.

### Contrato HTTP (JSON)

| Método y ruta | Auth | Body | Éxito |
|---|---|---|---|
| POST `/auth/register` | — | `email, username, password` | 202 |
| POST `/auth/verify-email` | — | `token` | 204 |
| POST `/auth/resend-verification` | — | `email` | 202 |
| POST `/auth/login` | — | `email, password` | 200 `{access_token, refresh_token, token_type:"Bearer", expires_in, session_id}` |
| POST `/auth/refresh` | — | `refresh_token` | 200, misma forma que login |
| POST `/auth/logout` | Bearer | — | 204 |
| POST `/auth/logout-all` | Bearer | — | 204 |
| POST `/auth/change-password` | Bearer | `current_password, new_password` | 204 |
| POST `/auth/forgot-password` | — | `email` | 202 |
| POST `/auth/reset-password` | — | `token, new_password` | 204 |
| GET `/me` | Bearer | — | 200 `{id, username, email}` |
| GET `/users/:username` | Bearer | — | 200 `{id, username}` |

Los errores responden `{"error":{"code","message"}}`. Códigos estables:

| Código | Status | Cuándo |
|---|---|---|
| `validation_error` | 400 | Se suma `details` por campo. |
| `username_taken` | 409 | El username ya existe. |
| `username_reserved` | 400 | El username está en la lista de reservados. |
| `invalid_credentials` | 401 | Email inexistente, password incorrecta o email sin verificar: siempre el mismo error. |
| `invalid_token` | 400 | Verificación o recuperación con token inexistente, vencido o usado. |
| `invalid_refresh_token` | 401 | Refresh inexistente, vencido, reusado o de una Sesión revocada. |
| `unauthorized` | 401 | Falta el Bearer o es inválido o está vencido. |
| `not_found` | 404 | No existe el recurso. |
| `payload_too_large` | 413 | El body supera el límite (64 KiB). |
| `rate_limited` | 429 | Se acompaña del header `Retry-After`. |
| `database_unavailable` | 503 | `/healthz` no logra hacer ping a la DB. |
| `internal` | 500 | Error no previsto; el detalle sólo va al log. |

### Reglas de interacción
- El register con un email existente responde 202. No crea nada y envía al dueño un mail de aviso. El chequeo del username tomado ocurre antes, así que un username tomado sí devuelve 409.
- Todo register exitoso envía el mail de verificación.
- El login exige email verificado. Si falta, responde `invalid_credentials`. Para que el tiempo de respuesta no delate si el email existe, cuando el email no existe se hashea igual contra un hash ficticio.
- Rotar un refresh token es transaccional: se marca `used_at` en el actual y se emite uno nuevo en la misma Sesión.
- Toda revocación de Sesiones (logout, logout-all, reuso, change-password, reset-password) publica un `SessionRevoked{SessionID, UserID}` por `EventPublisher`. En esta spec nadie lo consume todavía; lo usará Mensajería.
- El token de acceso no se consulta contra la DB: después de un logout sigue siendo válido hasta que vence (como máximo 15 min). La revocación inmediata de los sockets llega por evento.
- `RateLimiter` aplica a register, login, resend-verification y forgot-password, con clave por IP y por email normalizado. Los umbrales vienen de config y la implementación es in-memory.

## Testing Decisions

- **Un único seam: el driver e2e por actor**, contra el server in-process (`httptest.Server`, wiring real, Postgres real en contenedor, una DB clonada de un template por test, `t.Parallel()`). Todos los criterios de aceptación de las User Stories se verifican ahí.
- Los tests verifican sólo comportamiento observable: status, `error.code`, cuerpo de respuesta y mails capturados. No consultan tablas ni internals. Los asserts de error comparan `code`, nunca `message`.
- El wiring se prepara así:
  - `FakeClock`, avanzable, para las expiraciones: token de acceso a +16 min, verificación a +25 h, recuperación a +61 min.
  - `FakeMailer`, que captura por destinatario y de donde el driver extrae los tokens.
  - `RateLimiter` permisivo por defecto; los tests de rate limiting lo construyen con umbrales bajos.
- El driver ofrece primitivas de alto nivel (`Register`, `VerifyFromMail`, `Login`, `RegisterVerified`, `Refresh`, `Logout`, `LogoutAll`, `ChangePassword`, `ForgotPassword`, `ResetFromMail`, `Me`, `Lookup`) y, para los tests de contrato, un escape a HTTP crudo.
- Para que los tests de anti-enumeración sean concluyentes, comparan status y cuerpo completos de un email existente y de uno inexistente.
- Sin prior art: el repo está vacío. Este harness (`e2e.New(t)`) es la base que reutilizarán Amistad y Mensajería.
- Los tests unitarios de `Email`, `Username` y política de password están permitidos como apoyo, pero no son parte del contrato de esta spec.
- El smoke test de caja negra del binario (ADR-0011) recorre registro → verificación → login → `/me` usando un mailer configurable. Si queda complejo, puede ir en un ticket aparte.

## Out of Scope

- Amistad, Mensajería, Ticket de conexión y WebSocket (specs aparte).
- Baja de cuenta, cambio de username y cambio de email.
- OAuth o login social, MFA y modo cookie para SPA.
- Rate limiting distribuido y el proveedor real de email (SMTP o API). En v1 el adapter real puede limitarse a loguear el mail.
- Listado de Sesiones activas por dispositivo.
- Revocación inmediata del token de acceso (se acepta la ventana de hasta 15 min).

## Further Notes

- Decisiones tomadas al sintetizar que no salieron del grilling, para confirmar en la revisión:
  - política de password de 8–128 caracteres;
  - 409 explícito para username tomado;
  - refresh con 30 días de inactividad;
  - el reset también verifica el email;
  - el reenvío invalida los tokens anteriores;
  - JWT HS256.
- El evento `SessionRevoked` queda publicado pero sin consumidor hasta la spec de Mensajería.
- Glosario: Usuario, Username, Email de acceso, Verificación de email, Sesión, Recuperación de password (ver `GLOSSARY.md`).
