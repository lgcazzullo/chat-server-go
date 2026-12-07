# 05: Cancelar una Solicitud

**What to build:** el remitente cancela una Solicitud que ve como pendiente, aunque haya sido rechazada en silencio, y queda libre para volver a solicitar (historias 14, 15 y 28 de la spec; precisión "cancelar borra el rechazo" del ADR-0006).

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] `DELETE /friend-requests/:id` hecho por el remitente → 204, tanto si la Solicitud está pendiente como si fue rechazada.
- [ ] Después de cancelar, la Solicitud desaparece de `outgoing` del remitente y de `incoming` del destinatario.
- [ ] Después de cancelar una Solicitud rechazada, el remitente puede volver a solicitar: 201, y la Solicitud nueva aparece en `incoming` del destinatario.
- [ ] Que el destinatario, o un tercero, cancele la Solicitud → 404 `not_found`. Cancelar dos veces → 404 la segunda vez.
- [ ] Si el destinatario acepta al mismo tiempo que el remitente cancela (en paralelo, repetido N veces), gana exactamente una de las dos operaciones y la otra responde 404. El estado final es coherente: o hay Amistad y no hay Solicitud, o no hay ninguna de las dos.
- [ ] El driver expone `Cancel`.
