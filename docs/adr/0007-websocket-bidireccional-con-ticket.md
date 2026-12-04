# WebSocket bidireccional autenticado por Ticket de conexión y atado a la Sesión

Los Mensajes se envían y se reciben por un único **WebSocket bidireccional**. La alternativa de enviar por REST y recibir por WS (push) la evaluamos y la descartamos: preferimos un solo canal con un protocolo explícito.

Como en el navegador no se puede enviar el header `Authorization` en un WebSocket, el cliente primero pide `POST /ws/ticket` con su Bearer. Recibe un **Ticket de conexión** opaco, de un solo uso, con TTL de unos 30 s, y con él abre `/ws?ticket=…`. Así el JWT nunca queda en URLs ni en logs de proxies.

La conexión queda **atada a la Sesión** que emitió el ticket, no al JWT. Sigue abierta aunque el JWT expire, y se cierra con el código `4401` cuando la Sesión se revoca (logout, reuso de refresh o cambio de password), avisada por un evento `SessionRevoked` vía `EventPublisher`. Un Unfriend no cierra el socket: el siguiente envío a esa Conversación devuelve el error `not_friends`.

## Considered Options

- **JWT en la query string**: lo descartamos porque se filtra a logs.
- **Auth en el primer frame**: lo descartamos porque agrega un estado no autenticado y un timeout.
- **Cerrar el socket al expirar el JWT**: lo descartamos porque obliga a reconectar cada 15 minutos.
