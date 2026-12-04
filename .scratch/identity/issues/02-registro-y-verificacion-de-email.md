# 02: Registro y Verificación de email

**What to build:** un visitante se registra con Email de acceso, Username y password, recibe un mail con token de verificación y confirma su email. Puede pedir un reenvío. Ninguna respuesta revela si un email ya existe (ADR-0002, ADR-0005; historias 1–17 de la spec).

**Blocked by:** 01

**Status:** ready-for-agent

- [x] `POST /auth/register` válido → 202, y el FakeMailer recibe un mail de verificación con su token.
- [x] El email se normaliza a minúsculas: registrar `Ana@X.com` y después `ana@x.com` cuenta como el mismo email.
- [x] Username fuera de 3–20 `[a-z0-9_]` → 400 `validation_error` con `details`. Username reservado → 400 `username_reserved`. Username tomado (sin distinguir mayúsculas) → 409 `username_taken`. El username se guarda en minúsculas.
- [x] Password fuera de 8–128 caracteres → 400 `validation_error`.
- [x] Register con un email ya registrado → 202 con un cuerpo idéntico al de un registro nuevo. No crea un segundo Usuario y el dueño recibe un mail de aviso.
- [x] `POST /auth/verify-email` con token válido → 204. Reusarlo → 400 `invalid_token`. Usarlo con el FakeClock 25 h después → 400 `invalid_token`.
- [x] `POST /auth/resend-verification` → 202 tanto para un email existente como para uno inexistente, con cuerpos idénticos. El token anterior queda invalidado y sólo funciona el último.
- [x] El driver e2e expone `Register`, `VerifyFromMail`, `ResendVerification`, en `test/e2e/driver` (primer ticket del driver tipado por actor, ADR-0011).
- [x] Infraestructura diferida desde 01: `UserID` (UUIDv7) e `IDGenerator` en `shared`; puerto `Mailer` con override en `bootstrap.Options`; `FakeMailer` en el harness que captura mails por destinatario.

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- `POST /auth/resend-verification` con un email mal formado responde 400 `validation_error`. **Decidido:** se mantiene y ADR-0005 quedó aclarado (202 para todo pedido bien formado, 400 para uno mal formado).
- Si se pide reenvío para un email ya verificado, responde 202 y no manda nada.
- Los 202 de register y resend devuelven el mismo cuerpo, `{"status":"accepted"}`.
- Al emitir un token nuevo, los anteriores del mismo propósito se **borran** en lugar de marcarse como usados.
- Atomicidad:
  - el Usuario y su primer token de verificación se crean en una sola transacción;
  - consumir el token y marcar el email verificado también van en una sola transacción.
- Timing: los dos caminos de register (email nuevo o existente) hashean la password, pero el camino nuevo también inserta filas, así que no tardan exactamente lo mismo. El rate limiting (09) mitiga esto.
- Timing de resend: un email registrado sin verificar reemplaza el token y manda mail; uno desconocido o verificado solo hace el SELECT, así que tarda menos. Misma fuga y misma mitigación (09) que en register. Igualarlos del todo pide sacar el trabajo del request (envío asíncrono u outbox).
- El mail se manda después de commitear y es best-effort: si falla, se loguea y el request responde igual (202). El Usuario se recupera con resend-verification.
- Reemplazar el token de un Usuario bloquea su fila (`SELECT ... FOR UPDATE`), así dos resends concurrentes no dejan dos tokens válidos.
- `LogMailer`, el mailer de producción en v1, loguea el token en claro: el log hace de buzón mientras no haya un proveedor real.
- El hasher argon2id corre como máximo `GOMAXPROCS` hashes a la vez (19 MiB cada uno); el resto espera su turno o abandona si el request se cancela.
- Un username con espacios alrededor se rechaza (`validation_error`) en vez de recortarse.
- Ports:
  - `Mailer.Send(Mail{To, Kind, Token})` está en `identity/app`.
  - `FakeMailer` vive en `test/e2e`.
  - `bootstrap.Options.Mailer` es el override.
- Driver (`test/e2e/driver`):
  - es por server y devuelve `*e2e.Response`, así que los tests todavía comparan status HTTP;
  - **Decidido:** los handles por actor (`alice := d.RegisterVerified("alice")`) llegan con login en 03, cuando un actor tiene estado propio (su Sesión). Quedó como criterio en el ticket 03.
- `sqlc.yaml` está en la raíz y el código generado en `internal/identity/adapters/pg/sqlcgen`. Para regenerarlo: `sqlc generate`.
