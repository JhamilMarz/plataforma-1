package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// turnoAbierto devuelve el de quien hace la operación, o nil. Impide que se
// cierre hasta terminar.
func turnoAbierto(tx sdk.Tx) (*string, error) {
	type fila struct{ ID string }
	fs, err := sdk.Filas[fila](tx, `SELECT id::text FROM inventario.turno WHERE creado_por = $1 AND cerrado_en IS NULL FOR SHARE`, tx.UsuarioID())
	if err != nil || len(fs) == 0 {
		return nil, err
	}
	return &fs[0].ID, nil
}

const efectivoDe = `coalesce((SELECT sum(p.importe) FROM inventario.pago p WHERE p.turno_id = t.id AND p.medio = 'efectivo'), 0)`

const columnasTurno = `t.id::text, t.hecho_por, t.creado_en AS abierto_en, t.cerrado_en, t.inicial::text,
	coalesce(t.esperado, t.inicial + ` + efectivoDe + `)::text AS esperado, t.contado::text, (t.contado - t.esperado)::text AS diferencia, t.nota`

// Turno devuelve uno con su detalle. ve permite conocer el efectivo esperado
// de un turno abierto.
func Turno(tx sdk.Tx, id string, ve bool) (dominio.FichaTurno, error) {
	var f dominio.FichaTurno
	var err error
	if f.Turno, err = sdk.Fila[dominio.Turno](tx, `
		SELECT `+columnasTurno+` FROM inventario.turno t WHERE t.id = $1 AND ($2 OR t.creado_por = $3)`, id, ve, tx.UsuarioID()); err != nil {
		return f, err
	}
	oculta := !ve && f.Turno.CerradoEn == nil
	if oculta {
		f.Turno.Esperado = nil
	}
	if f.Medios, err = sdk.Filas[dominio.MedioTotal](tx, `
		SELECT medio AS nombre, sum(importe)::text AS importe FROM inventario.pago
		WHERE turno_id = $1 AND orden_id IS NOT NULL AND NOT ($2 AND medio = 'efectivo') GROUP BY 1 ORDER BY 1`, id, oculta); err != nil {
		return f, err
	}
	f.Movimientos, err = sdk.Filas[dominio.MovimientoCaja](tx, `
		SELECT id::text, importe::text, motivo, creado_en FROM inventario.pago WHERE turno_id = $1 AND orden_id IS NULL ORDER BY id`, id)
	return f, err
}

// MiCaja devuelve el turno abierto de quien pregunta.
func MiCaja(tx sdk.Tx, ve bool) (dominio.MiCaja, error) {
	c := dominio.MiCaja{}
	type fila struct{ ID, Contado string }
	fs, err := sdk.Filas[fila](tx, `
		SELECT id::text, coalesce(contado, 0)::text AS contado FROM inventario.turno
		WHERE creado_por = $1 ORDER BY cerrado_en IS NULL DESC, id DESC LIMIT 1`, tx.UsuarioID())
	if err != nil || len(fs) == 0 {
		return c, err
	}
	f, err := Turno(tx, fs[0].ID, ve)
	if err != nil {
		return c, err
	}
	if f.Turno.CerradoEn == nil {
		c.Abierta = &f
	} else {
		c.Sugerido = fs[0].Contado
	}
	return c, nil
}

// AbrirCaja empieza el turno de quien la abre.
func AbrirCaja(tx sdk.Tx, d dominio.AbrirCaja, quien string) (string, error) {
	id, err := sdk.Valor[string](tx, `INSERT INTO inventario.turno (inicial, hecho_por, creado_por) VALUES ($1::text::numeric, $2, $3) RETURNING id::text`,
		d.Inicial, quien, tx.UsuarioID())
	if sdk.EsDuplicado(err, "turno_abierto") {
		err = sdk.ErrConflicto("Ya tienes una caja abierta.")
	}
	return id, err
}

// CerrarCaja guarda lo que debía haber y lo que la persona contó.
func CerrarCaja(tx sdk.Tx, d dominio.CerrarCaja) (string, error) {
	type fila struct{ ID string }
	// El bloqueo espera a los cobros en curso, y la suma va aparte para verlos.
	fs, err := sdk.Filas[fila](tx, `SELECT id::text FROM inventario.turno WHERE creado_por = $1 AND cerrado_en IS NULL FOR UPDATE`, tx.UsuarioID())
	if err != nil {
		return "", err
	}
	if len(fs) == 0 {
		return "", sdk.ErrConflicto("No tienes una caja abierta.")
	}
	return sdk.Valor[string](tx, `
		UPDATE inventario.turno t SET cerrado_en = now(), contado = $2::text::numeric, nota = $3, esperado = t.inicial + `+efectivoDe+`
		WHERE t.id = $1 RETURNING t.id::text`, fs[0].ID, d.Contado, d.Nota)
}

// MoverCaja mete o saca efectivo del turno abierto.
func MoverCaja(tx sdk.Tx, d dominio.DatosMovimientoCaja, quien string) (string, error) {
	type fila struct{ ID string }
	fs, err := sdk.Filas[fila](tx, `SELECT id::text FROM inventario.turno WHERE creado_por = $1 AND cerrado_en IS NULL FOR UPDATE`, tx.UsuarioID())
	if err != nil {
		return "", err
	}
	if len(fs) == 0 {
		return "", sdk.ErrConflicto("Primero abre tu caja.")
	}
	if ya, err := usada(tx, d.Clave); err != nil || ya {
		return fs[0].ID, err
	}
	if d.Sale {
		d.Importe = "-" + d.Importe
	}
	_, err = tx.Ejecutar(`
		INSERT INTO inventario.pago (fecha, medio, importe, turno_id, motivo, clave, hecho_por, creado_por)
		VALUES ($1::text::date, 'efectivo', $2::text::numeric, $3, $4, $5, $6, $7)`, d.Fecha, d.Importe, fs[0].ID, d.Motivo, d.Clave, quien, tx.UsuarioID())
	return fs[0].ID, err
}

// Turnos devuelve los últimos: todos si ve es true, o solo los propios.
func Turnos(tx sdk.Tx, cur sdk.Cursor, ve bool) ([]dominio.Turno, error) {
	ts, err := sdk.Filas[dominio.Turno](tx, `
		SELECT `+columnasTurno+` FROM inventario.turno t
		WHERE ($1 OR t.creado_por = $2) AND ($3::uuid IS NULL OR t.id < $3::uuid) ORDER BY t.id DESC LIMIT $4`, ve, tx.UsuarioID(), cur.Despues, cur.Limite+1)
	for i := range ts {
		if !ve && ts[i].CerradoEn == nil {
			ts[i].Esperado = nil
		}
	}
	return ts, err
}
