package datos

import (
	"strings"

	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	movimientos = `SELECT m.id::text, m.numero, m.tipo, m.metodo, m.monto::text, m.fecha::text, coalesce(m.paciente_id::text, '') AS paciente_id,
		coalesce(p.nombre, '') AS paciente, coalesce(m.caja_id::text, '') AS caja_id, m.categoria, m.concepto, m.autor, m.anulado_en, m.motivo_anulacion, m.creado_en, coalesce(m.saldo::text, '') AS saldo
		FROM dental.movimiento m LEFT JOIN dental.paciente p ON p.id = m.paciente_id `
	filtraMovimientos = `($1 = '' OR strpos(lower(coalesce(p.nombre, '')), lower($1)) > 0 OR strpos(lower(m.concepto), lower($1)) > 0 OR m.numero::text = $1)
		AND ($2 = '' OR m.tipo = $2) AND ($3::text = '' OR m.fecha >= nullif($3::text, '')::date) AND ($4::text = '' OR m.fecha <= nullif($4::text, '')::date) AND ($5 = '' OR m.categoria = $5)`

	cajas = `SELECT c.id::text, c.responsable, c.inicial::text, c.abierta_en, c.cerrada_en, m.entradas::text, m.salidas::text, m.otros::text,
		coalesce(c.esperado, c.inicial + m.entradas - m.salidas)::text AS esperado, coalesce(c.contado::text, '') AS contado,
		coalesce((c.contado - c.esperado)::text, '') AS diferencia, c.nota, c.retiro::text, coalesce((c.contado - c.retiro)::text, '') AS queda
		FROM dental.caja c CROSS JOIN LATERAL (
		  SELECT coalesce(sum(monto) FILTER (WHERE metodo = 'efectivo' AND entra), 0)::numeric(12,2) AS entradas,
		    coalesce(sum(monto) FILTER (WHERE metodo = 'efectivo' AND NOT entra), 0)::numeric(12,2) AS salidas,
		    coalesce(sum(CASE WHEN entra THEN monto ELSE -monto END) FILTER (WHERE metodo <> 'efectivo'), 0)::numeric(12,2) AS otros
		  FROM (SELECT metodo, monto, tipo IN ('pago', 'ingreso') AS entra FROM dental.movimiento WHERE caja_id = c.id AND anulado_en IS NULL) x) m `
)

// MiCaja devuelve la caja abierta de quien pregunta, con sus movimientos.
func MiCaja(tx sdk.Tx) (r dominio.MiCaja, err error) {
	r.Movimientos = []dominio.Movimiento{}
	cs, err := sdk.Filas[dominio.Caja](tx, cajas+`WHERE c.usuario_id = $1 AND c.cerrada_en IS NULL`, tx.UsuarioID())
	if err != nil {
		return r, err
	}
	if len(cs) == 0 {
		antes, err := sdk.Filas[struct{ Queda string }](tx, `SELECT (contado - retiro)::text AS queda FROM dental.caja WHERE usuario_id = $1 ORDER BY id DESC LIMIT 1`, tx.UsuarioID())
		if len(antes) > 0 {
			r.Quedo = antes[0].Queda
		}
		return r, err
	}
	r.Caja = &cs[0]
	r.Movimientos, err = movimientosDe(tx, cs[0].ID)
	return r, err
}

func movimientosDe(tx sdk.Tx, caja string) ([]dominio.Movimiento, error) {
	return sdk.Filas[dominio.Movimiento](tx, movimientos+`WHERE m.caja_id = $1 ORDER BY m.id DESC LIMIT 500`, caja)
}

// Caja devuelve cualquiera, con sus movimientos.
func Caja(tx sdk.Tx, id string) (r dominio.MiCaja, err error) {
	c, err := sdk.Fila[dominio.Caja](tx, cajas+`WHERE c.id = $1`, id)
	if err != nil {
		return r, err
	}
	r.Caja = &c
	r.Movimientos, err = movimientosDe(tx, id)
	return r, err
}

