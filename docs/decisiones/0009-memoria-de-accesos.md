# 9. Memoria de accesos

Fecha: 2026-12-30

## Decisiones
- **La plataforma recuerda hasta 5 minutos quién es cada sesión y qué puede
  hacer.** Antes leía las dos cosas de la base en cada petición. La copia nunca
  dura más que la sesión ni pasa de la siguiente renovación con el proveedor de
  identidad, que es cada 4 minutos.
- **Todo cambio vacía la copia completa.** Cualquier petición a la plataforma
  que no sea de lectura la borra al terminar. Así quitar un permiso, un módulo o
  una cuenta sigue siendo inmediato, y una ruta nueva no puede olvidarse de
  hacerlo. Volver a llenarla cuesta dos consultas por sesión. Lo que se escribe
  dentro de un módulo no la toca, porque no cambia accesos.
- **La sesión de un super admin no se recuerda.** Son pocas y su acceso es total.
- **Los datos de los módulos no se guardan en memoria.** Podrían mostrarse
  desactualizados, y la memoria del servidor es poca.
- **No se usa Redis.** Con una instancia no aporta nada y gasta memoria.

## Consecuencias
- Un cambio hecho a mano en la base puede tardar hasta 5 minutos. Para que valga
  ya, reinicia la plataforma.
- La última actividad se anota al volver a leer la sesión, no cada minuto. El
  cierre por inactividad puede llegar hasta 5 minutos antes, nunca después.
- **Antes de poner una segunda instancia** hay que avisar a las demás cuando una
  se vacía, por ejemplo con `LISTEN/NOTIFY` de PostgreSQL. Sin eso, un acceso
  quitado en una seguiría valiendo hasta 5 minutos en otra.
