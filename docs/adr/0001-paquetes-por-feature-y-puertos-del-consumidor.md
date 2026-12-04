# Paquetes por feature y puertos definidos por el consumidor

El código se organiza por feature y, dentro de cada feature, por capa: `internal/{identity,friendship,messaging}/{domain,app,adapters}`. Lo transversal mínimo (IDs, `Clock`) vive en `internal/shared` y la infraestructura (db, jwt, config) en `internal/platform`. El wiring (composition root) vive sólo en `internal/bootstrap`; `cmd/server` se limita a leer la config, aplicar migraciones y arrancar el server construido por `bootstrap.New`. Está en `internal/bootstrap` y no en `cmd/server` porque el harness e2e (ADR-0011) tiene que construir exactamente el mismo server, y Go no permite importar un paquete `main`. Elegimos este layout en lugar del clásico "por capas global" (`domain/`, `usecase/`, `repository/`) porque ese acopla las features entre sí y escala peor.

**Ninguna feature importa a otra.** Cuando una feature necesita algo de otra, declara la interfaz en su propio `app/`: por ejemplo, `messaging/app.FriendshipChecker` o `friendship/app.UserDirectory`. `internal/bootstrap` la satisface con un adaptador fino que delega en la app proveedora. Las features se referencian sólo por ID (`shared.UserID`). Las reacciones entre features (`SessionRevoked`, `Unfriended`) viajan como eventos por `EventPublisher` (ver ADR-0010). Sin esta regla, el import directo app→app funcionaría al principio, pero apenas dos features se necesitaran mutuamente aparecería un ciclo de import que Go no compila.

## Consequences

- Un test de arquitectura en CI (`go list -deps` o depguard) falla si `internal/<feature>` importa otra `internal/<feature>`, si `domain/` importa `app/`, `adapters/`, `platform` o librerías de infraestructura (pgx, gin, goose, `database/sql`, `net/http`), o si una feature importa `internal/bootstrap`.
- Hay algo de duplicación deliberada: interfaces pequeñas repetidas en cada consumidor.
