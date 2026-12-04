# Email privado para acceso, Username público para encontrarse

El Usuario tiene dos identificadores con roles distintos:

- **Email de acceso**: es privado y se usa para autenticarse y para la recuperación. Se normaliza a minúsculas y es único.
- **Username**: es público y es lo que otros usan para enviar Solicitudes de amistad. Tiene de 3 a 20 caracteres `[a-z0-9_]`, se guarda en minúsculas, es único sin distinguir mayúsculas, es **inmutable** y excluye una lista de reservados (`admin`, `system`, …).

Usar el email también para encontrar amigos expondría datos privados y permitiría comprobar qué emails están registrados. Lo hicimos inmutable para que nunca se pueda reutilizar un username y suplantar a alguien. El charset restringido evita homógrafos Unicode.

Todas las entidades usan IDs **UUIDv7** generados en la app. Los elegimos sobre `bigserial` porque no exponen el volumen de datos, son ordenables por tiempo y permiten crear el ID en el dominio antes de persistir.

## Consequences

- Cambiar el username exige más adelante un ADR nuevo, con alias e historial.
- La baja de cuenta queda fuera de v1: el Usuario reserva un estado (`active`) para extenderlo.
