# 07: Unfriend

**What to build:** cualquiera de las dos partes termina la Amistad sin avisarle a la otra, y después cualquiera puede volver a solicitar (historias 20, 21 y 22 de la spec; ADR-0006).

**Blocked by:** 03

**Status:** ready-for-agent

- [x] `DELETE /friends/:user_id` → 204. El otro Usuario desaparece de `friends` en las listas de los dos.
- [x] Hacer Unfriend con alguien que no es amigo, con un ID inexistente o con un ID mal formado → 404 `not_found`.
- [x] Después del Unfriend, cualquiera de los dos puede solicitar (201). Si la Solicitud se acepta, `since` es la fecha nueva.
- [x] No se publica ningún evento (spec, sección Eventos).
- [x] El driver expone `Unfriend`.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Unfriend borra la fila** de `friendships` (spec, modelo de datos), con una query nueva `DeleteFriendship :execrows`; no hubo migración. El puerto suma `PairTx.DeleteFriendship(ctx) (bool, error)`, que dice si había Amistad: así borrar y saber si existía es una sola sentencia, sin leer antes.
- **Bajo el lock del par**: aunque es un solo `DELETE`, pasa por `InPair`, como toda escritura sobre un par (spec, "Toda escritura sobre un par toma primero un lock"). Así no se intercala con una Solicitud cruzada o un aceptar del mismo par.
- **Sin regla de dominio nueva**: no hay transición que validar (cualquiera de los dos puede terminar la Amistad), así que la lógica vive en `app.Service.Unfriend`. El dominio sólo suma `ErrFriendNotFound`, que el handler mapea al mismo `404 not_found` que `ErrRequestNotFound`.
- **404 indistinguible, también para ID mal formado y para uno mismo**: la tabla de códigos de la spec dice que `validation_error` se reutiliza para "ID mal formado o solicitud a uno mismo", pero eso es para `POST /friend-requests`; para Unfriend el ticket pide 404 con ID mal formado, como `:id` en aceptar/rechazar/cancelar. Unfriend con uno mismo responde también 404 (nadie es su propio amigo). El test compara byte a byte con un ID inexistente: desconocido, sin relación, con Solicitud pendiente, uno mismo y mal formado. También comprueba que Unfriend con alguien que es amigo de otro no toca esa Amistad.
- **Sin eventos**: el caso de uso no tiene publisher. El test lo verifica por comportamiento: cuenta los eventos publicados antes y después (`Driver.PublishedEvents`, sobre un `EventRecorder.Count` nuevo).
- **Volver a solicitar**: se prueban las dos direcciones (quien hizo Unfriend y quien lo recibió) avanzando el `FakeClock` un minuto; el `since` nuevo es posterior al primero y aparece en las listas de los dos. Se avanza un minuto y no días porque el access token vence.
- **Tests**: todo e2e por el driver, más doble Unfriend → 404 desde los dos lados y sin Bearer → 401 (como en 02, 04 y 05). Los casos de 404 pasaron en verde apenas se escribieron (el primer slice ya los cubría), así que se comprobó con un mutante (no exigir que hubiera fila ni descartar uno mismo) que fallan.
- **Driver**: `User.Unfriend(friend)` (exige 204), `API.Unfriend` y `Driver.PublishedEvents`.
- **Pendiente opcional, no hecho**: el test de carrera aceptar/cancelar del ticket 05 registra un destinatario nuevo cada vez que gana aceptar, porque entonces no había Unfriend. Ahora podría hacer Unfriend y reutilizar el par; no se tocó para no ampliar el alcance (y el ticket 09 igual va a tener que ajustar ese test).
