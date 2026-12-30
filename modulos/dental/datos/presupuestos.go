package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	vencido = `(b.estado = 'borrador' AND coalesce(b.vence < (now() AT TIME ZONE ` + zona + `)::date, false))`
	// vence calcula hasta cuándo vale uno que se guarda hoy.
	vence = `(SELECT (now() AT TIME ZONE ` + zona + `)::date + nullif(coalesce(max(validez), 30), 0)::int FROM dental.ajustes)`

	presupuestos = `SELECT b.id::text, b.numero, b.paciente_id::text, p.nombre AS paciente, p.telefono, b.especialista_id::text, b.fecha::text,
		b.estado, b.descuento::text, b.notas, b.directo, b.cuotas, b.inicial::text, coalesce(b.primera_cuota::text, '') AS primera_cuota,
		n.cuota::text, n.vencidas, n.subtotal::text, n.total::text, n.lineas, n.hechas,
		coalesce(b.vence::text, '') AS vence, ` + vencido + ` AS vencido, b.motivo_rechazo, '' AS pagado, '' AS falta
		FROM dental.presupuesto b JOIN dental.paciente p ON p.id = b.paciente_id JOIN dental.plan n ON n.presupuesto_id = b.id `
	filtraPresupuestos = `NOT b.directo AND ($1 = '' OR strpos(lower(p.nombre), lower($1)) > 0 OR b.numero::text = $1)
		AND ($2 = '' OR $2 = 'vencido' AND ` + vencido + ` OR b.estado = $2 AND NOT ` + vencido + `)`
)

// ListarPresupuestos devuelve los más nuevos primero, sin los que creó una
// atención: esos se ven en la cuenta del paciente.
func ListarPresupuestos(tx sdk.Tx, cur sdk.Cursor, busca, estado string) ([]dominio.Presupuesto, error) {
	return sdk.Filas[dominio.Presupuesto](tx, presupuestos+`WHERE `+filtraPresupuestos+` AND ($3::uuid IS NULL OR b.id < $3::uuid)
		ORDER BY b.id DESC LIMIT $4`, busca, estado, cur.Despues, cur.Limite+1)
}

