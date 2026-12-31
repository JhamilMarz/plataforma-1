# 7. Despliegue en un servidor

Fecha: 2026-12-28

## Decisiones
- **Un solo servidor con Docker Compose, sin nada propio de un proveedor.** La
  imagen sirve para amd64 y arm64, y un respaldo basta para mudarse.
- **El servidor no compila.** GitHub publica la imagen y el despliegue se inicia
  a mano. Compilar necesita más memoria que atender.
- **El servidor no tiene el código.** Los archivos que necesita viajan dentro de
  la imagen, en `/servidor`. Así, los dos son siempre de la misma versión. Un
  segundo repositorio habría que mantenerlo a mano y podría desfasarse.
- **Solo el proxy se publica.** La base está en una red sin internet, y la
  administración de las cuentas responde 404 desde afuera.
- **Las claves de administración solo llegan a `preparar`,** que termina antes
  de atender. Quien tome el servidor web no las encuentra en su entorno.
- **Los respaldos se cifran con una clave pública.** Quien entre al servidor no
  puede leer los anteriores.
- **El usuario `despliegue` maneja Docker, así que equivale a root.** Lo que
  protege el servidor es la llave SSH, no ese usuario.

## Medidas
Con Keycloak limitado a 600 MB, los cuatro servicios se probaron con un tope
común de 720 MB: 1.500 ingresos seguidos sin fallos ni reinicios. En ese tope ya
liberaban caché, así que 1 GB es el mínimo y necesita memoria de intercambio.
Con Rauthy, el tope común fue de 256 MB. Por eso es el que se usa: decisión 8.

Después se instaló con la guía en una máquina virtual de 512 MB, 1 procesador y
10 GB, con Ubuntu 24.04 y Docker incluidos. Con 3 GB de archivos y 10 personas
escuchando música usó hasta 264 MB de 457 disponibles, sin que el sistema cerrara
nada. Tras un corte brusco, todo volvió solo. La máquina era emulada, así que no
sirve para medir velocidad.

## Límites
- Un servidor es un punto único de falla. Para crecer, se separa la base y se
  agregan instancias de la plataforma, que no guardan estado local salvo el
  límite de peticiones.
