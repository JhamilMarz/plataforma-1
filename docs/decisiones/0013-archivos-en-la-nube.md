# 13. Archivos en la nube

Fecha: 2026-12-30. Lo pidió la persona: en el servidor de 10 GB solo caben 3 GB.

## Decisiones
- **Un servicio compatible con S3, no algo propio de Cloudflare.** Cambiar de
  proveedor es cambiar tres variables y copiar los archivos.
- **Es opcional.** Sin configurar, los archivos van al disco. Desarrollo y pruebas
  no necesitan ninguna cuenta.
- **Todo pasa por la plataforma.** El depósito es privado, y cada pedido comprueba
  sesión, empresa y permiso. Un enlace directo a Cloudflare ahorraría tráfico al
  servidor, pero quien lo reciba podría abrirlo hasta que venza, y con radiografías
  eso no conviene. Si el tráfico de la música llega a pesar, se puede agregar
  solo para ella.
- **Cada subida espera completa en el disco antes de salir.** Una subida cortada
  nunca llega a la nube, y si el servicio falla un momento se repite. La copia
  dura un minuto, para revisar el archivo sin descargarlo.
- **Sin biblioteca.** Se usan cinco operaciones; la firma son unas 20 líneas, y se
  comprueba con el ejemplo publicado por AWS.

## Consecuencias
- Cada instancia cuenta el espacio al arrancar y lleva su propia suma. Con varias,
  el límite sería aproximado hasta reiniciarlas.
- Escuchar una canción ocupa la conexión del servidor en los dos sentidos.
