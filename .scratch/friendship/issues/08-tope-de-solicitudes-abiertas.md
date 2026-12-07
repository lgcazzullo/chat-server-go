# 08: Tope de Solicitudes salientes abiertas

**What to build:** un Usuario no puede tener más de 100 Solicitudes salientes abiertas, y las rechazadas en silencio cuentan (historia 23 de la spec; precisión anti-spam del ADR-0006).

**Blocked by:** 05, 06

**Status:** ready-for-agent

- [ ] Con 100 Solicitudes abiertas, crear la 101 → 409 `too_many_pending_requests`.
- [ ] Las Solicitudes rechazadas cuentan, y la respuesta es la misma, para no revelar ningún rechazo.
- [ ] Cancelar una Solicitud libera un lugar. Que se acepte una Solicitud también lo libera.
- [ ] Un reenvío idempotente o una Solicitud cruzada con el tope lleno no falla: no crean una Solicitud nueva.
- [ ] El tope es una constante de dominio. Se acepta un leve exceso si dos envíos a destinatarios distintos ocurren a la vez (spec, Further Notes).
