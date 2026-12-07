# 03: Listar amigos, Solicitudes recibidas y Solicitudes enviadas

**What to build:** las tres listas de la feature, paginadas por cursor de más reciente a más antiguo, con `{id, username}` del otro Usuario (historias 16, 17, 18 y 19 de la spec).

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] `GET /friends` → 200 `{items:[{user:{id,username}, since}], next_cursor}`.
- [ ] `GET /friend-requests/incoming` → sólo las Solicitudes pendientes dirigidas al Usuario: `{items:[{id, from:{id,username}, created_at}], next_cursor}`.
- [ ] `GET /friend-requests/outgoing` → las Solicitudes abiertas enviadas por el Usuario, siempre con `status:"pending"`: `{items:[{id, to:{id,username}, status, created_at}], next_cursor}`.
- [ ] Una Solicitud aceptada desaparece de `incoming` y de `outgoing`, y el otro Usuario aparece en `friends` de los dos.
- [ ] Paginación: con más elementos que el tamaño de página, recorrer los cursores devuelve todos los elementos sin repetir ninguno, en orden descendente. La última página trae `next_cursor: null`. Un cursor inválido → 400 `validation_error`.
- [ ] Los usernames se resuelven con `UserDirectory.PublicProfiles`, una sola llamada por página.
- [ ] El driver expone `Friends`, `Incoming` y `Outgoing`.
