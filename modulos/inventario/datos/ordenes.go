package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

const deLaLista = ` FROM inventario.orden o LEFT JOIN inventario.contacto k ON k.id = o.contacto_id
	WHERE o.tipo = $1 AND ($2 = '' OR k.busca LIKE ALL ($3::text[]) OR o.numero::text = ltrim(regexp_replace($2, '^[VvCc]-', ''), '0'))
	  AND ($4::uuid IS NULL OR o.contacto_id = $4::uuid)`

// FiltroOrdenes de la lista de ventas o compras.
type FiltroOrdenes struct {
	Tipo, Busca string
	// Estado es "" (todas), "pendientes", "porpagar" o uno de los estados.
	Estado   string
	Contacto *string
}

func (f FiltroOrdenes) estado() string {
	switch f.Estado {
	case "porpagar":
		return ` AND o.saldo > 0`
	case "pendientes":
		return ` AND o.estado IN ('confirmada', 'parcial')`
	case dominio.Borrador, dominio.Completa, dominio.Anulada:
		return ` AND o.estado = '` + f.Estado + `'`
	}
	return ""
}

func (f FiltroOrdenes) args() []any {
	return []any{f.Tipo, f.Busca, dominio.Patrones(f.Busca), f.Contacto}
}

// Ordenes devuelve las más nuevas primero.
func Ordenes(tx sdk.Tx, cur sdk.Cursor, f FiltroOrdenes) ([]dominio.OrdenResumen, error) {
	return sdk.Filas[dominio.OrdenResumen](tx, `
		SELECT o.id::text, o.numero, o.estado, coalesce(k.nombre, '') AS contacto, o.fecha::text, o.total::text, o.saldo::text`+deLaLista+f.estado()+`
		  AND ($5::uuid IS NULL OR o.id < $5::uuid) ORDER BY o.id DESC LIMIT $6`, append(f.args(), cur.Despues, cur.Limite+1)...)
}

