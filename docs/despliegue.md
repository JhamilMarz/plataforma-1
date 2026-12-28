# Publicar la plataforma en un servidor

Sirve para cualquier proveedor que ofrezca Ubuntu 24.04, en amd64 o arm64.
Mudarse a otro es repetir estos pasos y restaurar el último respaldo.

## Qué necesitas
- **Un servidor con 1 GB de RAM o más.** Con Keycloak, todo usó hasta 720 MB en
  las pruebas, sin contar el sistema. En 1 GB queda justo y se apoya en la
  memoria de intercambio que crea el script. En 512 MB no cabe.
- **Un dominio** con dos registros `A` hacia la IP del servidor: el principal y
  `cuentas`. Por ejemplo, `ejemplo.com` y `cuentas.ejemplo.com`.
- **Un servicio de correo por SMTP con STARTTLS.** Sin correo no hay
  invitaciones. DigitalOcean bloquea los puertos 25, 465 y 587: ahí usa un
  servicio que acepte el 2525. Gmail solo sirve donde el 587 esté abierto.
- **Una llave SSH** en tu computadora. Agrégala al crear el servidor.

## Una sola vez
1. En tu computadora, crea la clave de los respaldos con
   [age](https://github.com/FiloSottile/age) y guárdala fuera del servidor. Si la
   pierdes, los respaldos no se pueden abrir.
   ```sh
   age-keygen -o respaldos.key   # muestra la clave pública, que empieza con age1
   ```
2. Protege el servidor. Esto deja SSH solo con llave, cierra los puertos que no
   se usan, activa los parches automáticos e instala Docker.
   ```sh
   ssh root@SERVIDOR
   git clone https://github.com/JhamilMarz/plataforma-1 /tmp/plataforma
   /tmp/plataforma/infra/produccion/preparar-servidor.sh
   ```
   Antes de cerrar esa ventana, comprueba en otra que entras con
   `ssh despliegue@SERVIDOR`.
3. Con el usuario `despliegue`, crea la configuración:
   ```sh
   git clone https://github.com/JhamilMarz/plataforma-1 ~/plataforma
   cd ~/plataforma/infra/produccion
   ./crear-env.sh ejemplo.com
   nano .env   # correo y RESPALDO_CLAVE_PUBLICA
   ```
   Si una clave tiene `$`, escríbela entre comillas simples.
4. Publica e invítate:
   ```sh
   ./desplegar.sh
   docker compose run --rm plataforma super-admin tu@correo.com
   ```

La imagen la publica GitHub al integrar en `main`. La primera vez, abre el
paquete `plataforma` en tu perfil de GitHub y cámbialo a público, o el servidor
no podrá descargarlo.

## Actualizar
```sh
cd ~/plataforma && git pull && infra/produccion/desplegar.sh
```
Respalda antes de cambiar nada. Hay unos segundos de pausa.

Para volver a una versión anterior, pon en `.env`
`IMAGEN=ghcr.io/jhamilmarz/plataforma:<commit>` y ejecuta `./desplegar.sh`. Las
migraciones no se deshacen: si el cambio tocó la base, restaura el respaldo.

## Respaldos
Se hacen solos cada día a las 3:00 de Bolivia, cifrados, y se guardan 14 días en
`~/respaldos`. **Un respaldo que solo está en el servidor se pierde con él.**
Configura un destino externo con `rclone config` y ponlo en `RESPALDO_DESTINO`,
o descárgalos a tu computadora:
```sh
scp 'despliegue@SERVIDOR:respaldos/*' .
```

Para recuperar en un servidor nuevo, haz los pasos 1 y 2, clona el repositorio y
ejecuta, con la clave privada copiada solo para esto:
```sh
./restaurar.sh plataforma-FECHA.tar.gz.age respaldos.key
rm respaldos.key
```
El respaldo incluye `.env`. Ensáyalo al menos una vez.

## Si algo falla
| Síntoma | Qué mirar |
|---|---|
| No abre el sitio | `docker compose ps` y `docker compose logs proxy`. El dominio debe apuntar a la IP |
| No llegan correos | `docker compose logs plataforma`. Puerto bloqueado o remitente sin verificar |
| `keycloak` no arranca | `docker compose logs keycloak`. Si se quedó sin memoria, sube `KEYCLOAK_MEMORIA` |
