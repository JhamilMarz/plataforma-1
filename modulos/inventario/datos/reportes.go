package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// Ver dice qué partes del resumen puede ver la persona.
type Ver struct{ Dinero, Ventas, Compras bool }

const deVentas = `m.tipo IN ('venta', 'devolucion_venta')`

// Resumen de la pantalla de inicio. hoy es la fecha de la persona.
func Resumen(tx sdk.Tx, hoy string, v Ver) (dominio.Resumen, error) {
	r := dominio.Resumen{Dias: []dominio.VentasDia{}, MasVendidos: []dominio.MasVendido{}}
	type cuentas struct {
		Articulos, PorReponer, Agotados int
		Valor                           string
	}
	c, err := sdk.Fila[cuentas](tx, `
		SELECT count(*) AS articulos, count(*) FILTER (WHERE minimo > 0 AND existencia <= minimo) AS por_reponer,
		  count(*) FILTER (WHERE existencia = 0) AS agotados, coalesce(round(sum(existencia * costo), 2), 0)::text AS valor
		FROM inventario.articulo WHERE activo`)
	if err != nil {
		return r, err
	}
	r.Articulos, r.PorReponer, r.Agotados = c.Articulos, c.PorReponer, c.Agotados
	for _, p := range []struct {
		ver  bool
		tipo string
		en   **int
	}{{v.Ventas, dominio.Venta, &r.PorEntregar}, {v.Compras, dominio.Compra, &r.PorRecibir}} {
		if p.ver {
			n, err := ContarOrdenes(tx, FiltroOrdenes{Tipo: p.tipo, Estado: "pendientes"})
			if err != nil {
				return r, err
			}
			*p.en = &n
		}
	}
	for _, p := range []struct {
		ver  bool
		tipo string
		en   **string
	}{{v.Ventas, dominio.Venta, &r.PorCobrar}, {v.Compras, dominio.Compra, &r.PorPagar}} {
		if p.ver {
			s, err := sdk.Valor[string](tx, `
				SELECT coalesce(sum(s) FILTER (WHERE s > 0), 0.00)::text
				FROM (SELECT sum(saldo) AS s FROM inventario.orden WHERE tipo = $1 AND saldo <> 0 GROUP BY contacto_id) x`, p.tipo)
			if err != nil {
				return r, err
			}
			*p.en = &s
		}
	}
	if !v.Dinero {
		return r, nil
	}
	d, err := sdk.Fila[dominio.DineroMes](tx, `
		SELECT $2::text AS valor, coalesce(sum(importe) FILTER (WHERE ahora), 0)::text AS ventas,
		  coalesce(sum(importe) FILTER (WHERE NOT ahora), 0)::text AS ventas_antes,
		  coalesce(round(sum(importe + cantidad * costo) FILTER (WHERE ahora), 2), 0)::text AS ganancia,
		  coalesce(round(sum(importe + cantidad * costo) FILTER (WHERE NOT ahora), 2), 0)::text AS ganancia_antes
		FROM (SELECT m.*, m.fecha >= date_trunc('month', $1::text::date)::date AS ahora FROM inventario.movimiento m
		  WHERE `+deVentas+` AND m.fecha >= (date_trunc('month', $1::text::date) - interval '1 month')::date
		    AND (m.fecha BETWEEN date_trunc('month', $1::text::date)::date AND $1::text::date
		      OR m.fecha <= ($1::text::date - interval '1 month')::date)) x`, hoy, c.Valor)
	if err != nil {
		return r, err
	}
	r.Dinero = &d
	if r.Dias, err = sdk.Filas[dominio.VentasDia](tx, `
		SELECT d::date::text AS fecha, coalesce(v.importe, 0)::text AS ventas
		FROM generate_series($1::text::date - 29, $1::text::date, interval '1 day') d
		LEFT JOIN (SELECT m.fecha, sum(m.importe) AS importe FROM inventario.movimiento m
		  WHERE `+deVentas+` AND m.fecha >= $1::text::date - 29 GROUP BY 1) v ON v.fecha = d::date ORDER BY d`, hoy); err != nil {
		return r, err
	}
	r.MasVendidos, err = sdk.Filas[dominio.MasVendido](tx, `
		SELECT a.id::text, a.nombre, v.importe::text FROM (
		  SELECT m.articulo_id, sum(m.importe) AS importe FROM inventario.movimiento m
		  WHERE `+deVentas+` AND m.fecha >= $1::text::date - 29 AND m.fecha <= $1::text::date GROUP BY 1 HAVING sum(m.importe) > 0 ORDER BY 2 DESC LIMIT 5) v
		JOIN inventario.articulo a ON a.id = v.articulo_id ORDER BY v.importe DESC`, hoy)
	return r, err
}

// ReporteVentas entre dos fechas, con los 500 productos que más vendieron.
func ReporteVentas(tx sdk.Tx, desde, hasta string) (dominio.ReporteVentas, error) {
	var r dominio.ReporteVentas
	const dentro = deVentas + ` AND m.fecha BETWEEN $1::text::date AND $2::text::date`
	type totales struct{ Ventas, Costo, Ganancia string }
	t, err := sdk.Fila[totales](tx, `
		SELECT coalesce(sum(importe), 0)::text AS ventas, coalesce(round(-sum(cantidad * costo), 2), 0)::text AS costo,
		  coalesce(sum(importe) - round(-sum(cantidad * costo), 2), 0)::text AS ganancia
		FROM inventario.movimiento m WHERE `+dentro, desde, hasta)
	if err != nil {
		return r, err
	}
	r.Ventas, r.Costo, r.Ganancia = t.Ventas, t.Costo, t.Ganancia
	r.Articulos, err = sdk.Filas[dominio.VentaArticulo](tx, `
		SELECT a.id::text, a.sku, a.nombre, a.unidad, trim_scale(v.cantidad)::text AS cantidad, v.ventas::text, v.costo::text, (v.ventas - v.costo)::text AS ganancia
		FROM (SELECT m.articulo_id, -sum(m.cantidad) AS cantidad, sum(m.importe) AS ventas, round(-sum(m.cantidad * m.costo), 2) AS costo
		      FROM inventario.movimiento m WHERE `+dentro+` GROUP BY 1 ORDER BY 3 DESC, 1 LIMIT 500) v
		JOIN inventario.articulo a ON a.id = v.articulo_id ORDER BY v.ventas DESC, a.nombre`, desde, hasta)
	return r, err
}

// ValorPorCategoria de lo que hay hoy.
func ValorPorCategoria(tx sdk.Tx) ([]dominio.ValorCategoria, error) {
	return sdk.Filas[dominio.ValorCategoria](tx, `
		SELECT categoria, count(*) AS articulos, round(sum(existencia * costo), 2)::text AS costo, round(sum(existencia * precio), 2)::text AS venta
		FROM inventario.articulo WHERE existencia > 0 GROUP BY 1 ORDER BY sum(existencia * costo) DESC LIMIT 200`)
}
