# Amistad mutua por Solicitud, con auto-aceptación cruzada y rechazo silencioso

La Amistad se forma cuando un Usuario envía una Solicitud de amistad y el otro la acepta. Es mutua y simétrica, y sólo una Amistad vigente habilita enviar Mensajes. Descartamos el follow unidireccional y el agregado directo porque permitirían que cualquiera escriba sin consentimiento.

Reglas no obvias:

- **Solicitud cruzada**: si A le solicita a B mientras B ya le había solicitado a A, la Amistad se acepta automáticamente.
- **Rechazo silencioso**: quien rechaza no notifica. Quien envió la solicitud la sigue viendo como pendiente y no puede re-solicitar mientras exista, aunque sí puede cancelarla. Así se evita que alguien insista una y otra vez.
- Después de un **Unfriend** se puede volver a solicitar.
- El **bloqueo** queda fuera de v1.

## Precisiones (spec de Amistad, 2026-12-07)

- **Cancelar borra el rechazo**: si quien envió cancela una Solicitud que había sido rechazada en silencio, puede volver a solicitar, y quien la rechazó recibe una Solicitud nueva. Descartamos el rechazo persistente, que convertiría en rechazadas todas las Solicitudes futuras, y también un período de espera. El costo de esta decisión es que permite insistir con el ciclo cancelar y reenviar; eso lo frenan los límites de abajo.
- **Arrepentirse de un rechazo**: quien rechazó no puede deshacerlo, pero si le solicita a quien envió la Solicitud, eso cuenta como Solicitud cruzada y forma la Amistad.
- **Sólo a Usuarios verificados**: para Amistad, un Usuario sin verificar no existe. Una Solicitud dirigida a uno responde igual que si el Usuario no existiera.
- **Anti-spam**: un Usuario tiene como máximo 100 Solicitudes salientes abiertas, y las rechazadas en silencio cuentan. Además rige un límite de envíos por Usuario (`20/1h`) y otro por par (`3/24h`). Sólo cuentan las Solicitudes creadas de verdad, no los reenvíos idempotentes ni las Solicitudes cruzadas.
- **Unfriend silencioso**: la otra parte no recibe ningún aviso.