// ContarOrdenes dice cuántas tiene la lista.
func ContarOrdenes(tx sdk.Tx, f FiltroOrdenes) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*)`+deLaLista+f.estado(), f.args()...)
}

// Orden devuelve una con sus productos.
func Orden(tx sdk.Tx, tipo, id string) (dominio.Orden, error) {
	o, err := sdk.Fila[dominio.Orden](tx, `
		SELECT o.id::text, o.numero, o.estado, o.contacto_id::text, coalesce(k.nombre, '') AS contacto,
		  coalesce(k.documento, '') AS contacto_documento, coalesce(k.telefono, '') AS contacto_telefono,
		  o.almacen_id::text, w.nombre AS almacen, o.fecha::text, o.nota, o.subtotal::text, o.descuento::text, o.total::text,
		  o.devuelto::text AS valor_devuelto, o.pagado::text, o.saldo::text, o.version, o.hecho_por, o.creado_en
		FROM inventario.orden o JOIN inventario.almacen w ON w.id = o.almacen_id LEFT JOIN inventario.contacto k ON k.id = o.contacto_id
		WHERE o.id = $1 AND o.tipo = $2`, id, tipo)
	if err != nil {
		return o, err
	}
	if o.Pagos, err = pagosDe(tx, tipo, id); err != nil {
		return o, err
	}
	o.Lineas, err = sdk.Filas[dominio.Linea](tx, `
		SELECT l.id::text, l.articulo_id::text, l.descripcion, a.sku, a.unidad, trim_scale(l.cantidad)::text AS cantidad,
		  trim_scale(l.precio)::text AS precio, round(l.cantidad * l.precio, 2)::text AS importe,
		  trim_scale(l.hecho)::text AS hecho, trim_scale(l.devuelto)::text AS devuelto, trim_scale(coalesce(e.cantidad, 0))::text AS existencia
		FROM inventario.orden_linea l JOIN inventario.articulo a ON a.id = l.articulo_id
		LEFT JOIN inventario.existencia e ON e.articulo_id = l.articulo_id AND e.almacen_id = $2
		WHERE l.orden_id = $1 ORDER BY l.posicion`, id, o.AlmacenID)
	return o, err
}

// CrearOrden la numera y guarda. Si la clave ya se usó devuelve la orden que
// había, sin crear otra, con nueva en false.
func CrearOrden(tx sdk.Tx, tipo string, d dominio.DatosOrden, quien string) (id string, nueva bool, err error) {
	if err := comprobarContacto(tx, tipo, d.ContactoID); err != nil {
		return "", false, err
	}
	if d.ContactoID != "" {
		if err := cuentas(tx, tipo, d.ContactoID); err != nil {
			return "", false, err
		}
	}
	almacen, err := almacenActivo(tx, d.AlmacenID, "almacen_id")
	if err != nil {
		return "", false, err
	}
	// La numeración también hace esperar a un envío repetido que llega a la vez.
	numero, err := siguiente(tx, tipo, 1)
	if err != nil {
		return "", false, err
	}
	type previa struct{ ID, Tipo string }
	ps, err := sdk.Filas[previa](tx, `SELECT id::text, tipo FROM inventario.orden WHERE clave = $1`, d.Clave)
	if err != nil {
		return "", false, err
	}
	if len(ps) > 0 {
		if ps[0].Tipo != tipo {
			return "", false, sdk.ErrConflicto("Vuelve a abrir la pantalla e intenta de nuevo.")
		}
		_, err := siguiente(tx, tipo, -1)
		return ps[0].ID, false, err
	}
	id, err = sdk.Valor[string](tx, `
		INSERT INTO inventario.orden (tipo, numero, estado, contacto_id, almacen_id, fecha, nota, clave, hecho_por, creado_por)
		VALUES ($1, $2, $3, nullif($4, '')::uuid, $5, $6::text::date, $7, $8, $9, $10) RETURNING id::text`,
		tipo, numero, estadoInicial(d.Accion), d.ContactoID, almacen, d.Fecha, d.Nota, d.Clave, quien, tx.UsuarioID())
	if err != nil {
		return "", false, traducirOrden(err)
	}
	if err := guardarLineas(tx, id, d); err != nil {
		return "", false, err
	}
	if err := cobrarAlGuardar(tx, tipo, id, d, quien); err != nil {
		return "", false, err
	}
	if d.ContactoID != "" {
		if err := cruzar(tx, tipo, d.ContactoID, d.Fecha, quien); err != nil {
			return "", false, err
		}
	}
	return id, true, alCompletar(tx, tipo, id, d, 1, quien)
}

func estadoInicial(accion string) string {
	if accion == dominio.AlBorrador {
		return dominio.Borrador
	}
	return dominio.Confirmada
}

func alCompletar(tx sdk.Tx, tipo, id string, d dominio.DatosOrden, version int, quien string) error {
	if d.Accion != dominio.AlCompletar {
		return nil
	}
	return Mover(tx, tipo, id, dominio.Paso{Version: version, Fecha: d.Fecha}, false, quien)
}

func comprobarContacto(tx sdk.Tx, tipo, id string) error {
	if id == "" {
		return nil
	}
	quien := tipoContacto(tipo)
	bien, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM inventario.contacto WHERE id = $1 AND tipo = $2)`, id, quien)
	if err == nil && !bien {
		err = sdk.ErrDatos(map[string]string{"contacto_id": "Elige un " + quien + " de la lista."})
	}
	return err
}

func traducirOrden(err error) error {
	if sdk.EsReferencia(err, "orden_contacto") {
		return sdk.ErrDatos(map[string]string{"contacto_id": "Elige a alguien de la lista."})
	}
	return err
}

