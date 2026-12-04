# Credenciales propias con argon2id detrás de un puerto

El server gestiona sus propias credenciales (email y password) en lugar de delegar en un IdP externo (Auth0, Keycloak, Google). Así evitamos depender de un proveedor y su costo, y el flujo e2e queda autocontenido. Las passwords se hashean con **argon2id** a través del puerto `identity/app.PasswordHasher`, de modo que el dominio no conoce el algoritmo. Si más adelante sumamos OAuth, será otro método de autenticación que termina en la misma Sesión (ADR-0004), sin tocar el modelo del Usuario.
