# 10: Smoke test de caja negra del binario

**What to build:** en CI, un test compila el binario real, lo levanta con su config contra Postgres y recorre por HTTP: registro → verificación → login → `/me`. Valida lo que los e2e in-process no cubren: config, arranque, migraciones y reloj real (ADR-0011).

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] El mailer se puede configurar para que el test obtenga el token de verificación sin inspeccionar internals. Por ejemplo, un adapter que escribe los mails a un directorio o los loguea en un formato parseable.
- [ ] El test compila y arranca el binario con variables de entorno, espera a que `/healthz` responda 200 y completa el journey con éxito.
- [ ] El test queda separado de la suite in-process (build tag o target propio) y está documentado cómo correrlo.
- [ ] El binario se detiene limpiamente al finalizar (sin procesos huérfanos).
