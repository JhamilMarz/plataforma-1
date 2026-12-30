// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"encoding/json"

	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

// Vista dice qué trabajo ve quien hace la petición. En las consultas de este
// paquete $1 es siempre Todo y $2 es siempre Yo.
type Vista struct {
	Todo bool // tiene crm.equipo
	Yo   string
	// De limita a una persona. Vacío es todo lo que puede ver.
	De string
}

const (
	veOportunidad = `($1 OR o.responsable = $2::uuid)`
	veCaso        = `($1 OR c.responsable = $2::uuid OR c.responsable IS NULL)`
	veTarea       = `($1 OR t.responsable = $2::uuid OR t.creado_por = $2::uuid)`
)

// Entrar registra a la persona en el equipo. La primera de la empresa crea
// también los ajustes y las etapas iniciales.
func Entrar(tx sdk.Tx, u sdk.Usuario) error {
	_, err := tx.Ejecutar(`
		INSERT INTO crm.integrante AS i (usuario_id, nombre) VALUES ($1, $2)
		ON CONFLICT (tenant_id, usuario_id) DO UPDATE SET nombre = excluded.nombre
		WHERE i.nombre <> excluded.nombre`, u.ID, u.Nombre)
	if err != nil {
		return err
	}
	// Si dos personas llegan a la vez, la segunda espera aquí a la primera.
	n, err := tx.Ejecutar(`INSERT INTO crm.ajuste (plantillas) VALUES ($1::text::jsonb) ON CONFLICT DO NOTHING`, aJSON(dominio.PlantillasIniciales))
	if err != nil || n == 0 {
		return err
	}
	for i, e := range dominio.EtapasIniciales {
		if _, err := tx.Ejecutar(`INSERT INTO crm.etapa (nombre, orden, probabilidad) VALUES ($1, $2, $3)`, e.Nombre, i, e.Probabilidad); err != nil {
			return err
		}
	}
	return nil
}

// Sumar agrega al equipo a quienes la empresa dio acceso y todavía no abrieron
// el CRM, para poder asignarles trabajo desde el primer día.
// Van en orden, para que dos personas que entran a la vez no se bloqueen.
func Sumar(tx sdk.Tx, us []sdk.Usuario) error {
	ids, nombres := make([]string, len(us)), make([]string, len(us))
	for i, u := range us {
		ids[i], nombres[i] = u.ID, u.Nombre
	}
	_, err := tx.Ejecutar(`
		INSERT INTO crm.integrante (usuario_id, nombre) SELECT * FROM unnest($1::text[]::uuid[], $2::text[])
		ORDER BY 1 ON CONFLICT DO NOTHING`, ids, nombres)
	return err
}

// Base devuelve los ajustes, las etapas y el equipo.
func Base(tx sdk.Tx) (b dominio.Base, err error) {
	b.Motivos, b.Origenes = dominio.Motivos, dominio.Origenes
	type ajustes struct {
		CodigoPais                   string
		DiasCotizacion, DiasInactivo int
		Plantillas                   []dominio.Plantilla
	}
	// Sin fila todavía, los valores con que se crearía.
	a := ajustes{DiasCotizacion: 3, DiasInactivo: 90, Plantillas: dominio.PlantillasIniciales}
	filas, err := sdk.Filas[ajustes](tx, `SELECT codigo_pais, dias_cotizacion, dias_inactivo, plantillas FROM crm.ajuste`)
	if err != nil {
		return b, err
	}
	if len(filas) > 0 {
		a = filas[0]
	}
	b.CodigoPais, b.DiasCotizacion, b.DiasInactivo, b.Plantillas = a.CodigoPais, a.DiasCotizacion, a.DiasInactivo, a.Plantillas
	if b.Etapas, err = sdk.Filas[dominio.Etapa](tx, `SELECT id::text, nombre, probabilidad FROM crm.etapa ORDER BY orden, id`); err != nil {
		return b, err
	}
	b.Equipo, err = sdk.Filas[dominio.Integrante](tx, `
		SELECT usuario_id::text AS id, nombre, meta::text, activo FROM crm.integrante ORDER BY lower(nombre), usuario_id`)
	return b, err
}

// GuardarAjustes reemplaza los ajustes y las etapas.
func GuardarAjustes(tx sdk.Tx, d dominio.DatosAjustes) error {
	// De a uno por vez, para que dos cambios no mezclen sus etapas.
	if _, err := tx.Ejecutar(`
		UPDATE crm.ajuste SET codigo_pais = $1, dias_cotizacion = $2, dias_inactivo = $3, plantillas = $4::text::jsonb`,
		d.CodigoPais, d.DiasCotizacion, d.DiasInactivo, aJSON(d.Plantillas)); err != nil {
		return err
	}
	quedan := []string{}
	for i, e := range d.Etapas {
		if e.ID == "" {
			id, err := sdk.Valor[string](tx, `INSERT INTO crm.etapa (nombre, orden, probabilidad) VALUES ($1, $2, $3) RETURNING id::text`, e.Nombre, i, e.Probabilidad)
			if err != nil {
				return err
			}
			quedan = append(quedan, id)
			continue
		}
		if !sdk.EsID(e.ID) {
			return sdk.ErrNoEncontrado()
		}
		if err := una(tx.Ejecutar(`UPDATE crm.etapa SET nombre = $2, orden = $3, probabilidad = $4 WHERE id = $1`, e.ID, e.Nombre, i, e.Probabilidad)); err != nil {
			return err
		}
		quedan = append(quedan, e.ID)
	}
	_, err := tx.Ejecutar(`DELETE FROM crm.etapa WHERE id <> ALL ($1::text[]::uuid[])`, quedan)
	if sdk.EsReferencia(err, "oportunidad_etapa") {
		return sdk.ErrDatos(map[string]string{"etapas": "Una de las etapas que quitaste tiene ventas, abiertas o cerradas. Muévelas a otra etapa o cámbiale el nombre."})
	}
	return err
}

