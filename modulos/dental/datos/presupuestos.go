package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	presupuestos = `SELECT b.id::text, b.numero, b.paciente_id::text, p.nombre AS paciente, p.telefono, b.especialista_id::text, b.fecha::text,
		b.estado, b.descuento::text, b.notas, b.directo, b.cuotas, b.inicial::text, coalesce(b.primera_cuota::text, '') AS primera_cuota,
		n.cuota::text, n.vencidas, n.subtotal::text, n.total::text, n.lineas, n.hechas
		FROM dental.presupuesto b JOIN dental.paciente p ON p.id = b.paciente_id JOIN dental.plan n ON n.presupuesto_id = b.id `
	filtraPresupuestos = `NOT b.directo AND ($1 = '' OR strpos(lower(p.nombre), lower($1)) > 0 OR b.numero::text = $1) AND ($2 = '' OR b.estado = $2)`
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
		INSERT INTO dental.presupuesto (numero, paciente_id, especialista_id, fecha, estado, descuento, notas, directo, creado_por, cuotas, inicial, primera_cuota)
		VALUES ($1, $2, $3, (now() AT TIME ZONE `+zona+`)::date, $4, $5::text::numeric, $6, $7, $8, $9, $10::text::numeric, nullif($11::text, '')::date) RETURNING id::text`,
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
		cuotas = $7, inicial = $8::text::numeric, primera_cuota = nullif($9::text, '')::date WHERE id = $1`,
		id, d.PacienteID, d.EspecialistaID, estadoInicial(d), d.Descuento, d.Notas, d.Cuotas, d.Inicial, d.PrimeraCuota); err != nil {
		return referencia(err, refPresupuesto)
	}
	if _, err := tx.Ejecutar(`DELETE FROM dental.linea WHERE presupuesto_id = $1`, id); err != nil {
		return err
	}
	return insertarLineas(tx, id, d)
}

// CambiarPresupuesto lo pasa a otro estado.
func CambiarPresupuesto(tx sdk.Tx, id, estado string) error {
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
	_, err = tx.Ejecutar(`UPDATE dental.presupuesto SET estado = $2 WHERE id = $1`, id, estado)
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
	c.Movimientos, err = sdk.Filas[dominio.Movimiento](tx, movimientos+`WHERE m.paciente_id = $1 ORDER BY m.id DESC LIMIT 200`, paciente)
	return c, err
}
