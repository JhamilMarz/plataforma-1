# 8. Rauthy como proveedor de identidad

Fecha: 2026-12-28. Cambia en parte la decisión 2.

## Decisión
**Rauthy guarda las contraseñas al inicio, y Keycloak queda como opción.** El
objetivo es un servidor de 512 MB, donde Keycloak no cabe. `IDENTIDAD` elige uno
u otro y las mismas pruebas corren con los dos.

- **Lo que los distingue está en un solo lugar:** `plataforma/proveedor.go` y los
  paquetes `plataforma/rauthy` y `plataforma/keycloak`. El resto usa OIDC.
- **El super admin entra con una passkey,** porque Rauthy no tiene códigos de una
  aplicación. Se exige huella, rostro o PIN, y no puede ser suplantada por un
  sitio falso. En Keycloak sigue siendo contraseña y código.
- **La plataforma habla directo con Google,** sin pasar por el proveedor. Así el
  cambio no afecta a quien entra con Google. Se enlaza por el correo que Google
  verificó, y solo con alguien que ya aceptó una invitación. No sirve para
  administrar la plataforma.
- **Las contraseñas se guardan con Argon2id,** en parámetros que Keycloak acepta.
  `plataforma traer-cuentas` las copia y una prueba lo comprueba de punta a punta.

## Límites
- Rauthy lo mantiene un equipo mucho más pequeño que el de Keycloak, y tiene menos
  uso en empresas. Hay que revisar sus versiones nuevas y actualizar la imagen.
- Las passkeys no pasan a Keycloak: el super admin se invita de nuevo.
- Quien aceptó con Google no tiene contraseña. Si pierde esa cuenta de Google,
  hay que invitarlo con otro correo.
- Sus claves de API quedan fijas desde la primera instalación. Cambiarlas después
  exige intervenir su base.
