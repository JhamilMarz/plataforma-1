# Guardar los archivos en Cloudflare R2

La música, las fotos, las radiografías y los documentos pueden ir a R2 en vez de
al disco del servidor. La base de datos y las pantallas se quedan en el servidor.
Sirve igual otro servicio compatible con S3.

Las personas suben los archivos **desde la plataforma**, nunca desde la página de
Cloudflare: la plataforma los nombra, los ordena por empresa y módulo, y guarda
su título y su dueño en la base. Lo que se suba a mano en Cloudflare no aparece
en ninguna pantalla. No cambies ni borres nada ahí.

## En Cloudflare, una sola vez
1. Entra a **Storage & databases > R2 > Overview** y activa R2. Te lleva por un
   proceso de compra aunque uses solo la parte gratuita.
2. Crea un depósito (*bucket*) y déjalo **privado**: sin dominio público ni
   dirección `r2.dev`.
3. En la página de R2, en **Account Details**, junto a **API Tokens**, abre
   **Manage** y crea un *Account API token* con:
   - Permiso **Object Read & Write**.
   - Solo el depósito que creaste.
4. Copia el **Access Key ID**, el **Secret Access Key** y la dirección del
   servicio. El secreto se muestra una sola vez.

## En el servidor
En `~/plataforma/infra/produccion/.env`, que nunca se sube al repositorio:
```sh
ARCHIVOS_S3_URL=https://CUENTA.r2.cloudflarestorage.com/DEPOSITO
ARCHIVOS_S3_ACCESS_KEY_ID=el Access Key ID
ARCHIVOS_S3_SECRET_ACCESS_KEY=el Secret Access Key
ARCHIVOS_MAXIMO_GB=9
```
La dirección termina en el nombre del depósito. `ARCHIVOS_S3_REGION` queda vacía
con Cloudflare. Luego:
```sh
./desplegar.sh
docker compose run --rm plataforma probar-archivos
```
Para probarlo en tu computadora, pon lo mismo en el `.env` de la raíz y usa
`make plataforma`. Usa otro depósito, para no mezclar pruebas con datos reales.
`make dev` y las pruebas usan siempre el disco, sin cuenta de Cloudflare.

| Si `probar-archivos` dice | Revisa |
|---|---|
| `403 SignatureDoesNotMatch` | El Secret Access Key |
| `403 AccessDenied` o `401 Unauthorized` | El Access Key ID, el permiso del token y su depósito |
| `404 NoSuchBucket` | El nombre del depósito, al final de `ARCHIVOS_S3_URL` |
| `no se pudo conectar` | La dirección, y la salida a internet del servidor |

## Pasar lo que ya hay
Con el nombre `empresa/módulo/archivo` igual en los dos lados, mudarse es copiar.
`rclone` ya está en el servidor. Hazlo sin nadie usando la plataforma, con
`docker compose stop plataforma`, y copia **antes** de volver a arrancar.

`rclone config` crea el acceso al depósito, aquí con el nombre `nube`: tipo S3,
proveedor Cloudflare, las mismas claves y la dirección sin el depósito. Agrega
`no_check_bucket = true`, porque el token no puede crear depósitos.
```sh
# Del servidor a la nube
docker compose cp plataforma:/archivos ./archivos
rclone copy ./archivos nube:DEPOSITO --exclude '.subidas/**'
# De la nube a otro servicio
rclone copy nube:DEPOSITO otro:DEPOSITO
```
Para volver al disco, descarga el depósito a `./archivos`, sigue el final de
[Archivos subidos](despliegue.md#archivos-subidos) y vacía las variables.

## Lo que conviene saber
- **Precio, visto el 2026-12-30:** 10 GB al mes gratis, con un millón de
  escrituras y diez millones de lecturas. Lo que pasa de 10 GB costará US$ 0,0185
  por GB al mes desde enero de 2027. La descarga no se cobra.
  [Precios](https://developers.cloudflare.com/r2/pricing/).
- **`ARCHIVOS_MAXIMO_GB` es el freno al gasto.** Al llegar, no se aceptan más
  archivos. Con 9 no se pasa de la parte gratuita si no guardas otra cosa en R2.
- **R2 no es un respaldo:** lo que se borra en la plataforma se borra ahí. Guarda
  tus archivos originales.
- **Si Cloudflare falla**, no se pueden subir ni abrir archivos, pero todo lo
  demás sigue funcionando.
