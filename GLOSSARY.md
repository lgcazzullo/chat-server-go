# Chat

Servicio de mensajería 1:1 entre Usuarios registrados que son amigos entre sí.

## Language

### Identidad

**Usuario**:
Persona registrada con email verificado que puede tener amigos y conversar con ellos.
_Avoid_: Cuenta, member, user account

**Username**:
Nombre público, único e inmutable con el que otros Usuarios encuentran a un Usuario.
_Avoid_: Handle, nick, alias, nombre de usuario visible

**Email de acceso**:
Dirección privada del Usuario que sirve para autenticarse y recuperar el acceso; nunca se muestra a otros Usuarios.
_Avoid_: Correo público, contacto

**Verificación de email**:
Confirmación de que el Usuario controla su Email de acceso; sin ella no puede iniciar Sesión.
_Avoid_: Activación, confirmación de cuenta

**Sesión**:
Acceso autenticado de un Usuario desde un dispositivo, que dura hasta que se revoca o expira.
_Avoid_: Login, device token, conexión

**Recuperación de password**:
Proceso por el cual un Usuario que olvidó su password define una nueva a través de su Email de acceso; al completarse, se revocan todas sus Sesiones.
_Avoid_: Reset de cuenta

### Amistad

**Amistad**:
Relación mutua y simétrica entre dos Usuarios que los habilita a conversar.
_Avoid_: Contacto, follow, conexión

**Solicitud de amistad**:
Pedido de un Usuario a otro para formar una Amistad; puede estar pendiente, aceptada, rechazada o cancelada.
_Avoid_: Invitación, friend request

**Solicitud cruzada**:
Solicitud de amistad dirigida a un Usuario que ya tenía una Solicitud abierta, pendiente o rechazada, hacia quien la envía; forma la Amistad al instante.
_Avoid_: Solicitud mutua, match

**Rechazo silencioso**:
Rechazo de una Solicitud de amistad que nunca se le revela a quien la envió: para esa persona la Solicitud sigue pendiente hasta que la cancele.
_Avoid_: Ignorar, ghosting

**Unfriend**:
Fin de una Amistad por decisión de cualquiera de las dos partes.
_Avoid_: Eliminar contacto, bloquear

### Mensajería

**Conversación**:
Historial de mensajes entre exactamente dos Usuarios; existe una única Conversación por par.
_Avoid_: Chat, room, thread, canal

**Mensaje**:
Texto inmutable que un Usuario envía dentro de una Conversación.
_Avoid_: Post, nota

**Secuencia**:
Número de orden de un Mensaje dentro de su Conversación, creciente y sin repeticiones.
_Avoid_: Offset, índice, timestamp de orden

**Ticket de conexión**:
Credencial de un solo uso y vida muy corta que autoriza abrir la conexión en tiempo real de una Sesión.
_Avoid_: Token WS, handshake token
