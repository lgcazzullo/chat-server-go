# 03: Listar amigos, Solicitudes recibidas y Solicitudes enviadas

**What to build:** las tres listas de la feature, paginadas por cursor de más reciente a más antiguo, con `{id, username}` del otro Usuario (historias 16, 17, 18 y 19 de la spec).

**Blocked by:** 02

**Status:** ready-for-agent

- [x] `GET /friends` → 200 `{items:[{user:{id,username}, since}], next_cursor}`.
- [x] `GET /friend-requests/incoming` → sólo las Solicitudes pendientes dirigidas al Usuario: `{items:[{id, from:{id,username}, created_at}], next_cursor}`.
- [x] `GET /friend-requests/outgoing` → las Solicitudes abiertas enviadas por el Usuario, siempre con `status:"pending"`: `{items:[{id, to:{id,username}, status, created_at}], next_cursor}`.
- [x] Una Solicitud aceptada desaparece de `incoming` y de `outgoing`, y el otro Usuario aparece en `friends` de los dos.
- [x] Paginación: con más elementos que el tamaño de página, recorrer los cursores devuelve todos los elementos sin repetir ninguno, en orden descendente. La última página trae `next_cursor: null`. Un cursor inválido → 400 `validation_error`.
- [x] Los usernames se resuelven con `UserDirectory.PublicProfiles`, una sola llamada por página.
- [x] El driver expone `Friends`, `Incoming` y `Outgoing`.

## Comments

**Implementado.** Decisiones abiertas y desvíos para revisar:

- **Cursor opaco** (`domain.Cursor`): base64url sin padding (estricto) de 24 bytes, `created_at` en microsegundos Unix + un UUID de desempate. Para las Solicitudes el desempate es el `id` de la Solicitud; para `friends`, el ID del amigo, porque una Amistad no tiene ID propio. El orden es `(created_at, desempate)` descendente, con keyset `(created_at, x) < cursor`, así que dos elementos creados en el mismo instante no se repiten ni se pierden en el borde de página (lo cubren los tests de paginación, con el borde justo entre dos empatados).
- **Cursor inválido** → 400 `validation_error` con `details.cursor`. `?cursor=` vacío equivale a no mandarlo (primera página). Un cursor con un instante anterior a 1970 también es inválido: nada listado es anterior, y fuera de ese rango pgx desbordaba la conversión y devolvía una página sin sentido (lo encontró la revisión). Cualquier otro cursor bien formado pero inventado no se detecta: sólo indica una posición, así que devuelve lo que haya después de ella, sin filtrar nada ajeno.
- **Tamaño de página: 50**, fijo en producción (`app.DefaultPageSize`). No se agregó `?limit=` porque la spec sólo define `?cursor=`. Los e2e lo bajan con `bootstrap.Options.FriendshipPageSize` / `e2e.WithFriendshipPageSize`; no hay variable de entorno.
- **Página llena = se pide uno más** (`PageSize+1`) para saber si sigue otra; la última página trae `next_cursor: null`, y una lista vacía trae `items: []`.
- **Perfiles**: `UserDirectory.PublicProfiles` una vez por página (ninguna si la página está vacía). Si falta el perfil de un ID, la lista responde 500 en vez de mostrar un username vacío, porque los Usuarios no se borran. El criterio de "una sola llamada" no se observa desde el e2e: está garantizado por la estructura de `listPage`.
- **`outgoing`** lista también las rechazadas y siempre muestra `status:"pending"` (el handler fija el valor; `SendRequest` ahora usa el mismo `toSentRequestJSON`). `incoming` filtra `status = 'pending'`. Sus tests con rechazos quedan para el ticket 04, cuando exista rechazar.
- **Migración nueva `00005_friendship_lists.sql`** con índices para las tres lecturas (la 00004 ya está en `main`). `incoming` usa un índice parcial `WHERE status = 'pending'`. `friends` es un `UNION ALL` de las dos columnas del par, con un índice por lado.
- **Driver**: `Friends`, `Incoming` y `Outgoing` recorren todas las páginas; `FriendsPage`, `IncomingPage` y `OutgoingPage` devuelven una; `API.Friends/Incoming/Outgoing` dan acceso crudo.
