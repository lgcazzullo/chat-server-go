# Estrategia de tests end-to-end

**Frontera.** La suite e2e principal corre **in-process**: `httptest.Server` con el router Gin real y el mismo wiring de `cmd/server`, contra **Postgres real** en un contenedor (testcontainers-go). Los repositorios in-memory no cuentan como e2e. Además, en CI corre un **smoke test de caja negra** que compila el binario, lo levanta con su config y Postgres, y recorre el journey principal por HTTP y WS.

**Origen de Postgres.** Si existe `E2E_DATABASE_URL` (DSN en forma de URL, con un rol que pueda crear bases), el harness usa ese servidor; si no, levanta un contenedor con testcontainers. Así los e2e corren también donde no hay Docker, por ejemplo en WSL sin integración con Docker Desktop. Ejemplo con un Postgres local: `E2E_DATABASE_URL='postgres:///postgres?host=/var/run/postgresql' go test ./...`.

**Aislamiento.** Se levanta un contenedor por corrida (o se usa el servidor de `E2E_DATABASE_URL`) y se migra una vez una DB *template*. Cada test crea su propia DB con `CREATE DATABASE … TEMPLATE` (milisegundos) y corre con `t.Parallel()`. Descartamos usar datos únicos sobre una DB compartida (los conteos y listados se vuelven frágiles) y hacer `TRUNCATE` entre tests (fuerza la ejecución en serie).

**Tiempo.** Todo el código lee la hora del puerto `shared.Clock`. Los e2e inyectan un `FakeClock` que el test avanza, para probar la expiración del JWT, del Ticket de conexión y de los tokens de verificación y recuperación sin sleeps. El smoke test usa el reloj real.

**Forma de los tests.** Se escriben contra un **driver tipado por actor** (`test/e2e/driver`), de modo que un cambio del wire format sólo toca el driver. El protocolo crudo se verifica únicamente en tests de contrato. Los asserts de error comparan el `code`, no el `message`.

```go
h := e2e.New(t) // DB template + server + FakeClock + FakeMailer
alice := h.RegisterVerified("alice")
bob := h.RegisterVerified("bob")
alice.RequestFriend(bob); bob.AcceptFrom(alice)
ws := bob.ConnectWS()
ack := alice.Send(bob, "hola")
ws.ExpectMessage(ack.ID, "hola")
```

**Qué cubre cada nivel.**

- **Unit**: invariantes de dominio y casos de uso con fakes.
- **Integración**: adapters pg contra la DB template.
- **E2E**: journeys de usuario (registro → verificación → login → amistad → chat → catch-up → logout que cierra el socket) y casos de seguridad: respuestas que no revelan emails registrados, reuso de refresh, ticket reusado o vencido, envío sin Amistad.
