# JWT de acceso corto y refresh token opaco rotado, una Sesión por dispositivo

Cada login crea una **Sesión** (una por dispositivo) y emite dos tokens:

- un **JWT de acceso** de unos 15 minutos, que se valida sin ir a la DB en cada request;
- un **refresh token opaco**, guardado hasheado en Postgres y asociado a una familia por Sesión.

Cada refresh rota el token. Si se presenta un refresh ya usado (reuso), se revoca toda la familia y con ella la Sesión. El logout revoca la Sesión actual y "logout all" revoca todas. Al cambiar o recuperar la password también se revocan todas las Sesiones.

La API es pura: el JWT va en `Authorization: Bearer` y el refresh viaja en el body. No usamos cookies, para que mobile, web y los tests e2e consuman la API igual y no haya que manejar CSRF.

## Considered Options

- **JWT de larga duración sin refresh**: lo descartamos porque no se puede revocar.
- **Sesiones opacas consultadas en cada request**: las descartamos porque obligan a ir a la DB en cada request y en el handshake WS; la revocación inmediata la cubrimos por eventos (ADR-0007).
- **Cookies HttpOnly**: se agregarán como modo opcional si aparece una SPA.
