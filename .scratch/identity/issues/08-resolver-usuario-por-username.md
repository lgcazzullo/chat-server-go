# 08: Resolver Usuario por Username

**What to build:** un Usuario con Sesión obtiene los datos públicos (id, username) de otro Usuario a partir de su Username. Es la base para enviar Solicitudes de amistad. El Email de acceso nunca se expone (ADR-0002; historias 40–42 de la spec).

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] `GET /users/:username` con Bearer → 200 `{id, username}`, y la respuesta no contiene el email.
- [ ] La búsqueda no distingue mayúsculas: `/users/Bob` resuelve a `bob`.
- [ ] Un username inexistente → 404 `not_found`.
- [ ] Sin Bearer → 401 `unauthorized`.
- [ ] El caso de uso queda expuesto de forma que otra feature lo pueda consumir mediante un puerto declarado por ella (ADR-0001), sin importar `identity`.
- [ ] El driver e2e expone `Lookup`.