// ListarCajas devuelve las de todos, la más nueva primero.
func ListarCajas(tx sdk.Tx, cur sdk.Cursor) ([]dominio.Caja, error) {
	return sdk.Filas[dominio.Caja](tx, cajas+`WHERE ($1::uuid IS NULL OR c.id < $1::uuid) ORDER BY c.id DESC LIMIT $2`, cur.Despues, cur.Limite+1)
}

// AbrirCaja empieza el turno de quien cobra.
func AbrirCaja(tx sdk.Tx, d dominio.DatosApertura, responsable string) (string, error) {
	id, err := sdk.Valor[string](tx, `INSERT INTO dental.caja (usuario_id, responsable, inicial) VALUES ($1, $2, $3::text::numeric) RETURNING id::text`,
		tx.UsuarioID(), responsable, d.Inicial)
	if sdk.EsDuplicado(err, "caja_abierta") {
		return "", sdk.ErrConflicto("Ya tienes una caja abierta.")
	}
	return id, err
}

// cajaAbierta bloquea la de quien pregunta, para que no cambie mientras se
// registra o se cierra. Devuelve "" si no tiene.
func cajaAbierta(tx sdk.Tx) (string, error) {
	ids, err := sdk.Filas[struct{ ID string }](tx, `SELECT id::text FROM dental.caja WHERE usuario_id = $1 AND cerrada_en IS NULL FOR NO KEY UPDATE`, tx.UsuarioID())
	if err != nil || len(ids) == 0 {
		return "", err
	}
	return ids[0].ID, nil
}

// CerrarCaja termina el turno y guarda cuánto debía haber.
func CerrarCaja(tx sdk.Tx, d dominio.DatosCierre) (r dominio.Caja, err error) {
	id, err := cajaAbierta(tx)
	if err != nil {
		return r, err
	}
	if id == "" {
		return r, sdk.ErrConflicto("No tienes una caja abierta.")
	}
	menos, err := sdk.Valor[bool](tx, `SELECT $1::text::numeric > $2::text::numeric`, d.Retiro, d.Contado)
	if err != nil {
		return r, err
	}
	if menos {
		return r, sdk.ErrDatos(map[string]string{"retiro": "No puedes sacar más de lo que contaste."})
	}
	esperado, err := efectivo(tx, id)
	if err != nil {
		return r, err
	}
	if _, err = tx.Ejecutar(`UPDATE dental.caja SET cerrada_en = now(), esperado = $2::text::numeric, contado = $3::text::numeric, nota = $4, retiro = $5::text::numeric WHERE id = $1`,
		id, esperado, d.Contado, d.Nota, d.Retiro); err != nil {
		return r, err
	}
	return sdk.Fila[dominio.Caja](tx, cajas+`WHERE c.id = $1`, id)
}

func efectivo(tx sdk.Tx, caja string) (string, error) {
	c, err := sdk.Fila[dominio.Caja](tx, cajas+`WHERE c.id = $1`, caja)
	return c.Esperado, err
}

// alcanza impide que una caja quede con menos efectivo que cero.
func alcanza(tx sdk.Tx, caja string) error {
	queda, err := efectivo(tx, caja)
	if err == nil && strings.HasPrefix(queda, "-") {
		return sdk.ErrConflicto("No hay suficiente efectivo en la caja.")
	}
	return err
}

