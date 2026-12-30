package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

// Neto de un paciente en los ingresos: sus pagos menos las devoluciones.
const (
	ingresos = `coalesce(sum(CASE tipo WHEN 'pago' THEN monto WHEN 'ingreso' THEN monto WHEN 'devolucion' THEN -monto END), 0)::numeric(12,2)`
	gastos   = `coalesce(sum(monto) FILTER (WHERE tipo = 'gasto'), 0)::numeric(12,2)`
)

func meses(tx sdk.Tx, hasta string) (r dominio.Meses, err error) {
	fs, err := sdk.Filas[struct{ Mes, Ingresos, Gastos string }](tx, `
		SELECT to_char(d, 'YYYY-MM') AS mes, m.ingresos::text, m.gastos::text
		FROM generate_series(date_trunc('month', $1::text::date::timestamp) - interval '5 months', date_trunc('month', $1::text::date::timestamp), '1 month') d
		CROSS JOIN LATERAL (SELECT `+ingresos+` AS ingresos, `+gastos+` AS gastos FROM dental.movimiento
		  WHERE anulado_en IS NULL AND fecha >= d::date AND fecha < (d + interval '1 month')::date) m ORDER BY 1`, hasta)
	for _, f := range fs {
		r.Mes, r.Ingresos, r.Gastos = append(r.Mes, f.Mes), append(r.Ingresos, f.Ingresos), append(r.Gastos, f.Gastos)
	}
	return r, err
}

// Inicio es el resumen del día. cobros y finanzas dicen qué puede ver.
func Inicio(tx sdk.Tx, cobros, finanzas bool) (r dominio.Inicio, err error) {
	hoy, err := Hoy(tx)
	if err != nil {
		return r, err
	}
	if r.Citas, err = ListarCitas(tx, hoy, hoy); err != nil {
		return r, err
	}
	// Sin los que ya tienen una cita por delante.
	if r.Controles, err = sdk.Filas[dominio.Contacto](tx, `SELECT id::text, nombre, telefono, proximo_control::text AS dato FROM dental.paciente p
		WHERE activo AND proximo_control <= $1::text::date + 7 AND NOT EXISTS (SELECT 1 FROM dental.cita c WHERE c.paciente_id = p.id AND c.fecha >= $1::text::date
		  AND c.estado NOT IN ('cancelada', 'no_asistio')) ORDER BY proximo_control, id LIMIT 6`, hoy); err != nil {
		return r, err
	}
	n, err := sdk.Fila[struct {
		Pacientes, Nuevos, NuevosAntes, Pendientes int
		PendMonto                                  string
	}](tx, `
		SELECT (SELECT count(*) FROM dental.paciente WHERE activo)::int AS pacientes,
		  (SELECT count(*) FROM dental.paciente WHERE (creado_en AT TIME ZONE `+zona+`) >= date_trunc('month', $1::text::date::timestamp))::int AS nuevos,
		  (SELECT count(*) FROM dental.paciente WHERE (creado_en AT TIME ZONE `+zona+`) >= date_trunc('month', $1::text::date::timestamp) - interval '1 month'
		    AND (creado_en AT TIME ZONE `+zona+`) < date_trunc('month', $1::text::date::timestamp))::int AS nuevos_antes,
		  b.pendientes, b.pend_monto::text
		FROM (SELECT count(DISTINCT b.id)::int AS pendientes, coalesce(sum(l.importe), 0)::numeric(12,2) AS pend_monto
		  FROM dental.presupuesto b JOIN dental.linea l ON l.presupuesto_id = b.id WHERE b.estado = 'borrador') b`, hoy)
	if err != nil {
		return r, err
	}
	r.Pacientes, r.Nuevos, r.NuevosAntes, r.Pendientes, r.PendMonto = n.Pacientes, n.Nuevos, n.NuevosAntes, n.Pendientes, n.PendMonto
	r.Deudores = []dominio.Contacto{}
	if cobros || finanzas {
		if r.Deudores, err = sdk.Filas[dominio.Contacto](tx, `SELECT p.id::text, p.nombre, p.telefono, (c.exigible - c.pagado)::text AS dato
			FROM dental.cuenta c JOIN dental.paciente p ON p.id = c.paciente_id WHERE c.exigible > c.pagado ORDER BY c.exigible - c.pagado DESC, p.id LIMIT 6`); err != nil {
			return r, err
		}
		if r.PorCobrar, err = sdk.Valor[string](tx, `SELECT coalesce(sum(exigible - pagado), 0)::numeric(12,2)::text FROM dental.cuenta WHERE exigible > pagado`); err != nil {
			return r, err
		}
	}
	if finanzas {
		m, err := meses(tx, hoy)
		if err != nil {
			return r, err
		}
		r.Finanzas = &m
	}
	return r, nil
}

