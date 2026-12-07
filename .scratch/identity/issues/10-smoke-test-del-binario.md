# 10: Smoke test de caja negra del binario

**What to build:** en CI, un test compila el binario real, lo levanta con su config contra Postgres y recorre por HTTP: registro → verificación → login → `/me`. Valida lo que los e2e in-process no cubren: config, arranque, migraciones y reloj real (ADR-0011).

**Blocked by:** 03

**Status:** ready-for-agent

- [x] El mailer se puede configurar para que el test obtenga el token de verificación sin inspeccionar internals. Por ejemplo, un adapter que escribe los mails a un directorio o los loguea en un formato parseable.
- [x] El test compila y arranca el binario con variables de entorno, espera a que `/healthz` responda 200 y completa el journey con éxito.
- [x] El test queda separado de la suite in-process (build tag o target propio) y está documentado cómo correrlo.
- [x] El binario se detiene limpiamente al finalizar (sin procesos huérfanos).

## Comments

**Implementado.** Decisiones y desvíos a revisar:

- **Mailer:** con `MAIL_DIR` definida, el server escribe cada mail en ese directorio como un archivo JSON `{"to","kind","token"}` (adapter `identity/adapters/mail.FileMailer`). Si no está definida, sigue el `LogMailer`. Cada archivo se escribe con un nombre temporal y después se renombra, así nunca se lee un mail a medias. Ordenar por nombre da el orden de envío (timestamp + secuencia). El directorio se crea al arrancar: si no se puede crear, el server no arranca. La elección vive en `bootstrap` (`Options.MailDir`), no en `main` (ADR-0001). Tiene test unitario propio (`file_test.go`).
- **Smoke test:** `test/smoke/smoke_test.go`, detrás del build tag `smoke`; se corre con `make test-smoke`.
  - Compila `cmd/server` con `go build` (no `go run`, para que no quede un proceso intermedio) y lo levanta con un entorno explícito (`HTTP_ADDR` en un puerto libre de loopback, `DATABASE_URL`, `JWT_SECRET`, `MAIL_DIR`). No hereda nada del entorno ni del `.env`.
  - Usa una DB vacía, así las migraciones de arranque corren de verdad. Espera a que `/healthz` responda 200 (hasta 60 s) y falla enseguida si el proceso termina antes.
  - Recorre register → verify-email (token leído de `MAIL_DIR`) → login → `/me`.
  - Al terminar le manda SIGTERM y exige exit code 0 en menos de 15 s; si no, lo mata y falla. Lo verifiqué con un mutante de `main` que sale con error al apagarse: el test falla.
  - En Linux, `Pdeathsig: SIGKILL` mata el binario aunque `go test` muera sin correr los cleanups (timeout, Ctrl-C, job cancelado).
  - El journey sólo va por HTTP: ADR-0011 dice "HTTP y WS", pero WS todavía no existe. Habrá que extenderlo cuando exista.
- **CI:** `make check` ahora corre también `make test-smoke` (el workflow sólo corre `make check`), y `make vet`/`make check` vetean con `-tags smoke`. Esto levanta un segundo contenedor de Postgres en CI. `make test` sigue sin incluir el smoke test.
- **Refactor:** la provisión de Postgres del harness e2e (servidor de `E2E_DATABASE_URL` o testcontainers, crear y borrar DBs) pasó a `test/internal/pgtest`, compartido por e2e y smoke. El comportamiento no cambió.
- **Abierto:** el smoke test también usa `E2E_DATABASE_URL`, cuyo nombre ya no describe todo su alcance. No la renombré para no romper `.env` existentes.
- **Abierto:** `freeAddr` libera el puerto antes de que el binario lo tome. Es una carrera mínima; la alternativa (que el server informe el puerto real) cambia el binario y no la hice.