// Registrar anota dinero que entra o sale. Va a la caja abierta de quien lo
// registra; sinCaja permite lo que no es efectivo aunque no tenga una.
func Registrar(tx sdk.Tx, d dominio.DatosMovimiento, autor string, sinCaja bool) (r dominio.Movimiento, err error) {
	if d.PacienteID != "" { // bloqueado, para que dos devoluciones no se sumen
		ids, err := sdk.Filas[struct{ ID string }](tx, `SELECT id::text FROM dental.paciente WHERE id::text = $1 FOR NO KEY UPDATE`, d.PacienteID)
		if err != nil {
			return r, err
		}
		if len(ids) == 0 {
			return r, sdk.ErrDatos(map[string]string{"paciente_id": "Elige el paciente."})
		}
	}
	caja, err := cajaAbierta(tx)
	if err != nil {
		return r, err
	}
	if caja == "" && (d.Metodo == "efectivo" || !sinCaja) {
		return r, sdk.ErrConflicto("Abre tu caja para registrar este movimiento.")
	}
	numero, err := siguienteNumero(tx, "ultimo_recibo")
	if err != nil {
		return r, err
	}
	id, err := sdk.Valor[string](tx, `
		INSERT INTO dental.movimiento (numero, tipo, metodo, monto, fecha, paciente_id, caja_id, categoria, concepto, creado_por, autor)
		VALUES ($1, $2, $3, $4::text::numeric, (now() AT TIME ZONE `+zona+`)::date, nullif($5::text, '')::uuid, nullif($6::text, '')::uuid, $7, $8, $9, $10) RETURNING id::text`,
		numero, d.Tipo, d.Metodo, d.Monto, d.PacienteID, caja, d.Categoria, d.Concepto, tx.UsuarioID(), autor)
	if err != nil {
		return r, err
	}
	if d.Tipo == "devolucion" {
		if err := pagadoAlcanza(tx, d.PacienteID); err != nil {
			return r, err
		}
	}
	if caja != "" && (d.Tipo == "gasto" || d.Tipo == "devolucion") && d.Metodo == "efectivo" {
		if err := alcanza(tx, caja); err != nil {
			return r, err
		}
	}
	if d.PacienteID != "" {
		if _, err := tx.Ejecutar(`UPDATE dental.movimiento SET saldo = (SELECT exigible - pagado FROM dental.cuenta WHERE paciente_id = $2) WHERE id = $1`, id, d.PacienteID); err != nil {
			return r, err
		}
	}
	return Movimiento(tx, id)
}

func pagadoAlcanza(tx sdk.Tx, paciente string) error {
	menos, err := sdk.Valor[bool](tx, `SELECT pagado < 0 FROM dental.cuenta WHERE paciente_id = $1`, paciente)
	if err == nil && menos {
		return sdk.ErrConflicto("No se puede devolver más de lo que el paciente pagó.")
	}
	return err
}

// Movimiento devuelve uno. El de un paciente es su recibo.
func Movimiento(tx sdk.Tx, id string) (dominio.Movimiento, error) {
	return sdk.Fila[dominio.Movimiento](tx, movimientos+`WHERE m.id = $1`, id)
}

// ListarMovimientos devuelve los más nuevos primero.
func ListarMovimientos(tx sdk.Tx, cur sdk.Cursor, busca, tipo, desde, hasta, categoria string) ([]dominio.Movimiento, error) {
	return sdk.Filas[dominio.Movimiento](tx, movimientos+`WHERE `+filtraMovimientos+` AND ($6::uuid IS NULL OR m.id < $6::uuid) ORDER BY m.id DESC LIMIT $7`,
		busca, tipo, desde, hasta, categoria, cur.Despues, cur.Limite+1)
}

