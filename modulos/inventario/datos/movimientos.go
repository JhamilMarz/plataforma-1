package datos

import (
	"fmt"

	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// origen es lo común a todas las filas de una operación.
type origen struct {
	tipo, fecha         string
	orden               *string
	motivo, nota, quien string
}

// cambio es cuánto entra (positivo) o sale (negativo) de un almacén. Cada par
// de producto y almacén aparece una sola vez por operación.
type cambio struct {
	articulo, almacen, cantidad string
	// costo de una unidad. nil usa el promedio actual y no lo cambia.
	costo   *string
	importe string
	linea   *string
}

// bloquear impide que otra operación cambie estos productos hasta terminar.
// Siempre en el mismo orden, para que dos operaciones no se esperen entre sí.
func bloquear(tx sdk.Tx, ids []string) error {
	_, err := tx.Ejecutar(`SELECT 1 FROM inventario.articulo WHERE id = ANY ($1::text[]::uuid[]) ORDER BY id FOR UPDATE`, ids)
	return err
}

const cambiosSQL = `unnest($1::text[]::uuid[], $2::text[]::uuid[], $3::text[]::numeric[]) AS c(articulo_id, almacen_id, cantidad)`

// mover es la única función que cambia existencias. Actualiza el almacén, el
// total y el costo promedio del producto, y deja el movimiento.
func mover(tx sdk.Tx, o origen, cs []cambio) error {
	if len(cs) == 0 {
		return nil
	}
	var articulos, almacenes, cantidades, importes []string
	var costos, lineas []*string
	for _, c := range cs {
		articulos, almacenes, cantidades = append(articulos, c.articulo), append(almacenes, c.almacen), append(cantidades, c.cantidad)
		costos, lineas = append(costos, c.costo), append(lineas, c.linea)
		if c.importe == "" {
			c.importe = "0"
		}
		importes = append(importes, c.importe)
	}
	if err := bloquear(tx, articulos); err != nil {
		return err
	}
	type falta struct{ Nombre, Almacen, Hay string }
	faltan, err := sdk.Filas[falta](tx, `
		SELECT a.nombre, m.nombre AS almacen, trim_scale(coalesce(e.cantidad, 0))::text || ' ' || a.unidad AS hay
		FROM `+cambiosSQL+`
		JOIN inventario.articulo a ON a.id = c.articulo_id
		JOIN inventario.almacen m ON m.id = c.almacen_id
		LEFT JOIN inventario.existencia e ON e.articulo_id = c.articulo_id AND e.almacen_id = c.almacen_id
		WHERE c.cantidad < 0 AND coalesce(e.cantidad, 0) + c.cantidad < 0
		ORDER BY a.nombre LIMIT 3`, articulos, almacenes, cantidades)
	if err != nil {
		return err
	}
	if len(faltan) > 0 {
		mensaje := "No alcanza lo que hay."
		for _, f := range faltan {
			mensaje += fmt.Sprintf(" De «%s» quedan %s en %s.", f.Nombre, f.Hay, f.Almacen)
		}
		return sdk.ErrConflicto(mensaje)
	}
	if _, err := tx.Ejecutar(`
		INSERT INTO inventario.existencia (articulo_id, almacen_id)
		SELECT articulo_id, almacen_id FROM `+cambiosSQL+` ON CONFLICT DO NOTHING`, articulos, almacenes, cantidades); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE inventario.existencia e SET cantidad = e.cantidad + c.cantidad FROM `+cambiosSQL+`
		WHERE e.articulo_id = c.articulo_id AND e.almacen_id = c.almacen_id`, articulos, almacenes, cantidades); err != nil {
		return err
	}
	// El movimiento se anota antes de cambiar el promedio, porque lo que sale
	// vale el promedio que tenía.
	if _, err := tx.Ejecutar(`
		INSERT INTO inventario.movimiento (fecha, tipo, articulo_id, almacen_id, cantidad, saldo, costo, importe, orden_id, linea_id, motivo, nota, hecho_por, creado_por)
		SELECT $7::text::date, $8, c.articulo_id, c.almacen_id, c.cantidad, e.cantidad, coalesce(c.costo, a.costo), c.importe, $9::text::uuid, c.linea_id, $10, $11, $12, $13
		FROM unnest($1::text[]::uuid[], $2::text[]::uuid[], $3::text[]::numeric[], $4::text[]::numeric[], $5::text[]::numeric[], $6::text[]::uuid[])
		  WITH ORDINALITY AS c(articulo_id, almacen_id, cantidad, costo, importe, linea_id, n)
		JOIN inventario.articulo a ON a.id = c.articulo_id
		JOIN inventario.existencia e ON e.articulo_id = c.articulo_id AND e.almacen_id = c.almacen_id
		ORDER BY c.n`,
		articulos, almacenes, cantidades, costos, importes, lineas,
		o.fecha, o.tipo, o.orden, o.motivo, o.nota, o.quien, tx.UsuarioID()); err != nil {
		return err
	}
	// Costo promedio ponderado. Si al sacar una compra no queda con qué
	// calcularlo, se conserva el que había.
	_, err = tx.Ejecutar(`
		UPDATE inventario.articulo a SET
		  existencia = a.existencia + c.cantidad,
		  costo = CASE WHEN c.valor IS NOT NULL AND a.existencia + c.cantidad > 0 AND a.existencia * a.costo + c.valor >= 0
		    THEN round((a.existencia * a.costo + c.valor) / (a.existencia + c.cantidad), 4) ELSE a.costo END
		FROM (SELECT articulo_id, sum(cantidad) AS cantidad, sum(cantidad * costo) AS valor
		      FROM unnest($1::text[]::uuid[], $2::text[]::numeric[], $3::text[]::numeric[]) AS x(articulo_id, cantidad, costo)
		      GROUP BY 1) c
		WHERE a.id = c.articulo_id`, articulos, cantidades, costos)
	return err
}

const cambio409 = "Las existencias cambiaron mientras lo hacías. Revisa la cantidad actual e intenta de nuevo."

// comprobarExistencia falla si ya no hay lo que la persona veía.
func comprobarExistencia(tx sdk.Tx, articulo, almacen, esperada string) error {
	n, err := sdk.Valor[int](tx, `SELECT count(*) FROM inventario.articulo WHERE id = $1`, articulo)
	if err != nil {
		return err
	}
	if n == 0 {
		return sdk.ErrNoEncontrado()
	}
	if err := bloquear(tx, []string{articulo}); err != nil {
		return err
	}
	igual, err := sdk.Valor[bool](tx, `
		SELECT coalesce((SELECT cantidad FROM inventario.existencia WHERE articulo_id = $1 AND almacen_id = $2), 0) = $3::text::numeric`,
		articulo, almacen, esperada)
	if err == nil && !igual {
		err = sdk.ErrConflicto(cambio409)
	}
	return err
}

// Ajustar deja en el almacén la cantidad contada.
func Ajustar(tx sdk.Tx, articulo string, d dominio.Ajuste, quien string) error {
	if _, err := almacenActivo(tx, d.AlmacenID, "almacen_id"); err != nil {
		return err
	}
	if err := comprobarExistencia(tx, articulo, d.AlmacenID, d.Esperada); err != nil {
		return err
	}
	diferencia, err := sdk.Valor[string](tx, `SELECT trim_scale($1::text::numeric - $2::text::numeric)::text`, d.Cantidad, d.Esperada)
	if err != nil {
		return err
	}
	if diferencia == "0" {
		return sdk.ErrDatos(map[string]string{"cantidad": "Es la misma cantidad que ya hay."})
	}
	return mover(tx, origen{tipo: "ajuste", fecha: d.Fecha, motivo: d.Motivo, nota: d.Nota, quien: quien},
		[]cambio{{articulo: articulo, almacen: d.AlmacenID, cantidad: diferencia}})
}

// Trasladar pasa un producto de un almacén a otro.
func Trasladar(tx sdk.Tx, articulo string, d dominio.Traslado, quien string) error {
	if _, err := almacenActivo(tx, d.Desde, "desde"); err != nil {
		return err
	}
	if _, err := almacenActivo(tx, d.Hacia, "hacia"); err != nil {
		return err
	}
	if err := comprobarExistencia(tx, articulo, d.Desde, d.Esperada); err != nil {
		return err
	}
	return mover(tx, origen{tipo: "traslado", fecha: d.Fecha, nota: d.Nota, quien: quien}, []cambio{
		{articulo: articulo, almacen: d.Desde, cantidad: "-" + d.Cantidad},
		{articulo: articulo, almacen: d.Hacia, cantidad: d.Cantidad},
	})
}

// Movimientos devuelve los más nuevos primero, de un producto o de todos.
func Movimientos(tx sdk.Tx, cur sdk.Cursor, articulo *string, tipo string) ([]dominio.Movimiento, error) {
	return sdk.Filas[dominio.Movimiento](tx, `
		SELECT m.id::text, m.fecha::text, m.tipo, m.articulo_id::text, a.nombre AS articulo, a.unidad, w.nombre AS almacen,
		  trim_scale(m.cantidad)::text AS cantidad, trim_scale(m.saldo)::text AS saldo,
		  m.orden_id::text, o.numero, m.motivo, m.nota, m.hecho_por, m.creado_en
		FROM inventario.movimiento m
		JOIN inventario.articulo a ON a.id = m.articulo_id
		JOIN inventario.almacen w ON w.id = m.almacen_id
		LEFT JOIN inventario.orden o ON o.id = m.orden_id
		WHERE ($1::uuid IS NULL OR m.articulo_id = $1::uuid) AND ($2 = '' OR m.tipo = $2) AND ($3::uuid IS NULL OR m.id < $3::uuid)
		ORDER BY m.id DESC LIMIT $4`, articulo, tipo, cur.Despues, cur.Limite+1)
}
