# 2. Identidad y sesiones

Fecha: 2026-12-26

## Decisiones
- **Keycloak confirma quién es la persona; la plataforma decide qué puede
  hacer.** Las contraseñas nunca pasan por la plataforma.
- **El navegador solo recibe una cookie con un código aleatorio.** El refresh
  token se guarda cifrado en PostgreSQL y el de acceso no se guarda. Cada unos
  14 minutos de uso, el refresh se cambia por otro, y eso confirma que Keycloak
  aún acepta la sesión. Si Keycloak no responde, la sesión sigue hasta su
  propio límite.
- **La configuración de Keycloak está en `plataforma/keycloak`.** El comando
  `preparar` la aplica en cada despliegue. Lo que se cambie a mano en la
  consola se pierde.
- **La cuenta se crea al aceptar la invitación.** Google se enlaza por correo
  solo con cuentas que ya existen. Es seguro porque cada cuenta nace con su
  correo comprobado, también al registrar una empresa: ver la decisión 12.
- **Crear la contraseña usa un segundo correo.** Keycloak no ofrece por su API
  el enlace para crearla: solo lo envía. Evitarlo exigiría una extensión en
  Java que mantener en cada actualización.
- **El super admin entra con contraseña y código de verificación.** Con Google
  entra como una persona común. Solo se invita desde la terminal del servidor.
- **Recuperar la contraseña no quita el código.** Keycloak lo haría por defecto.
  Quien pierda su teléfono necesita una nueva invitación de super admin.
- **Sin https, la cookie no usa `__Host-`,** porque algunos navegadores la
  rechazarían en `http://localhost`. En producción, https es obligatorio.

## Límites
- El límite de peticiones vive en memoria. Con varias instancias, cada una
  cuenta por separado.
- `usuario`, `sesion` e `invitacion` no llevan `tenant_id`: son de la persona,
  que puede estar en varias empresas. Los módulos no pueden leerlas.