// guardarLineas escribe los productos y calcula el subtotal. Cada importe se
// redondea a centavos, y el subtotal es la suma de lo que se ve.
func guardarLineas(tx sdk.Tx, id string, d dominio.DatosOrden) error {
	var articulos, cantidades, precios []string
	for _, l := range d.Lineas {
		articulos, cantidades, precios = append(articulos, l.ArticuloID), append(cantidades, l.Cantidad), append(precios, l.Precio)
	}
	n, err := tx.Ejecutar(`
		INSERT INTO inventario.orden_linea (orden_id, posicion, articulo_id, descripcion, cantidad, precio)
		SELECT $1, x.n, a.id, a.nombre, x.cantidad, x.precio
		FROM unnest($2::text[]::uuid[], $3::text[]::numeric[], $4::text[]::numeric[]) WITH ORDINALITY AS x(articulo_id, cantidad, precio, n)
		JOIN inventario.articulo a ON a.id = x.articulo_id`, id, articulos, cantidades, precios)
	if err != nil {
		return err
	}
	if n != int64(len(d.Lineas)) {
		return sdk.ErrDatos(map[string]string{"lineas": "Uno de los productos ya no existe. Quítalo y vuelve a elegirlo."})
	}
	subtotal, err := sdk.Valor[string](tx, `SELECT sum(round(cantidad * precio, 2))::text FROM inventario.orden_linea WHERE orden_id = $1`, id)
	if err != nil {
		return err
	}
	n, err = tx.Ejecutar(`
		UPDATE inventario.orden SET subtotal = $2::text::numeric, descuento = $3::text::numeric
		WHERE id = $1 AND $3::text::numeric <= $2::text::numeric`, id, subtotal, d.Descuento)
	if err == nil && n == 0 {
		err = sdk.ErrDatos(map[string]string{"descuento": "El descuento no puede ser mayor que el subtotal."})
	}
	return err
}

type cabecera struct {
	Estado, AlmacenID string
	Version           int
}

// tomar bloquea la orden y comprueba que nadie la cambió desde que se mostró.
func tomar(tx sdk.Tx, tipo, id string, version int) (cabecera, error) {
	c, err := sdk.Fila[cabecera](tx, `SELECT estado, almacen_id::text, version FROM inventario.orden WHERE id = $1 AND tipo = $2 FOR UPDATE`, id, tipo)
	if err == nil && c.Version != version {
		err = sdk.ErrConflicto("Esto cambió mientras lo veías. Recarga la página y revisa antes de continuar.")
	}
	return c, err
}

// ActualizarOrden cambia todo, mientras no se haya entregado ni recibido nada.
func ActualizarOrden(tx sdk.Tx, tipo, id string, d dominio.DatosOrden, quien string) error {
	c, err := tomar(tx, tipo, id, d.Version)
	if err != nil {
		return err
	}
	if !dominio.SePuedeModificar(c.Estado) {
		return sdk.ErrConflicto("Ya no se puede modificar, porque tiene entregas o está cerrada.")
	}
	if c.Estado == dominio.Confirmada && d.Accion == dominio.AlBorrador {
		d.Accion = dominio.AlConfirmar // una orden confirmada no vuelve a borrador
	}
	almacen, err := almacenActivo(tx, d.AlmacenID, "almacen_id")
	if err != nil {
		return err
	}
	if err := comprobarContacto(tx, tipo, d.ContactoID); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`DELETE FROM inventario.orden_linea WHERE orden_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE inventario.orden SET estado = $2, contacto_id = nullif($3, '')::uuid, almacen_id = $4, fecha = $5::text::date, nota = $6,
		  subtotal = 0, descuento = 0, version = version + 1 WHERE id = $1`,
		id, estadoInicial(d.Accion), d.ContactoID, almacen, d.Fecha, d.Nota); err != nil {
		return err
	}
	if err := guardarLineas(tx, id, d); err != nil {
		return err
	}
	if err := cobrarAlGuardar(tx, tipo, id, d, quien); err != nil {
		return err
	}
	return alCompletar(tx, tipo, id, d, d.Version+1, quien)
}

// EliminarOrden borra un borrador. Lo confirmado se anula, para que quede.
func EliminarOrden(tx sdk.Tx, tipo, id string) error {
	n, err := tx.Ejecutar(`DELETE FROM inventario.orden WHERE id = $1 AND tipo = $2 AND estado = 'borrador'`, id, tipo)
	if err != nil || n > 0 {
		return err
	}
	if _, err := Orden(tx, tipo, id); err != nil {
		return err
	}
	return sdk.ErrConflicto("Solo se eliminan los borradores. Lo demás se anula.")
}

