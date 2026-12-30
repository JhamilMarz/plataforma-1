# 10. Archivos y barra de un módulo

Fecha: 2026-12-30. Los pidió el módulo de música.

## Decisiones
- **Los archivos van en una carpeta del servidor, no en PostgreSQL.** Unos GB de
  música en la base harían enormes sus respaldos y gastarían su poca memoria.
- **El módulo no conoce la carpeta.** Usa `c.RecibirArchivo` y `c.EnviarArchivo`.
  También pueden ir a Cloudflare R2, sin cambiar el módulo. Ver la decisión 13.
- **La clave es `empresa/módulo/archivo` y la arma el SDK**, así que un módulo no
  puede nombrar archivos de otra empresa.
- **Hay un tope total** (`ARCHIVOS_MAXIMO_GB`). Un disco lleno detendría la base.
- **La subida pasa directo al disco**, sin cargarse en memoria.
- **Cada empresa tiene además el espacio de su plan.** Ver la decisión 12.
- **Una barra vive fuera del contenido**, en `web/marco/Marco.svelte`, y conserva
  la empresa con la que se abrió. Por eso la música sigue mientras se trabaja en
  otra empresa. Cada petición lleva su empresa y el servidor la comprueba siempre.

## Consecuencias
- El respaldo diario **no incluye los archivos**: 14 copias de 3 GB llenarían el
  disco. Cómo copiarlos está en `docs/despliegue.md`.
- Si el servidor se apaga justo entre borrar una canción y su archivo, el archivo
  queda ocupando espacio. Nunca pasa al revés.
- Con una segunda instancia habría que compartir la carpeta o usar S3.
- La barra se quita al recargar, al ir a la lista de empresas o a Administración.
