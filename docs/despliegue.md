# Publicar la plataforma en un servidor

Sirve para cualquier proveedor que ofrezca Ubuntu 24.04, en amd64 o arm64.
Mudarse a otro es repetir estos pasos y restaurar el último respaldo.

## Qué necesitas
- **Un servidor con 512 MB de RAM y 10 GB de disco, o más.** Probado en una
  máquina virtual así, con 3 GB de música: usó hasta 264 MB de memoria y 119 MB
  de intercambio, y quedaron 1,5 GB de disco libres. Para usar Keycloak en vez de
  Rauthy hace falta 1 GB.
- **Un dominio** con tres registros `A` hacia la IP del servidor: el principal,
  `www` y `cuentas`. Por ejemplo, `ejemplo.com`, `www.ejemplo.com` y
  `cuentas.ejemplo.com`.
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
   curl -fsSLO https://raw.githubusercontent.com/JhamilMarz/plataforma-1/main/infra/produccion/preparar-servidor.sh
   bash preparar-servidor.sh
   ```
   Crea el usuario `despliegue`, que entra con tu misma llave, y le cierra la
   entrada a `root`. Antes de cerrar esa ventana, comprueba en otra que entras con
   `ssh despliegue@SERVIDOR`.

   Si ya entras con un usuario propio, ejecuta el script con `sudo bash`. Para usar
   ese usuario en vez de crear `despliegue`, agrega su nombre al final. Respeta tu
   puerto de SSH y tu Docker, pero desactiva las contraseñas de SSH para todos.
3. Con el usuario `despliegue`, descarga la plataforma y crea la configuración.
   Llegan solo los archivos que el servidor usa, sin código fuente:
   ```sh
   curl -fsSL https://raw.githubusercontent.com/JhamilMarz/plataforma-1/main/infra/produccion/actualizar.sh | bash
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
   El segundo correo pide elegir cómo entrar: elige **passkey**. Sin ella no se
   administra la plataforma. Si la pierdes, repite el comando y crea otra.

GitHub compila y publica la imagen al integrar en `main`. El servidor solo la
descarga; no necesita una cuenta de GitHub mientras el paquete `plataforma` sea
público.

### Si ya instalaste con `git clone`
Ejecuta el mismo comando del paso 3. Aparta el código en
`~/plataforma-anterior`, conserva tu `.env` y tus datos, y publica la última
versión. Cuando todo funcione, borra esa carpeta. Si guardaste ahí otros
archivos, cópialos antes.

### Con Cloudflare por delante
Funciona con la nube gris o naranja, sin cambiar nada en el servidor. Antes de
pasar a naranja, elige el modo SSL **Full (strict)**: con otro, el sitio puede
quedar redirigiendo sin fin. Cloudflare publica sus direcciones en
[cloudflare.com/ips](https://www.cloudflare.com/ips). Si agrega alguna, súmala en
`Caddyfile`; mientras falte, quienes lleguen por ella comparten el límite de intentos.

## Actualizar
```sh
cd ~/plataforma/infra/produccion
./actualizar.sh
```
Espera a que GitHub termine de publicar la imagen, unos minutos después de
integrar. Respalda antes de cambiar nada. Hay unos segundos de pausa.

Para volver a una versión anterior, usa `./actualizar.sh <commit>`: al actualizar
se muestra cuál tenías. Para aplicar un cambio de `.env` sin cambiar de versión,
usa `./desplegar.sh`. Las migraciones no se deshacen: si el cambio tocó la base, restaura el respaldo.

## Respaldos
Se hacen solos cada día a las 3:00 de Bolivia, cifrados, y se guardan 14 días en
`~/respaldos`. **Un respaldo que solo está en el servidor se pierde con él.**
Configura un destino externo con `rclone config` y ponlo en `RESPALDO_DESTINO`,
o descárgalos a tu computadora:
```sh
scp 'despliegue@SERVIDOR:respaldos/*' .
```

Para recuperar en un servidor nuevo, haz el paso 2 y ejecuta, con la clave privada
copiada solo para esto:
```sh
curl -fsSL https://raw.githubusercontent.com/JhamilMarz/plataforma-1/main/infra/produccion/actualizar.sh | bash
cd ~/plataforma/infra/produccion
./restaurar.sh plataforma-FECHA.tar.gz.age respaldos.key
rm respaldos.key
```
El respaldo incluye `.env`. Ensáyalo al menos una vez.

### Archivos subidos
En 10 GB de disco caben 3 GB de archivos, unas 300 canciones de 4 minutos a 320
kbps. No subas ese límite sin más disco: el sistema, las imágenes y la memoria de
intercambio ya ocupan más de 4 GB. Para crecer, guarda los archivos en Cloudflare R2, con los
pasos de [archivos.md](archivos.md), o usa un servidor con más disco.

Si se guardan en el servidor, la música y lo demás que suben los módulos **no va en el respaldo diario**, porque
llenaría el disco. `ARCHIVOS_MAXIMO_GB`, en `.env`, limita cuánto ocupa. Copia la
carpeta de vez en cuando, y guarda siempre tus archivos originales:
```sh
cd ~/plataforma/infra/produccion
docker compose cp plataforma:/archivos ./archivos   # descárgala y bórrala del servidor
```
En un servidor nuevo, después de `./restaurar.sh`, devuélvela así:
```sh
docker run --rm -v plataforma_archivos:/archivos -v "$PWD/archivos:/copia:ro" alpine \
  sh -c 'cp -R /copia/. /archivos/ && chown -R 65532:65532 /archivos'
```

## Pasar de Rauthy a Keycloak
Las personas conservan su cuenta, sus empresas y su contraseña. Solo cambia quién
la guarda. Todos vuelven a entrar una vez, y cada super admin necesita otra
invitación, porque las passkeys no se pueden copiar.

1. Usa un servidor con 1 GB o más y respalda con `./respaldar.sh`.
2. Apaga Rauthy, sin borrar nada: `docker compose stop rauthy`.
3. En `.env`, cambia a `COMPOSE_PROFILES=keycloak` y ejecuta `./desplegar.sh`.
4. Copia las cuentas y vuelve a invitar a los super admin:
   ```sh
   docker compose run --rm preparar traer-cuentas
   docker compose run --rm plataforma super-admin tu@correo.com
   ```

La base de Rauthy no se modifica. Para volver, apaga Keycloak y pon otra vez
`COMPOSE_PROFILES=rauthy`; las contraseñas cambiadas después no vuelven.

## Si algo falla
| Síntoma | Qué mirar |
|---|---|
| No abre el sitio | `docker compose ps` y `docker compose logs proxy`. El dominio debe apuntar a la IP |
| No llegan correos | `docker compose logs plataforma`. Puerto bloqueado o remitente sin verificar |
| `rauthy` se reinicia | `docker compose logs rauthy`. Dice qué valor de la configuración no acepta |
| Rauthy responde 401 a la plataforma | Sus claves `IDENTIDAD_ADMIN_CLAVE` e `IDENTIDAD_CUENTAS_CLAVE` se fijan en la primera instalación. Restaura el `.env` original |
| `keycloak` no arranca | `docker compose logs keycloak`. Si se quedó sin memoria, sube `KEYCLOAK_MEMORIA` |
