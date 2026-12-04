# 02: Registro y Verificación de email

**What to build:** un visitante se registra con Email de acceso, Username y password, recibe un mail con token de verificación y confirma su email. Puede pedir un reenvío. Ninguna respuesta revela si un email ya existe (ADR-0002, ADR-0005; historias 1–17 de la spec).

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] `POST /auth/register` válido → 202, y el FakeMailer recibe un mail de verificación con su token.
- [ ] El email se normaliza a minúsculas: registrar `Ana@X.com` y después `ana@x.com` cuenta como el mismo email.
- [ ] Username fuera de 3–20 `[a-z0-9_]` → 400 `validation_error` con `details`. Username reservado → 400 `username_reserved`. Username tomado (sin distinguir mayúsculas) → 409 `username_taken`. El username se guarda en minúsculas.
- [ ] Password fuera de 8–128 caracteres → 400 `validation_error`.
- [ ] Register con un email ya registrado → 202 con un cuerpo idéntico al de un registro nuevo. No crea un segundo Usuario y el dueño recibe un mail de aviso.
- [ ] `POST /auth/verify-email` con token válido → 204. Reusarlo → 400 `invalid_token`. Usarlo con el FakeClock 25 h después → 400 `invalid_token`.
- [ ] `POST /auth/resend-verification` → 202 tanto para un email existente como para uno inexistente, con cuerpos idénticos. El token anterior queda invalidado y sólo funciona el último.
- [ ] El driver e2e expone `Register`, `VerifyFromMail`, `ResendVerification`, en `test/e2e/driver` (primer ticket del driver tipado por actor, ADR-0011).
- [ ] Infraestructura diferida desde 01: `UserID` (UUIDv7) e `IDGenerator` en `shared`; puerto `Mailer` con override en `bootstrap.Options`; `FakeMailer` en el harness que captura mails por destinatario.
