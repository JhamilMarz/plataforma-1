# Inventario

## Para qué sirve
Vender, comprar y saber qué hay, dónde está, cuánto se gana y quién debe. Está
pensado para tiendas y pequeños mayoristas de América: venta de mostrador, cobro
en efectivo o QR, fiado y caja por turnos. También cubre pedidos, entregas
parciales y varios almacenes.

## Entidades
- Artículo: un producto. Cada talla o color es un artículo, unido a los demás
  por `grupo_id`. Guarda su existencia total y su costo promedio.
- Almacén y existencia: cuánto hay de un artículo en cada lugar.
- Orden y línea: una venta o una compra. Es la misma tabla, con `tipo`.
- Movimiento: cada cambio de existencias. No se modifica ni se borra.
- Contacto: cliente o proveedor.
- Pago: cada entrada o salida de dinero. No se modifica ni se borra.
- Turno: la caja de una persona, de que la abre a que la cierra.

## Reglas
### Existencias
- Solo `datos.mover` las cambia, y siempre deja un movimiento. Nunca quedan en
  negativo: si no alcanza, la venta se rechaza completa y dice cuánto hay.
- Sin existencias sí se puede confirmar una venta para entregar después. Lo
  confirmado y sin entregar se resta de lo disponible.
- El costo es el promedio ponderado de lo recibido. Una venta guarda el costo de
  ese momento, y una devolución vuelve con ese mismo costo.
- Un ajuste es la cantidad contada, no la diferencia. Se rechaza si la cantidad
  cambió mientras la persona contaba.
- El almacén «Principal» se crea solo la primera vez que hace falta.

### Ventas y compras
- Estados: borrador, confirmada, parcial, completa y anulada. Un borrador de
  venta es una cotización y no aparta nada.
- Se modifica hasta la primera entrega. Después se devuelve, se cierra lo que
  falta o se anula. Una compra no se anula si su mercadería ya se vendió.
- La pantalla crea una `clave` para cada orden y cada pago: repetir el envío no
  los repite. `version` evita pisar el cambio de otra persona.

### Dinero
- El módulo anota con qué se pagó. No cobra ni se conecta con bancos, y no emite
  facturas fiscales.
- El saldo de una orden es su total, menos lo devuelto, menos lo pagado. Negativo
  es dinero a favor.
- Sin cliente o proveedor hay que pagar todo al entregar: no hay a quién
  apuntarle la deuda. Al devolver, el dinero tampoco puede quedar a favor.
- Un abono paga primero lo más antiguo, y no puede ser mayor que la deuda. Lo que
  alguien tiene a favor se usa solo en su siguiente venta.
- La deuda de antes de usar el sistema es una orden sin líneas. No cuenta como
  venta.
- Un pago equivocado se anula con otro contrario.

### Caja
- Cada persona tiene la suya y responde por su efectivo. Solo una abierta a la vez.
- Es opcional: sin caja abierta también se vende, y ese cobro no entra en ningún
  turno.
- Quien no tiene `reportes` no ve cuánto efectivo debería haber hasta que cuenta
  y cierra.

### Permisos
- El costo y la ganancia solo los ve quien tiene `reportes` o `comprar`.
- Devolver, anular y reembolsar exigen `anular`, además de `vender` o `comprar`.

### Importar
- El navegador lee el .xlsx o .csv y envía partes de 500 filas. Importar dos veces
  el mismo archivo no duplica nada, y nunca cambia existencias ya cargadas.
- Un producto se reconoce por su SKU, su código de barras o, sin ellos, su nombre.
- Las fotos se nombran con el SKU o el código. El navegador las achica a 480
  píxeles, unos 30 KB, y el servidor no las procesa.

## Volumen medido
Con 100.000 productos y 100.000 ventas en una computadora de desarrollo:
importar los productos toma 50 segundos, buscar menos de 0,1, vender 0,03 y la
pantalla de inicio 0,2. La base ocupa unos 135 MB solo por los productos, y
100.000 fotos ocupan unos 3 GB: en un servidor de 10 GB, el espacio de cada
empresa lo limita su plan.

## Fuera de alcance
Lotes y vencimientos, números de serie, factura fiscal, vender sin conexión,
tienda en línea, combos y listas de precios.

## Decisiones
- `articulo.existencia`, `articulo.costo` y `orden.pagado` repiten lo que ya dicen
  los movimientos y los pagos, para listar sin sumar. Las pruebas comprueban que
  coinciden.
- Las fechas las pone el navegador, porque el servidor no conoce la zona horaria.
- Los montos usan la moneda de la empresa cuando la plataforma la informa.
