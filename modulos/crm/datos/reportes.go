package datos

import (
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

const (
	mias     = veOportunidad + ` AND ($3 = '' OR o.responsable::text = $3)`
	enRango  = mias + ` AND o.cerrada_el BETWEEN $4::text::date AND $5::text::date`
	conteos  = `count(*) FILTER (WHERE o.estado = 'ganada') AS ganadas, count(*) FILTER (WHERE o.estado = 'perdida') AS perdidas`
	delMonto = `coalesce(sum(o.monto) FILTER (WHERE o.estado = 'ganada'), 0)`
)

// meses devuelve lo ganado en cada mes entre dos fechas, también los meses sin ventas.
func meses(tx sdk.Tx, v Vista, desde, hasta string) ([]dominio.Mes, error) {
	return sdk.Filas[dominio.Mes](tx, `
		SELECT to_char(m, 'YYYY-MM') AS mes, count(x.monto) AS cantidad, coalesce(sum(x.monto), 0)::text AS monto
		FROM generate_series(date_trunc('month', $4::text::date), $5::text::date, interval '1 month') m
		LEFT JOIN (SELECT o.monto, o.cerrada_el FROM crm.oportunidad o WHERE o.estado = 'ganada' AND `+enRango+`) x
		  ON x.cerrada_el >= m AND x.cerrada_el < m + interval '1 month'
		GROUP BY m ORDER BY m`, v.Todo, v.Yo, v.De, desde, hasta)
}

// Resumen arma la página inicial.
func Resumen(tx sdk.Tx, v Vista, hoy string) (r dominio.Resumen, err error) {
	// Desde el primer día de hace cinco meses hasta el último de este.
	type rango struct{ Desde, Hasta string }
	f, err := sdk.Fila[rango](tx, `
		SELECT (date_trunc('month', $1::text::date) - interval '5 months')::date::text AS desde,
		  (date_trunc('month', $1::text::date) + interval '1 month - 1 day')::date::text AS hasta`, hoy)
	if err != nil {
		return r, err
	}
	if r.Meses, err = meses(tx, v, f.Desde, f.Hasta); err != nil {
		return r, err
	}
	if r.Columnas, err = columnas(tx, v, ""); err != nil {
		return r, err
	}
	type numeros struct {
		Meta, MontoAbierto, Pronostico                                      string
		Abiertas, Esperan, TareasHoy, Atrasadas, CasosAbiertos, CasosEnCola int
	}
	n, err := sdk.Fila[numeros](tx, `
		SELECT (SELECT coalesce(sum(meta), 0)::text FROM crm.integrante WHERE activo AND ($1 OR usuario_id = $2::uuid) AND ($3 = '' OR usuario_id::text = $3)) AS meta,
		  o.monto_abierto, o.pronostico, o.abiertas, o.esperan, t.tareas_hoy, t.atrasadas, c.casos_abiertos, c.casos_en_cola
		FROM (SELECT count(*) AS abiertas, count(o.espera_desde) AS esperan, coalesce(sum(o.monto), 0)::text AS monto_abierto,
		    coalesce(round(sum(o.monto * e.probabilidad / 100), 2), 0)::text AS pronostico
		  FROM crm.oportunidad o JOIN crm.etapa e ON e.id = o.etapa_id WHERE o.estado = 'abierta' AND `+mias+`) o,
		(SELECT count(*) FILTER (WHERE t.vence = $4::text::date) AS tareas_hoy, count(*) FILTER (WHERE t.vence < $4::text::date) AS atrasadas
		  FROM crm.tarea t WHERE t.hecha_en IS NULL AND `+veTarea+` AND ($3 = '' OR t.responsable::text = $3)) t,
		(SELECT count(*) FILTER (WHERE c.responsable IS NOT NULL AND ($3 = '' OR c.responsable::text = $3)) AS casos_abiertos,
		    count(*) FILTER (WHERE c.responsable IS NULL) AS casos_en_cola
		  FROM crm.caso c WHERE c.estado <> 'resuelto' AND `+veCaso+`) c`, v.Todo, v.Yo, v.De, hoy)
	if err != nil {
		return r, err
	}
	r.Meta, r.MontoAbierto, r.Pronostico, r.Abiertas = n.Meta, n.MontoAbierto, n.Pronostico, n.Abiertas
	r.Esperan, r.TareasHoy, r.Atrasadas, r.CasosAbiertos, r.CasosEnCola = n.Esperan, n.TareasHoy, n.Atrasadas, n.CasosAbiertos, n.CasosEnCola
	if r.Tareas, err = Tareas(tx, v, sdk.Cursor{Limite: 7}, "hoy", hoy); err != nil {
		return r, err
	}
	r.Esperando = []dominio.Oportunidad{}
	if n.Esperan > 0 {
		if r.Esperando, err = sdk.Filas[dominio.Oportunidad](tx, leerOportunidad+` WHERE `+mias+` AND o.espera_desde IS NOT NULL
			ORDER BY o.espera_desde, o.id LIMIT 6`, v.Todo, v.Yo, v.De); err != nil {
			return r, err
		}
	}
	if r.Inactivos, err = Inactivos(tx, v, hoy, 5); err != nil {
		return r, err
	}
	r.SinPaso, err = sdk.Filas[dominio.Oportunidad](tx, leerOportunidad+` WHERE `+mias+` AND o.estado = 'abierta'
		AND NOT EXISTS (SELECT 1 FROM crm.tarea t WHERE t.oportunidad_id = o.id AND t.hecha_en IS NULL)
		ORDER BY o.monto DESC, o.id LIMIT 6`, v.Todo, v.Yo, v.De)
	return r, err
}

// Reporte resume un periodo, con sus dos fechas incluidas.
func Reporte(tx sdk.Tx, v Vista, desde, hasta string) (r dominio.Reporte, err error) {
	type ventas struct {
		Ganadas, Perdidas   int
		Monto, MontoPerdido string
		DiasPromedio        float64
	}
	a, err := sdk.Fila[ventas](tx, `
		SELECT `+conteos+`, `+delMonto+`::text AS monto, coalesce(sum(o.monto) FILTER (WHERE o.estado = 'perdida'), 0)::text AS monto_perdido,
		  coalesce(round(avg(greatest(o.cerrada_el - o.creado_en::date, 0)) FILTER (WHERE o.estado = 'ganada'), 1), 0)::float8 AS dias_promedio
		FROM crm.oportunidad o WHERE `+enRango, v.Todo, v.Yo, v.De, desde, hasta)
	if err != nil {
		return r, err
	}
	type casos struct {
		Nuevos, Resueltos int
		Horas             float64
	}
	c, err := sdk.Fila[casos](tx, `
		SELECT count(*) FILTER (WHERE c.creado_en::date BETWEEN $4::text::date AND $5::text::date) AS nuevos,
		  count(*) FILTER (WHERE c.resuelto_en::date BETWEEN $4::text::date AND $5::text::date) AS resueltos,
		  coalesce(round(avg(extract(epoch FROM c.resuelto_en - c.creado_en) / 3600)
		    FILTER (WHERE c.resuelto_en::date BETWEEN $4::text::date AND $5::text::date), 1), 0)::float8 AS horas
		FROM crm.caso c WHERE `+veCaso+` AND ($3 = '' OR c.responsable::text = $3)`, v.Todo, v.Yo, v.De, desde, hasta)
	if err != nil {
		return r, err
	}
	type respuestas struct{ Respondidas, Minutos int }
	e, err := sdk.Fila[respuestas](tx, `
		SELECT count(o.respuesta_min) AS respondidas, coalesce(percentile_cont(0.5) WITHIN GROUP (ORDER BY o.respuesta_min), 0)::integer AS minutos
		FROM crm.oportunidad o WHERE `+mias+` AND o.creado_en::date BETWEEN $4::text::date AND $5::text::date`, v.Todo, v.Yo, v.De, desde, hasta)
	if err != nil {
		return r, err
	}
	r.Respondidas, r.MinutosRespuesta = e.Respondidas, e.Minutos
	r.Ganadas, r.Perdidas, r.Monto, r.MontoPerdido, r.DiasPromedio = a.Ganadas, a.Perdidas, a.Monto, a.MontoPerdido, a.DiasPromedio
	r.CasosNuevos, r.CasosResueltos, r.HorasResolucion = c.Nuevos, c.Resueltos, c.Horas
	if r.Meses, err = meses(tx, v, desde, hasta); err != nil {
		return r, err
	}
	for _, g := range []struct {
		destino       *[]dominio.Grupo
		nombre, extra string
	}{
		{&r.Personas, `i.nombre`, ``},
		{&r.Motivos, `o.motivo`, ` AND o.estado = 'perdida'`},
		{&r.Origenes, `coalesce(nullif(p.origen, ''), 'Sin dato')`, ``},
	} {
		if *g.destino, err = sdk.Filas[dominio.Grupo](tx, `
			SELECT `+g.nombre+` AS nombre, `+conteos+`, `+delMonto+`::text AS monto
			FROM crm.oportunidad o JOIN crm.contacto p ON p.id = o.contacto_id JOIN crm.integrante i ON i.usuario_id = o.responsable
			WHERE `+enRango+g.extra+` GROUP BY 1 ORDER BY `+delMonto+` DESC, count(*) DESC, 1`, v.Todo, v.Yo, v.De, desde, hasta); err != nil {
			return r, err
		}
	}
	return r, nil
}