// GuardarIntegrante cambia la meta de una persona y si recibe trabajo.
func GuardarIntegrante(tx sdk.Tx, id string, d dominio.DatosIntegrante) error {
	return una(tx.Ejecutar(`UPDATE crm.integrante SET meta = $2::text::numeric, activo = $3 WHERE usuario_id = $1`, id, d.Meta, d.Activo))
}

// Asignar decide el responsable: vacío es quien hace la petición. Solo quien
// dirige el equipo elige a otra persona. antes es el actual, que se puede
// dejar aunque ya no esté activo.
func Asignar(tx sdk.Tx, v Vista, elegido, antes string) (string, error) {
	if elegido == "" {
		elegido = v.Yo
	}
	if elegido == v.Yo || elegido == antes {
		return elegido, nil
	}
	falla := func(m string) (string, error) { return "", sdk.ErrDatos(map[string]string{"responsable": m}) }
	if !v.Todo {
		return falla("Solo quien dirige el equipo puede asignar a otra persona.")
	}
	if ok, err := activo(tx, elegido); err != nil || !ok {
		if err != nil {
			return "", err
		}
		return falla("Esa persona no está activa en el equipo.")
	}
	return elegido, nil
}

func activo(tx sdk.Tx, id string) (bool, error) {
	if !sdk.EsID(id) {
		return false, nil
	}
	return sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM crm.integrante WHERE usuario_id = $1 AND activo)`, id)
}

// Traspasar pasa el trabajo sin terminar de una persona a otra.
func Traspasar(tx sdk.Tx, de, a string) (movidos int64, err error) {
	if ok, err := activo(tx, a); err != nil {
		return 0, err
	} else if !ok || a == de {
		return 0, sdk.ErrDatos(map[string]string{"a": "Elige a otra persona activa del equipo."})
	}
	if existe, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM crm.integrante WHERE usuario_id = $1)`, de); err != nil {
		return 0, err
	} else if !existe {
		return 0, sdk.ErrNoEncontrado()
	}
	for _, sql := range []string{
		`UPDATE crm.oportunidad SET responsable = $2 WHERE responsable = $1 AND estado = 'abierta'`,
		`UPDATE crm.tarea SET responsable = $2 WHERE responsable = $1 AND hecha_en IS NULL`,
		`UPDATE crm.caso SET responsable = $2 WHERE responsable = $1 AND estado <> 'resuelto'`,
	} {
		n, err := tx.Ejecutar(sql, de, a)
		if err != nil {
			return 0, err
		}
		movidos += n
	}
	return movidos, nil
}

// Cargas devuelve el trabajo de cada persona. hoy decide qué está atrasado y
// de qué mes es lo ganado.
func Cargas(tx sdk.Tx, hoy string) ([]dominio.Carga, error) {
	return sdk.Filas[dominio.Carga](tx, `
		SELECT i.usuario_id::text AS id, i.nombre, i.activo, i.meta::text,
		  o.ganado::text AS ganado_mes, o.abiertas, o.monto::text AS monto_abierto, t.tareas, t.atrasadas, c.casos
		FROM crm.integrante i,
		LATERAL (SELECT count(*) FILTER (WHERE estado = 'abierta') AS abiertas,
		    coalesce(sum(monto) FILTER (WHERE estado = 'abierta'), 0) AS monto,
		    coalesce(sum(monto) FILTER (WHERE estado = 'ganada' AND cerrada_el >= date_trunc('month', $1::text::date)
		      AND cerrada_el < date_trunc('month', $1::text::date) + interval '1 month'), 0) AS ganado
		  FROM crm.oportunidad WHERE responsable = i.usuario_id) o,
		LATERAL (SELECT count(*) AS tareas, count(*) FILTER (WHERE vence < $1::text::date) AS atrasadas
		  FROM crm.tarea WHERE responsable = i.usuario_id AND hecha_en IS NULL) t,
		LATERAL (SELECT count(*) AS casos FROM crm.caso WHERE responsable = i.usuario_id AND estado <> 'resuelto') c
		ORDER BY i.activo DESC, o.ganado DESC, lower(i.nombre)`, hoy)
}

func una(n int64, err error) error {
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

func aJSON(v any) string {
	b, _ := json.Marshal(v) // solo textos: no puede fallar
	return string(b)
}
