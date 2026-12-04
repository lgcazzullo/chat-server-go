# 03: Inicio de Sesión y `/me`

**What to build:** un Usuario verificado inicia Sesión con email y password. Recibe un token de acceso de 15 min y un refresh token, y con el Bearer consulta su perfil. Cada login crea una Sesión independiente (ADR-0004, ADR-0005; historias 18–22, 30, 39 de la spec).

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] `POST /auth/login` con credenciales válidas y email verificado → 200 `{access_token, refresh_token, token_type:"Bearer", expires_in, session_id}`.
- [ ] El login no distingue mayúsculas en el email.
- [ ] Email inexistente, password incorrecta y email sin verificar → 401 `invalid_credentials`, con cuerpos idénticos entre sí.
- [ ] Un email inexistente también ejecuta un hash ficticio, para que el tiempo de respuesta no delate si el email existe.
- [ ] Dos logins del mismo Usuario devuelven `session_id` distintos y ambos tokens funcionan.
- [ ] `GET /me` con Bearer válido → 200 `{id, username, email}`. Sin Bearer o con uno malformado → 401 `unauthorized`.
- [ ] Con el FakeClock 16 min después del login, `GET /me` → 401 `unauthorized`.
- [ ] El middleware Bearer deja UserID y SessionID disponibles para los handlers (`SessionID` UUIDv7 se agrega a `shared` en este ticket).
- [ ] El driver e2e expone `Login`, `RegisterVerified(username)`, `Me`.
- [ ] El driver pasa a ser por actor (ADR-0011): `RegisterVerified` devuelve un handle de Usuario que guarda su Sesión (`alice.Me()`), y las acciones de alto nivel verifican el status dentro del driver, así los tests de journey no dependen del wire format. Las acciones de `Register`/`VerifyFromMail`/`ResendVerification` del ticket 02 se adaptan a esa forma; los tests de contrato siguen usando respuestas crudas.
