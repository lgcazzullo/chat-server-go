# 05: Cancelar una Solicitud

**What to build:** el remitente cancela una Solicitud que ve como pendiente, aunque haya sido rechazada en silencio, y queda libre para volver a solicitar (historias 14, 15 y 28 de la spec; precisión "cancelar borra el rechazo" del ADR-0006).

**Blocked by:** 04

**Status:** ready-for-agent

- [x] `DELETE /friend-requests/:id` hecho por el remitente → 204, tanto si la Solicitud está pendiente como si fue rechazada.
- [x] Después de cancelar, la Solicitud desaparece de `outgoing` del remitente y de `incoming` del destinatario.
- [x] Después de cancelar una Solicitud rechazada, el remitente puede volver a solicitar: 201, y la Solicitud nueva aparece en `incoming` del destinatario.
- [x] Que el destinatario, o un tercero, cancele la Solicitud → 404 `not_found`. Cancelar dos veces → 404 la segunda vez.
- [x] Si el destinatario acepta al mismo tiempo que el remitente cancela (en paralelo, repetido N veces), gana exactamente una de las dos operaciones y la otra responde 404. El estado final es coherente: o hay Amistad y no hay Solicitud, o no hay ninguna de las dos.
- [x] El driver expone `Cancel`.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Cancelar borra la fila**, como aceptar (spec, modelo de datos): reutiliza `PairTx.DeleteRequest`, así que no hubo query ni migración nueva. Al no quedar fila, el par queda libre y el remitente puede volver a solicitar (ADR-0006, "cancelar borra el rechazo"); el destinatario recibe una Solicitud nueva, con otro `id`.
- **Regla en el dominio**: `FriendRequest.Cancel(by)` exige sólo que `by` sea el remitente, sin mirar el estado: para él una rechazada es pendiente (historia 14). Devuelve sólo `error`, no un valor, porque cancelar no deja ningún estado que guardar.
- **Mismo patrón que aceptar y rechazar**: leer sin lock para conocer el par (`findSent`, simétrico a `findReceived`, ambos sobre `findOpen`), releer bajo `InPair` y aplicar la regla. La relectura, que ya estaba copiada en aceptar y rechazar, se extrajo a `findAgain`.
- **404 indistinguible**: `:id` mal formado, inexistente, ajeno (destinatario o tercero) o ya cancelado responden el mismo `not_found`. El test de destinatario/tercero compara byte a byte con un `:id` inexistente y después comprueba que el destinatario todavía puede aceptarla.
- **Carrera aceptar/cancelar (historia 28)**: 20 rondas en paralelo; cada una exige un solo ganador, `404 not_found` para el otro y un estado final coherente (sin Solicitud en ninguna lista; Amistad sólo si ganó aceptar).
  - Si las dos arrancan juntas, cancelar gana siempre, porque aceptar hace una consulta más (perfiles) antes de tomar el lock y la carrera nunca se da. Por eso cada ronda arranca cancelar `ronda × 100 µs` más tarde, lo que barre la ventana donde se superponen. Es un `time.Sleep` real, no el `FakeClock`: escalona una carrera, no simula un vencimiento (ADR-0011). Se comprobó con un mutante (cancelar sin releer bajo lock) que el test falla 3 de 3 veces; con la implementación correcta ganan los dos lados en distintas rondas. El test no exige que gane cada lado al menos una vez, para no ser frágil con la velocidad de la máquina.
  - Como todavía no hay Unfriend (ticket 07), cuando gana aceptar la ronda siguiente usa un destinatario recién registrado.
- **Aviso para el ticket 09**: en las rondas que gana cancelar, el test reutiliza el par alice→bob, y alice envía 20 Solicitudes. Con el rate limiting por defecto (`3/24h` por par, `20/1h` por remitente) va a dar 429: el ticket 09 tendrá que ajustar este test (avanzar el `FakeClock` entre rondas o subir los umbrales en su `driver.New`).
- **Tests**: e2e por el driver para todos los criterios, más `:id` mal formado → 404 y sin Bearer → 401 (como en 02 y 04), y tests unitarios de dominio de `FriendRequest.Cancel` como apoyo.
- **Driver**: `User.Cancel(r)` (exige 204) y `API.CancelFriendRequest`; el harness suma `H.DeleteWithAuthorization`, que no existía.