// Reporte de un periodo, con sus dos fechas incluidas.
func Reporte(tx sdk.Tx, desde, hasta string) (r dominio.Reporte, err error) {
	if r.Meses, err = meses(tx, hasta); err != nil {
		return r, err
	}
	n, err := sdk.Fila[struct {
		Ingresos, Gastos, Resultado, Produccion, Presupuestado, Aceptado string
		Citas, Atendidas, Faltas, Canceladas, Nuevos                     int
	}](tx, `
		SELECT m.ingresos::text, m.gastos::text, (m.ingresos - m.gastos)::text AS resultado, l.produccion::text, b.presupuestado::text, b.aceptado::text,
		  c.citas, c.atendidas, c.faltas, c.canceladas, p.nuevos
		FROM (SELECT `+ingresos+` AS ingresos, `+gastos+` AS gastos FROM dental.movimiento
		    WHERE anulado_en IS NULL AND fecha BETWEEN $1::text::date AND $2::text::date) m,
		  (SELECT coalesce(sum(importe), 0)::numeric(12,2) AS produccion FROM dental.linea WHERE hecha_en BETWEEN $1::text::date AND $2::text::date) l,
		  (SELECT coalesce(sum(l.importe), 0)::numeric(12,2) AS presupuestado,
		      coalesce(sum(l.importe) FILTER (WHERE b.estado IN ('aprobado', 'cerrado')), 0)::numeric(12,2) AS aceptado
		    FROM dental.presupuesto b JOIN dental.linea l ON l.presupuesto_id = b.id WHERE NOT b.directo AND b.fecha BETWEEN $1::text::date AND $2::text::date) b,
		  (SELECT count(*)::int AS citas, count(*) FILTER (WHERE estado = 'atendida')::int AS atendidas, count(*) FILTER (WHERE estado = 'no_asistio')::int AS faltas,
		      count(*) FILTER (WHERE estado = 'cancelada')::int AS canceladas
		    FROM dental.cita WHERE fecha BETWEEN $1::text::date AND $2::text::date) c,
		  (SELECT count(*)::int AS nuevos FROM dental.paciente
		    WHERE (creado_en AT TIME ZONE `+zona+`)::date BETWEEN $1::text::date AND $2::text::date) p`, desde, hasta)
	if err != nil {
		return r, err
	}
	r.Ingresos, r.Gastos, r.Resultado, r.Produccion, r.Presupuestado, r.Aceptado = n.Ingresos, n.Gastos, n.Resultado, n.Produccion, n.Presupuestado, n.Aceptado
	r.Citas, r.Atendidas, r.Faltas, r.Canceladas, r.Nuevos = n.Citas, n.Atendidas, n.Faltas, n.Canceladas, n.Nuevos

	if r.Metodos, err = sdk.Filas[dominio.Monto](tx, `SELECT metodo AS nombre, count(*)::int AS cantidad, (`+ingresos+`)::text AS monto
		FROM dental.movimiento WHERE anulado_en IS NULL AND tipo <> 'gasto' AND fecha BETWEEN $1::text::date AND $2::text::date
		GROUP BY metodo ORDER BY `+ingresos+` DESC`, desde, hasta); err != nil {
		return r, err
	}
	if r.Categorias, err = sdk.Filas[dominio.Monto](tx, `SELECT categoria AS nombre, count(*)::int AS cantidad, sum(monto)::text AS monto
		FROM dental.movimiento WHERE anulado_en IS NULL AND tipo = 'gasto' AND fecha BETWEEN $1::text::date AND $2::text::date
		GROUP BY categoria ORDER BY sum(movimiento.monto) DESC`, desde, hasta); err != nil {
		return r, err
	}
	if r.Tratamientos, err = sdk.Filas[dominio.Monto](tx, `SELECT nombre, count(*)::int AS cantidad, sum(importe)::text AS monto
		FROM dental.linea WHERE hecha_en BETWEEN $1::text::date AND $2::text::date GROUP BY nombre ORDER BY sum(importe) DESC, nombre LIMIT 10`, desde, hasta); err != nil {
		return r, err
	}
	r.Especialistas, err = sdk.Filas[dominio.PorEspecialista](tx, `
		SELECT p.id::text, p.nombre, c.citas, l.realizados, l.produccion::text, p.comision::text, round(l.produccion * p.comision / 100, 2)::text AS pago
		FROM dental.especialista p
		CROSS JOIN LATERAL (SELECT count(*)::int AS citas FROM dental.cita WHERE especialista_id = p.id AND estado = 'atendida' AND fecha BETWEEN $1::text::date AND $2::text::date) c
		CROSS JOIN LATERAL (SELECT count(*)::int AS realizados, coalesce(sum(importe), 0)::numeric(12,2) AS produccion
		  FROM dental.linea WHERE especialista_id = p.id AND hecha_en BETWEEN $1::text::date AND $2::text::date) l
		WHERE p.activo OR l.realizados > 0 OR c.citas > 0 ORDER BY l.produccion DESC, p.id`, desde, hasta)
	return r, err
}