// ContarPresupuestos dice cuántos hay con ese filtro.
func ContarPresupuestos(tx sdk.Tx, busca, estado string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM dental.presupuesto b JOIN dental.paciente p ON p.id = b.paciente_id WHERE `+filtraPresupuestos, busca, estado)
}

// Presupuesto devuelve uno con sus tratamientos.
func Presupuesto(tx sdk.Tx, id string) (r dominio.PresupuestoCompleto, err error) {
	if r.Presupuesto, err = sdk.Fila[dominio.Presupuesto](tx, presupuestos+`WHERE b.id = $1`, id); err != nil {
		return r, err
	}
	r.Lineas, err = sdk.Filas[dominio.Linea](tx, `SELECT `+colLinea+` FROM dental.linea l WHERE l.presupuesto_id = $1 ORDER BY l.orden`, id)
	if err != nil {
		return r, err
	}
	uno := []dominio.Presupuesto{r.Presupuesto}
	err = repartir(tx, r.Presupuesto.PacienteID, uno)
	r.Presupuesto = uno[0]
	return r, err
}

var refPresupuesto = map[string]string{
	"presupuesto_tenant_id_paciente_id_fkey":     "paciente_id",
	"presupuesto_tenant_id_especialista_id_fkey": "especialista_id",
}

// CrearPresupuesto devuelve su id.
func CrearPresupuesto(tx sdk.Tx, d dominio.DatosPresupuesto) (string, error) {
	return crearPresupuesto(tx, d, false)
}

func crearPresupuesto(tx sdk.Tx, d dominio.DatosPresupuesto, directo bool) (string, error) {
	numero, err := siguienteNumero(tx, "ultimo_presupuesto")
	if err != nil {
		return "", err
	}
	id, err := sdk.Valor[string](tx, `
		INSERT INTO dental.presupuesto (numero, paciente_id, especialista_id, fecha, estado, descuento, notas, directo, creado_por, cuotas, inicial, primera_cuota, vence)
		VALUES ($1, $2, $3, (now() AT TIME ZONE `+zona+`)::date, $4, $5::text::numeric, $6, $7, $8, $9, $10::text::numeric, nullif($11::text, '')::date, `+vence+`) RETURNING id::text`,
		numero, d.PacienteID, d.EspecialistaID, estadoInicial(d), d.Descuento, d.Notas, directo, tx.UsuarioID(), d.Cuotas, d.Inicial, d.PrimeraCuota)
	if err != nil {
		return "", referencia(err, refPresupuesto)
	}
	return id, insertarLineas(tx, id, d)
}

func estadoInicial(d dominio.DatosPresupuesto) string {
	if d.Aprobar {
		return "aprobado"
	}
	return "borrador"
}

func insertarLineas(tx sdk.Tx, id string, d dominio.DatosPresupuesto) error {
	for i, l := range d.Lineas {
		n, err := tx.Ejecutar(`
			INSERT INTO dental.linea (presupuesto_id, tratamiento_id, orden, nombre, pieza, caras, precio, importe)
			SELECT $1, t.id, $3, t.nombre, $4, $5, $6::text::numeric, round($6::text::numeric * (100 - $7::text::numeric) / 100, 2)
			FROM dental.tratamiento t WHERE t.id::text = $2`, id, l.TratamientoID, i, l.Pieza, l.Caras, l.Precio, d.Descuento)
		if err != nil {
			return err
		}
		if n == 0 {
			return sdk.ErrDatos(map[string]string{"lineas": "Elige los tratamientos de la lista."})
		}
	}
	if d.Cuotas == 0 {
		return nil
	}
	menor, err := sdk.Valor[bool](tx, `SELECT inicial < total FROM dental.presupuesto b JOIN dental.plan n ON n.presupuesto_id = b.id WHERE b.id = $1`, id)
	if err == nil && !menor {
		return sdk.ErrDatos(map[string]string{"inicial": "Debe ser menor que el total."})
	}
	return err
}

func presupuestoBloqueado(tx sdk.Tx, id string) (dominio.Presupuesto, error) {
	return sdk.Fila[dominio.Presupuesto](tx, presupuestos+`WHERE b.id = $1 FOR NO KEY UPDATE OF b`, id)
}

// ModificarPresupuesto reemplaza uno que sigue en borrador.
func ModificarPresupuesto(tx sdk.Tx, id string, d dominio.DatosPresupuesto) error {
	p, err := presupuestoBloqueado(tx, id)
	if err != nil {
		return err
	}
	if p.Estado != "borrador" {
		return sdk.ErrConflicto("Solo se puede modificar un presupuesto en borrador.")
	}
	if _, err := tx.Ejecutar(`UPDATE dental.presupuesto SET paciente_id = $2, especialista_id = $3, estado = $4, descuento = $5::text::numeric, notas = $6,
		cuotas = $7, inicial = $8::text::numeric, primera_cuota = nullif($9::text, '')::date, vence = `+vence+` WHERE id = $1`,
		id, d.PacienteID, d.EspecialistaID, estadoInicial(d), d.Descuento, d.Notas, d.Cuotas, d.Inicial, d.PrimeraCuota); err != nil {
		return referencia(err, refPresupuesto)
	}
	if _, err := tx.Ejecutar(`DELETE FROM dental.linea WHERE presupuesto_id = $1`, id); err != nil {
		return err
	}
	return insertarLineas(tx, id, d)
}

// CambiarPresupuesto lo pasa a otro estado. motivo dice por qué no se aceptó.
// Al volver a borrador empieza otra vez su plazo.
func CambiarPresupuesto(tx sdk.Tx, id, estado, motivo string) error {
	// Al paciente lo bloquea también Atender, que marca tratamientos hechos.
	if _, err := sdk.Valor[string](tx, `SELECT p.id::text FROM dental.paciente p JOIN dental.presupuesto b ON b.paciente_id = p.id WHERE b.id = $1 FOR NO KEY UPDATE OF p`, id); err != nil {
		return err
	}
	p, err := presupuestoBloqueado(tx, id)
	if err != nil {
		return err
	}
	if motivo := dominio.CambiarPresupuesto(p, estado); motivo != "" {
		return sdk.ErrConflicto(motivo)
	}
	if estado != "rechazado" {
		motivo = ""
	}
	_, err = tx.Ejecutar(`UPDATE dental.presupuesto SET estado = $2, motivo_rechazo = $3, vence = CASE WHEN $2 = 'borrador' THEN `+vence+` ELSE vence END WHERE id = $1`, id, estado, motivo)
	return err
}

// repartir pone en cada presupuesto la parte de los pagos que le toca. Los pagos
// son del paciente, no de un presupuesto: cubren primero lo que ya corresponde
// pagar, desde el más antiguo, y lo que sobre adelanta el resto en el mismo orden.
func repartir(tx sdk.Tx, paciente string, ps []dominio.Presupuesto) error {
	fs, err := sdk.Filas[struct{ ID, Pagado, Falta string }](tx, `
		WITH b AS (
		  SELECT b.id, n.exigible, CASE b.estado WHEN 'cerrado' THEN n.realizado ELSE n.total END - n.exigible AS resto, greatest(c.pagado, 0) AS pagado,
		    sum(n.exigible) OVER () AS exigibles, sum(n.exigible) OVER w - n.exigible AS antes,
		    sum(CASE b.estado WHEN 'cerrado' THEN n.realizado ELSE n.total END - n.exigible) OVER w - (CASE b.estado WHEN 'cerrado' THEN n.realizado ELSE n.total END - n.exigible) AS resto_antes
		  FROM dental.presupuesto b JOIN dental.plan n ON n.presupuesto_id = b.id JOIN dental.cuenta c ON c.paciente_id = b.paciente_id
		  WHERE b.paciente_id = $1 AND b.estado IN ('aprobado', 'cerrado') WINDOW w AS (ORDER BY b.numero)
		), r AS (
		  SELECT id, exigible + resto AS total, least(exigible, greatest(0, pagado - antes)) + least(resto, greatest(0, pagado - exigibles - resto_antes)) AS toca FROM b
		) SELECT id::text, toca::numeric(12,2)::text AS pagado, (total - toca)::numeric(12,2)::text AS falta FROM r`, paciente)
	for _, f := range fs {
		for i := range ps {
			if ps[i].ID == f.ID {
				ps[i].Pagado, ps[i].Falta = f.Pagado, f.Falta
			}
		}
	}
	return err
}

// Cuenta de un paciente, con sus presupuestos y pagos.
func Cuenta(tx sdk.Tx, paciente string) (c dominio.Cuenta, err error) {
	r, err := sdk.Fila[struct{ Aprobado, Realizado, Exigible, Pagado, Saldo, PorHacer string }](tx, `
		SELECT aprobado::text, realizado::text, exigible::text, pagado::text, (exigible - pagado)::text AS saldo, (aprobado - realizado)::text AS por_hacer
		FROM dental.cuenta WHERE paciente_id = $1`, paciente)
	if err != nil {
		return c, err
	}
	c = dominio.Cuenta{Aprobado: r.Aprobado, Realizado: r.Realizado, Exigible: r.Exigible, Pagado: r.Pagado, Saldo: r.Saldo, PorHacer: r.PorHacer}
	if c.Presupuestos, err = sdk.Filas[dominio.Presupuesto](tx, presupuestos+`WHERE b.paciente_id = $1 ORDER BY b.id DESC LIMIT 200`, paciente); err != nil {
		return c, err
	}
	if err = repartir(tx, paciente, c.Presupuestos); err != nil {
		return c, err
	}
	c.Movimientos, err = sdk.Filas[dominio.Movimiento](tx, movimientos+`WHERE m.paciente_id = $1 ORDER BY m.id DESC LIMIT 200`, paciente)
	return c, err
}
