# 04: Rechazo silencioso

**What to build:** el destinatario rechaza una Solicitud sin que el remitente pueda enterarse por ninguna vía (historias 10, 11, 12 y 13 de la spec; ADR-0006).

**Blocked by:** 03

**Status:** ready-for-agent

- [x] `POST /friend-requests/:id/reject` hecho por el destinatario → 204.
- [x] La Solicitud rechazada desaparece de `incoming` del destinatario.
- [x] Para el remitente, `outgoing` es idéntico byte a byte antes y después del rechazo.
- [x] Rechazar o aceptar una Solicitud ya rechazada → 404 `not_found`.
- [x] Que el remitente, o un tercero, rechace la Solicitud → 404 `not_found`.
- [x] El driver expone `Reject`.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Rechazar es un `UPDATE` de estado, no un borrado.** La Solicitud queda abierta con `status = 'rejected'` (como ya preveía la migración 00004), así que sigue en `outgoing` del remitente, sigue ocupando el par (no puede re-solicitar, ADR-0006) y desaparece de `incoming`, que ya filtraba `status = 'pending'`. No hizo falta migración.
- **Regla en el dominio**: `FriendRequest.Reject(by)` exige que `by` sea el destinatario y que esté pendiente; si no, `ErrRequestNotFound`, igual que `Accept`. El puerto `PairTx` suma `RejectRequest(id)` (query `RejectFriendRequest`). Se descartó un `SetRequestStatus` genérico: `rejected` es el único estado al que se transiciona, porque aceptar y cancelar borran la Solicitud.
- **Mismo patrón que aceptar**: leer sin lock para conocer el par, releer bajo `InPair` y aplicar la regla. La lectura previa (parsear el `:id`, buscar, filtrar por destinatario) se extrajo a `Service.findReceived`, que ahora comparten `AcceptRequest` y `RejectRequest`.
- **404 indistinguible**: `:id` mal formado, inexistente, ajeno (remitente o tercero) o ya rechazado responden el mismo `not_found`. El test de remitente/tercero compara la respuesta byte a byte con la de un `:id` inexistente. Queda cubierto también el caso pendiente del ticket 02: aceptar una Solicitud rechazada → 404.
- **Byte a byte**: el test toma `GET /friend-requests/outgoing` crudo del remitente antes y después del rechazo (con el reloj avanzado entre medio) y exige el mismo status y body (`ExpectSameAs`). La respuesta del envío no se vuelve a pedir: no hay endpoint que la devuelva otra vez.
- **Sin cambio en la respuesta de rechazar**: 204 sin cuerpo, como dice la spec.
- **Tests**: e2e por el driver para todos los criterios, más tests unitarios de dominio de `FriendRequest.Reject` (destinatario, remitente, tercero, ya rechazada), como apoyo.
- **Driver**: `User.Reject(r)` (exige 204) y `API.RejectFriendRequest` para los tests de contrato. El test sin bearer usa el harness directo, como el de aceptar.
