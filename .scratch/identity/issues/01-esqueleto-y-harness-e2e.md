# 01: Esqueleto ejecutable y harness e2e

**What to build:** un server que arranca, se conecta a Postgres, aplica sus migraciones embebidas y responde `GET /healthz` con un ping real a la DB. Junto con eso, el harness con el que se escribirán todos los e2e de Identidad. Es el prefactor que deja fácil cada ticket siguiente (ver spec `.scratch/identity/spec.md`, ADR-0001, ADR-0011, ADR-0012).

Alcance:
- Layout por feature y capas, con `shared` (UserID/SessionID UUIDv7, `Clock`, `IDGenerator`, `EventPublisher` in-memory) y `platform` (config, pool pgx, goose).
- Una función de construcción del server que acepta overrides de `Clock`, `Mailer` y `RateLimiter`. La usan tanto el binario como los tests.
- Sobre de errores HTTP `{"error":{"code","message"}}` y traducción centralizada de errores de dominio a status.
- Harness `e2e.New(t)`:
  - un contenedor Postgres por corrida;
  - una DB template migrada una sola vez;
  - una DB clonada por test;
  - server in-process;
  - `FakeClock` avanzable;
  - `FakeMailer` que captura mails por destinatario.
- Test de arquitectura: una feature no puede importar otra, y `domain` no puede importar `app` ni `adapters`.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [x] `go build ./...` y `go vet ./...` pasan.
- [x] Un e2e con `e2e.New(t)` llama a `/healthz` y recibe 200 tras hacer ping a la DB.
- [x] Dos e2e con `t.Parallel()` corren en DBs distintas sin interferirse.
- [x] Una ruta inexistente devuelve 404 con el sobre de error estándar (`code: not_found`).
- [x] El test de arquitectura falla si se introduce un import entre features (verificado a mano una vez) y pasa en el estado actual.
- [x] El binario arranca con la config por variables de entorno y aplica las migraciones al iniciar.

## Comments

**Implementado.** Notas sobre lo que difiere del alcance original:

- El composition root vive en `internal/bootstrap` y no en `cmd/server`, porque el harness no puede importar un paquete `main`. Quedó registrado en ADR-0001.
- Postgres de los e2e: se usa `E2E_DATABASE_URL` si está definida; si no, testcontainers. Quedó registrado en ADR-0011.
- Se difirieron hasta tener un consumidor real, y quedaron anotados en esos tickets:
  - `UserID`, `IDGenerator`, el puerto `Mailer` y `FakeMailer` → 02 (`SessionID` llega con la Sesión en 03);
  - `EventPublisher` → 04;
  - el override de `RateLimiter` → 09.
- Códigos de error nuevos: `database_unavailable` (503) e `internal` (500). Quedaron agregados a la spec.
- El test de arquitectura también prohíbe que `domain` importe `platform` o librerías de infraestructura, que `shared` importe otros paquetes internos y que una feature importe `bootstrap`.