// Confirmar pasa un borrador a pendiente de entregar o recibir.
func Confirmar(tx sdk.Tx, tipo, id string, version int) error {
	c, err := tomar(tx, tipo, id, version)
	if err != nil {
		return err
	}
	if c.Estado != dominio.Borrador {
		return sdk.ErrConflicto("Ya estaba confirmada.")
	}
	return cambiarEstado(tx, id, dominio.Confirmada)
}

func cambiarEstado(tx sdk.Tx, id, estado string) error {
	_, err := tx.Ejecutar(`UPDATE inventario.orden SET estado = $2, version = version + 1 WHERE id = $1`, id, estado)
	return err
}

// Mover entrega una venta o recibe una compra, o registra lo que vuelve si
// devuelve es true. Sin líneas es todo lo que falta.
func Mover(tx sdk.Tx, tipo, id string, p dominio.Paso, devuelve bool, quien string) error {
	c, err := tomar(tx, tipo, id, p.Version)
	if err != nil {
		return err
	}
	if !devuelve && !dominio.SePuedeMover(c.Estado) {
		return sdk.ErrConflicto("No tiene nada pendiente.")
	}
	if devuelve && !dominio.SePuedeDevolver(c.Estado) {
		return sdk.ErrConflicto("Todavía no hay nada que devolver.")
	}
	if err := moverLineas(tx, tipo, id, c, p, devuelve, quien); err != nil {
		return err
	}
	if err := reembolsar(tx, tipo, id, p, quien); err != nil {
		return err
	}
	if devuelve {
		return cambiarEstado(tx, id, c.Estado)
	}
	falta, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM inventario.orden_linea WHERE orden_id = $1 AND hecho < cantidad)`, id)
	if err != nil {
		return err
	}
	if falta {
		return cambiarEstado(tx, id, dominio.Parcial)
	}
	return cambiarEstado(tx, id, dominio.Completa)
}

func moverLineas(tx sdk.Tx, tipo, id string, c cabecera, p dominio.Paso, devuelve bool, quien string) error {
	var ids, cantidades []string
	for _, l := range p.Lineas {
		ids, cantidades = append(ids, l.LineaID), append(cantidades, l.Cantidad)
	}
	type fila struct {
		ID, ArticuloID, Descripcion, Cantidad, Limite, Importe, Suma string
		Excede                                                       bool
		Costo                                                        *string
	}
	// El importe reparte el descuento. Se redondea la suma acumulada y no cada
	// línea, para que al entregar todo dé exactamente el total de la orden.
	fs, err := sdk.Filas[fila](tx, `
		WITH l AS (
		  SELECT l.*, CASE WHEN $4 THEN l.hecho - l.devuelto ELSE l.cantidad - l.hecho END AS limite,
		    CASE WHEN o.subtotal > 0 THEN o.total / o.subtotal ELSE 1 END AS parte
		  FROM inventario.orden_linea l JOIN inventario.orden o ON o.id = l.orden_id WHERE l.orden_id = $1
		), q AS (
		  SELECT l.*, coalesce(p.cantidad, l.limite) AS mueve
		  FROM l LEFT JOIN unnest($2::text[]::uuid[], $3::text[]::numeric[]) AS p(id, cantidad) ON p.id = l.id
		  WHERE cardinality($2::text[]) = 0 OR p.id IS NOT NULL
		), s AS (
		  SELECT q.*, round(sum(round(mueve * precio, 2) * parte) OVER (ORDER BY posicion), 2) AS suma FROM q WHERE mueve > 0
		)
		SELECT id::text, articulo_id::text, descripcion, trim_scale(mueve)::text AS cantidad, trim_scale(limite)::text AS limite, mueve > limite AS excede,
		  (suma - lag(suma, 1, 0) OVER (ORDER BY posicion))::text AS importe, suma::text,
		  CASE WHEN $5 = 'compra' THEN round(precio * parte, 4)::text
		       WHEN $4 THEN (SELECT round(sum(m.cantidad * m.costo) / sum(m.cantidad), 4)::text FROM inventario.movimiento m WHERE m.linea_id = s.id AND m.tipo = 'venta') END AS costo
		FROM s ORDER BY posicion`, id, noNulo(ids), noNulo(cantidades), devuelve, tipo)
	if err != nil {
		return err
	}
	if len(p.Lineas) > 0 && len(fs) != len(p.Lineas) {
		return sdk.ErrNoEncontrado()
	}
	sale := (tipo == dominio.Venta) != devuelve
	columna, o := "hecho", origen{tipo: tipo, fecha: p.Fecha, orden: &id, quien: quien}
	if devuelve {
		columna, o.tipo = "devuelto", "devolucion_"+tipo
	}
	var cs []cambio
	ids, cantidades = nil, nil
	for _, f := range fs {
		if f.Excede {
			return sdk.ErrConflicto("De «" + f.Descripcion + "» solo quedan " + f.Limite + " por registrar.")
		}
		x := cambio{articulo: f.ArticuloID, almacen: c.AlmacenID, cantidad: f.Cantidad, costo: f.Costo, importe: f.Importe, linea: &f.ID}
		if sale {
			x.cantidad = "-" + x.cantidad
		}
		if devuelve {
			x.importe = "-" + x.importe
		}
		cs = append(cs, x)
		ids, cantidades = append(ids, f.ID), append(cantidades, f.Cantidad)
	}
	if err := mover(tx, o, cs); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE inventario.orden_linea l SET `+columna+` = l.`+columna+` + p.cantidad
		FROM unnest($1::text[]::uuid[], $2::text[]::numeric[]) AS p(id, cantidad) WHERE l.id = p.id`, noNulo(ids), noNulo(cantidades)); err != nil || !devuelve || len(fs) == 0 {
		return err
	}
	// Al volver todo es el total exacto, sin centavos sueltos por redondear en partes.
	_, err = tx.Ejecutar(`
		UPDATE inventario.orden o SET devuelto = CASE WHEN EXISTS (SELECT 1 FROM inventario.orden_linea l WHERE l.orden_id = o.id AND l.devuelto < l.cantidad)
		  THEN least(o.devuelto + $2::text::numeric, o.total) ELSE o.total END
		WHERE o.id = $1`, id, fs[len(fs)-1].Suma)
	return err
}

