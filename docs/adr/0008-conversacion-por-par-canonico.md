# La Conversación es una entidad propia, única por par canónico, independiente de la Amistad

La Conversación tiene su propio ID y se identifica por el par ordenado `(user_a, user_b)` con `user_a < user_b` y restricción UNIQUE. Se crea con el primer Mensaje. No cuelga de la Amistad: eso acoplaría messaging con friendship (ver ADR-0001) y complicaría pasar a grupos más adelante.

Después de un Unfriend, el historial **se conserva en solo lectura**: ambos pueden leerlo, pero ninguno puede enviar. Si vuelven a ser amigos, se reanuda la misma Conversación.
