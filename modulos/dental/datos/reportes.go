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
	if err != nil {
		return r, err
	}
	if r.Dias, err = sdk.Filas[dominio.Dia](tx, `SELECT d::date::text AS fecha, m.ingresos::text, m.gastos::text
		FROM generate_series($1::text::date::timestamp, $2::text::date::timestamp, '1 day') d
		CROSS JOIN LATERAL (SELECT `+ingresos+` AS ingresos, `+gastos+` AS gastos FROM dental.movimiento WHERE anulado_en IS NULL AND fecha = d::date) m
		WHERE $2::text::date - $1::text::date < 31 ORDER BY 1`, desde, hasta); err != nil {
		return r, err
	}
	if r.Cancelaciones, err = sdk.Filas[dominio.Monto](tx, `SELECT motivo_cancelacion AS nombre, count(*)::int AS cantidad, '' AS monto FROM dental.cita
		WHERE estado = 'cancelada' AND motivo_cancelacion <> '' AND fecha BETWEEN $1::text::date AND $2::text::date GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 8`, desde, hasta); err != nil {
		return r, err
	}
	if r.Rechazos, err = sdk.Filas[dominio.Monto](tx, `SELECT motivo_rechazo AS nombre, count(*)::int AS cantidad, '' AS monto FROM dental.presupuesto
		WHERE NOT directo AND estado = 'rechazado' AND motivo_rechazo <> '' AND fecha BETWEEN $1::text::date AND $2::text::date GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 8`, desde, hasta); err != nil {
		return r, err
	}
	if r.Respuestas, err = sdk.Fila[dominio.Respuestas](tx, `SELECT count(*) FILTER (WHERE estado IN ('aprobado', 'cerrado'))::int AS aceptados, count(*) FILTER (WHERE estado = 'rechazado')::int AS rechazados,
		count(*) FILTER (WHERE estado = 'borrador' AND NOT `+vencido+`)::int AS esperan, count(*) FILTER (WHERE `+vencido+`)::int AS vencidos
		FROM dental.presupuesto b WHERE NOT directo AND fecha BETWEEN $1::text::date AND $2::text::date`, desde, hasta); err != nil {
		return r, err
	}
	r.Ocupacion, err = ocupacion(tx, desde, hasta)
	return r, err
}

// ocupacion reparte los minutos de cada cita entre las horas que toca.
func ocupacion(tx sdk.Tx, desde, hasta string) (o dominio.Ocupacion, err error) {
	a, err := ajustes(tx)
	if err != nil {
		return o, err
	}
	if o.Lugares = a.Sillones; o.Lugares == 0 {
		if o.Lugares, err = sdk.Valor[int](tx, `SELECT count(*)::int FROM dental.especialista WHERE activo`); err != nil {
			return o, err
		}
	}
	fs, err := sdk.Filas[struct{ Dia, Hora, Usados, Caben int }](tx, `
		WITH c AS (SELECT extract(isodow FROM fecha)::int AS dia, inicio, inicio + minutos AS fin FROM dental.cita
		    WHERE fecha BETWEEN $1::text::date AND $2::text::date AND estado NOT IN ('cancelada', 'no_asistio')),
		  d AS (SELECT extract(isodow FROM x)::int AS dia, count(*)::int AS veces FROM generate_series($1::text::date::timestamp, $2::text::date::timestamp, '1 day') x GROUP BY 1)
		SELECT d.dia, h / 60 AS hora, coalesce((SELECT sum(least(fin, h + 60, $4::int) - greatest(inicio, h, $3::int)) FROM c WHERE c.dia = d.dia AND inicio < least(h + 60, $4::int) AND fin > greatest(h, $3::int)), 0)::int AS usados,
		  (d.veces * (least(h + 60, $4::int) - greatest(h, $3::int)) * $5::int)::int AS caben
		FROM d CROSS JOIN generate_series($3::int / 60 * 60, $4::int - 1, 60) h
		WHERE EXISTS (SELECT 1 FROM c WHERE c.dia = d.dia) ORDER BY 1, 2`, desde, hasta, a.Abre, a.Cierra, o.Lugares)
	if err != nil {
		return o, err
	}
	o.Horas = make([]dominio.HoraDeLaSemana, 0, len(fs))
	usados, caben := 0, 0
	for _, f := range fs {
		usados, caben = usados+f.Usados, caben+f.Caben
		o.Horas = append(o.Horas, dominio.HoraDeLaSemana{Dia: f.Dia, Hora: f.Hora, Porcentaje: porcentaje(f.Usados, f.Caben)})
	}
	o.Porcentaje = porcentaje(usados, caben)
	return o, nil
}

func porcentaje(parte, total int) int {
	if total == 0 {
		return 0
	}
	return (parte*100 + total/2) / total
}

// Balance de un año, sin los movimientos anulados.
func Balance(tx sdk.Tx, anio int) (b dominio.Balance, err error) {
	if b.Inicial, err = sdk.Valor[string](tx, `SELECT (`+ingresos+` - `+gastos+`)::text FROM dental.movimiento WHERE anulado_en IS NULL AND fecha < make_date($1, 1, 1)`, anio); err != nil {
		return b, err
	}
	b.Filas, err = sdk.Filas[dominio.FilaBalance](tx, `SELECT extract(month FROM fecha)::int AS mes, tipo, categoria, sum(monto)::text AS monto
		FROM dental.movimiento WHERE anulado_en IS NULL AND fecha >= make_date($1, 1, 1) AND fecha < make_date($1 + 1, 1, 1) GROUP BY 1, 2, 3 ORDER BY 1, 2, 3`, anio)
	return b, err
}