func noNulo(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Cerrar da por terminada una orden a medias: lo que faltaba ya no se espera.
func Cerrar(tx sdk.Tx, tipo, id string, p dominio.Paso, quien string) error {
	c, err := tomar(tx, tipo, id, p.Version)
	if err != nil {
		return err
	}
	if c.Estado != dominio.Parcial {
		return sdk.ErrConflicto("Solo se cierra lo que está a medias.")
	}
	if _, err := tx.Ejecutar(`UPDATE inventario.orden_linea SET cantidad = hecho WHERE orden_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE inventario.orden o SET subtotal = n.subtotal,
		  descuento = CASE WHEN o.subtotal > 0 THEN least(round(o.descuento * n.subtotal / o.subtotal, 2), n.subtotal) ELSE 0 END
		FROM (SELECT sum(round(cantidad * precio, 2)) AS subtotal FROM inventario.orden_linea WHERE orden_id = $1) n WHERE o.id = $1`, id); err != nil {
		return err
	}
	if err := reembolsar(tx, tipo, id, p, quien); err != nil {
		return err
	}
	return cambiarEstado(tx, id, dominio.Completa)
}

// Anular deshace una orden: lo entregado vuelve al almacén y lo recibido sale.
func Anular(tx sdk.Tx, tipo, id string, p dominio.Paso, quien string) error {
	c, err := tomar(tx, tipo, id, p.Version)
	if err != nil {
		return err
	}
	if c.Estado == dominio.Borrador || c.Estado == dominio.Anulada {
		return sdk.ErrConflicto("No hay nada que anular.")
	}
	p.Lineas = nil
	if err := moverLineas(tx, tipo, id, c, p, true, quien); err != nil {
		return err
	}
	if err := cambiarEstado(tx, id, dominio.Anulada); err != nil {
		return err
	}
	return reembolsar(tx, tipo, id, p, quien)
}
