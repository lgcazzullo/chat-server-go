# 04: Rechazo silencioso

**What to build:** el destinatario rechaza una Solicitud sin que el remitente pueda enterarse por ninguna vía (historias 10, 11, 12 y 13 de la spec; ADR-0006).

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] `POST /friend-requests/:id/reject` hecho por el destinatario → 204.
- [ ] La Solicitud rechazada desaparece de `incoming` del destinatario.
- [ ] Para el remitente, `outgoing` es idéntico byte a byte antes y después del rechazo.
- [ ] Rechazar o aceptar una Solicitud ya rechazada → 404 `not_found`.
- [ ] Que el remitente, o un tercero, rechace la Solicitud → 404 `not_found`.
- [ ] El driver expone `Reject`.