// ContarMovimientos dice cuántos hay con ese filtro.
func ContarMovimientos(tx sdk.Tx, busca, tipo, desde, hasta, categoria string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM dental.movimiento m LEFT JOIN dental.paciente p ON p.id = m.paciente_id WHERE `+filtraMovimientos, busca, tipo, desde, hasta, categoria)
}

// ResumenMovimientos suma los de ese filtro.
func ResumenMovimientos(tx sdk.Tx, busca, tipo, desde, hasta, categoria string) (dominio.ResumenMovimientos, error) {
	return sdk.Fila[dominio.ResumenMovimientos](tx, `SELECT ingresos::text, gastos::text, (ingresos - gastos)::text AS resultado
		FROM (SELECT `+ingresos+` AS ingresos, `+gastos+` AS gastos FROM dental.movimiento m LEFT JOIN dental.paciente p ON p.id = m.paciente_id
		  WHERE m.anulado_en IS NULL AND `+filtraMovimientos+`) x`, busca, tipo, desde, hasta, categoria)
}

// PorCobrar junta a los pacientes que deben.
func PorCobrar(tx sdk.Tx) (r dominio.PorCobrar, err error) {
	if r, err = sdk.Fila[dominio.PorCobrar](tx, `SELECT coalesce(sum(exigible - pagado), 0)::numeric(12,2)::text AS total, count(*)::int AS pacientes,
		(SELECT (`+ingresos+`)::text FROM dental.movimiento WHERE paciente_id IS NOT NULL AND anulado_en IS NULL AND fecha = (now() AT TIME ZONE `+zona+`)::date) AS cobrado_hoy,
		NULL::text[] AS deudores FROM dental.cuenta WHERE exigible > pagado`); err != nil {
		return r, err
	}
	r.Deudores, err = sdk.Filas[dominio.Deudor](tx, `SELECT p.id::text, p.nombre, p.telefono, (c.exigible - c.pagado)::text AS saldo,
		coalesce((SELECT max(fecha)::text FROM dental.movimiento WHERE paciente_id = p.id AND tipo = 'pago' AND anulado_en IS NULL), '') AS ultimo_pago
		FROM dental.cuenta c JOIN dental.paciente p ON p.id = c.paciente_id WHERE c.exigible > c.pagado ORDER BY c.exigible - c.pagado DESC, p.id LIMIT 200`)
	return r, err
}

// AnularMovimiento lo deja sin efecto. Si su caja ya se cerró no se puede,
// porque cambiaría un cierre ya contado. todas permite los de otras personas.
func AnularMovimiento(tx sdk.Tx, id, motivo string, todas bool) error {
	type fila struct {
		Tipo, PacienteID, CajaID string
		Mia, Cerrada, Anulado    bool
	}
	buscar := func() (fila, error) {
		return sdk.Fila[fila](tx, `SELECT m.tipo, coalesce(m.paciente_id::text, '') AS paciente_id, coalesce(m.caja_id::text, '') AS caja_id,
			coalesce(c.usuario_id = $2, false) AS mia, coalesce(c.cerrada_en IS NOT NULL, false) AS cerrada, m.anulado_en IS NOT NULL AS anulado
			FROM dental.movimiento m LEFT JOIN dental.caja c ON c.id = m.caja_id WHERE m.id = $1`, id, tx.UsuarioID())
	}
	m, err := buscar()
	if err != nil {
		return err
	}
	// Mismo orden que Registrar: primero el paciente y después la caja.
	if _, err := tx.Ejecutar(`SELECT 1 FROM dental.paciente WHERE id::text = $1 FOR NO KEY UPDATE`, m.PacienteID); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`SELECT 1 FROM dental.caja WHERE id::text = $1 FOR NO KEY UPDATE`, m.CajaID); err != nil {
		return err
	}
	if m, err = buscar(); err != nil { // pudo cambiar mientras esperaba
		return err
	}
	switch {
	case !m.Mia && !todas:
		return sdk.ErrConflicto("Solo puedes anular lo que registraste en tu caja abierta.")
	case m.Anulado:
		return sdk.ErrConflicto("Este movimiento ya está anulado.")
	case m.Cerrada && m.Tipo == "pago":
		return sdk.ErrConflicto("La caja de este pago ya se cerró. Registra una devolución.")
	case m.Cerrada:
		return sdk.ErrConflicto("La caja de este movimiento ya se cerró. Registra uno contrario para corregirlo.")
	}
	if _, err := tx.Ejecutar(`UPDATE dental.movimiento SET anulado_en = now(), motivo_anulacion = $2 WHERE id = $1`, id, motivo); err != nil {
		return err
	}
	if m.Tipo == "pago" {
		if err := pagadoAlcanza(tx, m.PacienteID); err != nil {
			return err
		}
	}
	if m.CajaID != "" {
		return alcanza(tx, m.CajaID)
	}
	return nil
}
