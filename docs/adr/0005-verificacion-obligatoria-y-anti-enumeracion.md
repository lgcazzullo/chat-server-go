# Verificación de email obligatoria para iniciar Sesión, y respuestas que no revelan emails registrados

Sólo se emite una Sesión si el Email de acceso está verificado. Así evitamos cuentas creadas con emails ajenos y la Recuperación de password es confiable.

Ningún endpoint revela si un email está registrado:

- `register`, `resend-verification` y `forgot-password` responden **202** ante todo pedido bien formado, exista o no el email. Si el email ya existe, se avisa por mail a su dueño.
- Un pedido mal formado (por ejemplo, algo que no es un email) responde **400 `validation_error`**. No revela nada, porque cualquiera puede ver que el formato es inválido, y le avisa al cliente que tiene que corregirlo.
- Un login con email no verificado devuelve el **mismo error** que credenciales inválidas.

Los tokens de verificación (24 h) y de recuperación (1 h) son de un solo uso y se guardan hasheados. Los mails salen por el puerto `Mailer`; en los e2e, un fake captura los tokens.

Esta postura sacrifica UX (no hay un "este email ya está registrado") a cambio de privacidad. La completa un puerto `RateLimiter`, por IP y por email normalizado, sobre login, register, resend y forgot. Su implementación en v1 es in-memory, coherente con ADR-0010.
