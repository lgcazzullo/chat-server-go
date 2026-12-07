# 07: Unfriend

**What to build:** cualquiera de las dos partes termina la Amistad sin avisarle a la otra, y después cualquiera puede volver a solicitar (historias 20, 21 y 22 de la spec; ADR-0006).

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] `DELETE /friends/:user_id` → 204. El otro Usuario desaparece de `friends` en las listas de los dos.
- [ ] Hacer Unfriend con alguien que no es amigo, con un ID inexistente o con un ID mal formado → 404 `not_found`.
- [ ] Después del Unfriend, cualquiera de los dos puede solicitar (201). Si la Solicitud se acepta, `since` es la fecha nueva.
- [ ] No se publica ningún evento (spec, sección Eventos).
- [ ] El driver expone `Unfriend`.
