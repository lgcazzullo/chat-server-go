# 06: Solicitud cruzada y reenvío idempotente

**What to build:** reenviar una Solicitud que ya está abierta devuelve la existente. Solicitarle a quien ya tenía una Solicitud abierta hacia uno, pendiente o rechazada, forma la Amistad al instante (historias 5, 6, 7 y 27 de la spec; ADR-0006).

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Si A reenvía a B una Solicitud pendiente → 200 con la misma Solicitud (mismo `id`, `status:"pending"`), y no se crea otra.
- [ ] Si A reenvía a B una Solicitud que B rechazó → la misma respuesta 200, idéntica a la del caso pendiente.
- [ ] Si B le solicita a A mientras la Solicitud de A está pendiente → 200 `{user:{id,username}, since}`. Se forma la Amistad y ya no queda ninguna Solicitud abierta en el par.
- [ ] Si B le solicita a A después de haber rechazado la Solicitud de A → también forma la Amistad.
- [ ] Si A y B se solicitan en paralelo (repetido N veces) → siempre termina en una única Amistad, sin Solicitudes abiertas, y ninguna de las dos llamadas falla.
