# Activar «Entrar con Google»

Se hace una vez por entorno. Necesitas una cuenta de Google.

1. Entra a https://console.cloud.google.com y crea un proyecto.
2. Abre **Google Auth Platform** y completa los datos de la aplicación: nombre,
   correo de soporte y público **Externo**.
3. En **Clientes**, crea un cliente de tipo **Aplicación web**.
4. En **URI de redireccionamiento autorizados**, agrega la de tu entorno:

   | Entorno | Dirección |
   |---|---|
   | Desarrollo | `http://localhost:5173/auth/retorno` |
   | Producción | `https://<tu dominio>/auth/retorno` |

5. Copia el ID y el secreto en `GOOGLE_CLIENTE_ID` y `GOOGLE_CLIENTE_CLAVE`, en
   tu `.env`. No los pegues en un chat ni los subas al repositorio.
6. Vuelve a ejecutar `make plataforma`. El botón aparece solo.

Mientras la aplicación esté en modo de prueba, Google solo deja entrar a los
correos que agregues en **Público > Usuarios de prueba**. Para abrirla a todos,
publícala desde ahí.

Google confirma quién es la persona. Entra quien ya aceptó una invitación o
registró su empresa con ese mismo correo. Con el registro abierto, también se
puede registrar una empresa con Google.
