# Entrega at-least-once: envío idempotente, persistir antes de confirmar y Secuencia por Conversación

El cliente envía cada Mensaje con un `client_msg_id` (UUID). El server:

1. valida que exista la Amistad;
2. en una transacción, incrementa `last_seq` de la Conversación con `UPDATE … RETURNING` e inserta el Mensaje con esa **Secuencia**;
3. responde con un ack que incluye `id` y `seq`.

`UNIQUE(conversation_id, client_msg_id)` hace que un reintento devuelva el mismo ack sin duplicar el Mensaje. El receptor que estuvo desconectado se pone al día con `GET /conversations/:id/messages?after_seq=N`, y el cliente deduplica por `id`.

Usamos un contador en la fila de la Conversación, y no `MAX(seq)+1` ni timestamps, porque garantiza una Secuencia sin huecos ni empates bajo concurrencia, a costa de serializar los envíos dentro de una misma Conversación. En 1:1 es aceptable.

En v1 el Mensaje es sólo texto de 1 a 4000 caracteres (no puede quedar vacío tras hacer trim) y es inmutable: no hay edición, borrado, adjuntos ni recibos de lectura.

Los errores llevan códigos estables:

- HTTP: `{"error":{"code","message"}}`
- WS: `{type:"error", ref:client_msg_id, code}`
