# 12. Registro de empresas, roles y planes

Fecha: 2026-12-30. Reemplaza la Demo abierta de la decisión 4.

## Registro
- **Cada empresa se registra sola y empieza en una demo de 14 días** con sus
  propios datos. No hay demo sin registro.
- **El super admin elige qué sistemas se ofrecen.** Mientras no marque ninguno,
  el registro está cerrado. Así se publica primero y se abre después.
- **Nada se crea hasta comprobar el correo:** con el enlace de la contraseña, o
  con Google. Un registro a nombre de otra persona no deja una cuenta suya.
- **La respuesta es la misma si el correo ya tenía cuenta.** A esa persona le
  llega un correo que lo explica. Nadie averigua quién es cliente.
- **Contra el abuso:** 2 demos por persona y un máximo de registros por hora
  para cada dirección, cada correo y en total.
- **Moneda y zona horaria salen del país,** que se propone según la zona horaria
  del equipo, sin pedir la ubicación.

## Roles
- **La jerarquía sale de los permisos, no de niveles.** Quien gestiona el equipo
  sin ser administrador solo alcanza roles con menos permisos que el suyo. No
  puede ascenderse ni quitar a un igual.
- **Solo un administrador cambia los roles, el plan y los datos de la empresa.**
- **El servidor decide y la pantalla lo refleja** con el campo `maneja`.

## Planes
- **Los planes son filas de una tabla.** Sus cantidades se cambian en el panel,
  y a una empresa se le puede acordar otra.
- **Se limitan cuatro cosas que cualquiera entiende:** personas, registros
  guardados, movimientos del mes y espacio en archivos. Cada una se muestra con
  su porcentaje, y desde el 80 % se avisa.
- **El límite principal son los movimientos del mes,** como los pedidos por mes de
  Zoho Inventory. El de registros es holgado, porque se acumulan: una venta de 3
  productos guarda 8. Con uso máximo, Básico llega al suyo en unos 10 meses y Pro
  en unos 6. Ahí se acuerda otra cantidad con la empresa o se archiva lo antiguo.
- **Los cuenta el SDK, no el módulo.** Un módulo nuevo queda limitado sin
  escribir nada. PostgreSQL ya lleva la cuenta de filas por conexión, así que
  no se recorren las tablas. `preparar` vuelve a contar todo en cada despliegue.
- **Al llegar a un límite solo se impide agregar.** Ver, corregir y borrar
  siempre se puede. Hay un 10 % de margen para terminar lo empezado.
- **Al vencer, la empresa queda en solo lectura.** No se borra nada.
- **Un plan se pide y el super admin lo activa.** No hay cobros todavía.

## Límites
- Un movimiento es una transacción que llama a `tx.Auditar`. Lo que un módulo no
  audita no cuenta como movimiento, aunque sus filas sí.
- El contador de registros hace esperar a dos escrituras simultáneas de la misma
  empresa en el mismo módulo, solo mientras se confirma la primera.
- El límite de personas incluye las invitaciones pendientes.
- Las muestras de la Demo anterior quedan en las tablas de cada módulo, sin
  empresa que las lea.
