# Una sola instancia en v1, con el fan-out detrás de `EventPublisher`

v1 corre en una sola instancia. El fan-out de eventos en tiempo real (`MessageCreated`, `SessionRevoked`, `Unfriended`) pasa por el puerto `EventPublisher`, cuya primera implementación es in-memory. No incorporamos desde el día uno un broker (Redis o NATS) ni `LISTEN/NOTIFY`, para no sumar infraestructura antes de necesitarla.

**Restricción visible sólo aquí:** con más de una instancia, el adapter in-memory deja de ser correcto, porque los eventos no llegarían a los sockets conectados a otra instancia. Lo mismo vale para el `RateLimiter` y el store de Tickets de conexión si se mantienen en memoria. Escalar horizontalmente requiere cambiar esas implementaciones (por ejemplo, Postgres `LISTEN/NOTIFY`) antes de agregar réplicas.
