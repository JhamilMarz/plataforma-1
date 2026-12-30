package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	pacientes = `SELECT p.id::text, p.nombre, p.documento, coalesce(p.nacimiento::text, '') AS nacimiento,
		extract(year FROM age((now() AT TIME ZONE ` + zona + `)::date, p.nacimiento))::int AS edad, p.sexo, p.telefono, p.correo,
		p.direccion, p.responsable, p.notas, coalesce(p.proximo_control::text, '') AS proximo_control, p.activo, p.creado_en,
		(c.exigible - c.pagado)::text AS saldo
		FROM dental.paciente p JOIN dental.cuenta c ON c.paciente_id = p.id `
	// filtraPacientes busca $1 en nombre, documento o teléfono, y aplica $2.
	filtraPacientes = `($1 = '' OR strpos(lower(p.nombre), lower($1)) > 0 OR strpos(lower(p.documento), lower($1)) > 0 OR strpos(p.telefono, $1) > 0)
		AND p.activo = ($2 <> 'archivados')
		AND ($2 <> 'deben' OR c.exigible > c.pagado)
		AND ($2 <> 'control' OR p.proximo_control <= (now() AT TIME ZONE ` + zona + `)::date + 7)`

	citas = `SELECT c.id::text, c.paciente_id::text, p.nombre AS paciente, p.telefono, c.especialista_id::text, c.fecha::text,
		c.inicio, c.minutos, c.motivo, c.estado, c.motivo_cancelacion
		FROM dental.cita c JOIN dental.paciente p ON p.id = c.paciente_id `
)

// ListarPacientes devuelve los más nuevos primero.
func ListarPacientes(tx sdk.Tx, cur sdk.Cursor, busca, filtro string) ([]dominio.Paciente, error) {
	return sdk.Filas[dominio.Paciente](tx, pacientes+`WHERE `+filtraPacientes+` AND ($3::uuid IS NULL OR p.id < $3::uuid)
		ORDER BY p.id DESC LIMIT $4`, busca, filtro, cur.Despues, cur.Limite+1)
}

// ContarPacientes dice cuántos hay con ese filtro.
func ContarPacientes(tx sdk.Tx, busca, filtro string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM dental.paciente p JOIN dental.cuenta c ON c.paciente_id = p.id WHERE `+filtraPacientes, busca, filtro)
}

// Paciente devuelve uno.
func Paciente(tx sdk.Tx, id string) (dominio.Paciente, error) {
	return sdk.Fila[dominio.Paciente](tx, pacientes+`WHERE p.id = $1`, id)
}

// GuardarPaciente crea uno si id está vacío, o lo modifica.
func GuardarPaciente(tx sdk.Tx, id string, d dominio.DatosPaciente) (dominio.Paciente, error) {
	args := []any{d.Nombre, d.Documento, d.Nacimiento, d.Sexo, d.Telefono, d.Correo, d.Direccion, d.Responsable, d.Notas, d.ProximoControl, d.Activo}
	var err error
	if id == "" {
		id, err = sdk.Valor[string](tx, `
			INSERT INTO dental.paciente (nombre, documento, nacimiento, sexo, telefono, correo, direccion, responsable, notas, proximo_control, activo, creado_por)
			VALUES ($1, $2, nullif($3::text, '')::date, $4, $5, $6, $7, $8, $9, nullif($10::text, '')::date, $11, $12) RETURNING id::text`, append(args, tx.UsuarioID())...)
	} else {
		id, err = sdk.Valor[string](tx, `
			UPDATE dental.paciente SET nombre = $1, documento = $2, nacimiento = nullif($3::text, '')::date, sexo = $4, telefono = $5, correo = $6,
				direccion = $7, responsable = $8, notas = $9, proximo_control = nullif($10::text, '')::date, activo = $11
			WHERE id = $12 RETURNING id::text`, append(args, id)...)
	}
	if sdk.EsDuplicado(err, "paciente_documento") {
		return dominio.Paciente{}, sdk.ErrDatos(map[string]string{"documento": "Ya existe un paciente con este documento."})
	}
	if err != nil {
		return dominio.Paciente{}, err
	}
	return Paciente(tx, id)
}

// CambiarControl fija o quita la fecha del próximo control.
func CambiarControl(tx sdk.Tx, id, fecha string) error {
	n, err := tx.Ejecutar(`UPDATE dental.paciente SET proximo_control = nullif($2::text, '')::date WHERE id = $1`, id, fecha)
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

// ListarCitas devuelve las de un rango de fechas, en orden.
func ListarCitas(tx sdk.Tx, desde, hasta string) ([]dominio.Cita, error) {
	return sdk.Filas[dominio.Cita](tx, citas+`WHERE c.fecha BETWEEN $1::text::date AND $2::text::date ORDER BY c.fecha, c.inicio, c.id`, desde, hasta)
}

// CitasDe devuelve las últimas de un paciente y las que vienen.
func CitasDe(tx sdk.Tx, paciente string) ([]dominio.Cita, error) {
	return sdk.Filas[dominio.Cita](tx, citas+`WHERE c.paciente_id = $1 ORDER BY c.fecha DESC, c.inicio DESC LIMIT 100`, paciente)
}

// Cita devuelve una.
func Cita(tx sdk.Tx, id string) (dominio.Cita, error) {
	return sdk.Fila[dominio.Cita](tx, citas+`WHERE c.id = $1`, id)
}

var refCita = map[string]string{
	"cita_tenant_id_paciente_id_fkey":     "paciente_id",
	"cita_tenant_id_especialista_id_fkey": "especialista_id",
}

// GuardarCita crea una si id está vacío, o la modifica. El especialista no
// puede tener dos a la misma hora.
func GuardarCita(tx sdk.Tx, id string, d dominio.DatosCita) (dominio.Cita, error) {
	if id != "" {
		c, err := citaBloqueada(tx, id)
		if err != nil {
			return c, err
		}
		if c.Estado == "atendida" {
			return c, sdk.ErrConflicto("Esta cita ya se atendió y no se puede mover.")
		}
		if !dominio.Ocupa(c.Estado) { // moverla la vuelve a reservar
			if _, err := tx.Ejecutar(`UPDATE dental.cita SET estado = 'programada', motivo_cancelacion = '' WHERE id = $1`, id); err != nil {
				return c, err
			}
		}
	}
	if err := libre(tx, id, d.EspecialistaID, d.Fecha, d.Inicio, d.Minutos); err != nil {
		return dominio.Cita{}, err
	}
	var err error
	if id == "" {
		id, err = sdk.Valor[string](tx, `
			INSERT INTO dental.cita (paciente_id, especialista_id, fecha, inicio, minutos, motivo, creado_por)
			VALUES ($1, $2, $3::text::date, $4, $5, $6, $7) RETURNING id::text`,
			d.PacienteID, d.EspecialistaID, d.Fecha, d.Inicio, d.Minutos, d.Motivo, tx.UsuarioID())
	} else {
		_, err = tx.Ejecutar(`UPDATE dental.cita SET paciente_id = $2, especialista_id = $3, fecha = $4::text::date, inicio = $5, minutos = $6, motivo = $7 WHERE id = $1`,
			id, d.PacienteID, d.EspecialistaID, d.Fecha, d.Inicio, d.Minutos, d.Motivo)
	}
	if err != nil {
		return dominio.Cita{}, referencia(err, refCita)
	}
	return Cita(tx, id)
}

func citaBloqueada(tx sdk.Tx, id string) (dominio.Cita, error) {
	return sdk.Fila[dominio.Cita](tx, citas+`WHERE c.id = $1 FOR NO KEY UPDATE OF c`, id)
}

// libre comprueba que el especialista y un sillón estén libres. Bloquea sus filas
// para que dos personas no reserven lo mismo a la vez. Los ajustes van primero,
// como en siguienteNumero, para que dos operaciones no se esperen entre sí.
func libre(tx sdk.Tx, cita, especialista, fecha string, inicio, minutos int) error {
	sillones, err := sdk.Filas[struct{ Sillones int }](tx, `SELECT sillones FROM dental.ajustes FOR NO KEY UPDATE`)
	if err != nil {
		return err
	}
	activos, err := sdk.Filas[struct{ Activo bool }](tx, `SELECT activo FROM dental.especialista WHERE id = $1 FOR NO KEY UPDATE`, especialista)
	if err != nil {
		return err
	}
	if len(activos) == 0 || !activos[0].Activo {
		return sdk.ErrDatos(map[string]string{"especialista_id": "Elige un especialista activo."})
	}
	ocupada, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM dental.cita
		WHERE especialista_id = $1 AND fecha = $2::text::date AND id::text <> $3 AND estado NOT IN ('cancelada', 'no_asistio')
		  AND inicio < $4::int + $5::int AND inicio + minutos > $4::int)`, especialista, fecha, cita, inicio, minutos)
	if err != nil {
		return err
	}
	if ocupada {
		return sdk.ErrDatos(map[string]string{"inicio": "Ese especialista ya tiene una cita a esa hora."})
	}
	if len(sillones) == 0 || sillones[0].Sillones == 0 {
		return nil
	}
	// Cuántas citas coinciden, en el momento más lleno de ese rato.
	juntas, err := sdk.Valor[int](tx, `WITH c AS (SELECT inicio, inicio + minutos AS fin FROM dental.cita
		  WHERE fecha = $1::text::date AND id::text <> $2 AND estado NOT IN ('cancelada', 'no_asistio') AND inicio < $3::int + $4::int AND inicio + minutos > $3::int)
		SELECT coalesce(max((SELECT count(*) FROM c WHERE c.inicio <= m.t AND c.fin > m.t)), 0)::int
		FROM (SELECT $3::int AS t UNION SELECT inicio FROM c WHERE inicio > $3::int) m`, fecha, cita, inicio, minutos)
	if err != nil {
		return err
	}
	if juntas >= sillones[0].Sillones {
		return sdk.ErrDatos(map[string]string{"inicio": "Todos los sillones están ocupados a esa hora."})
	}
	return nil
}

// CambiarCita pasa una cita a otro estado. motivo solo se guarda al cancelar.
func CambiarCita(tx sdk.Tx, id, estado, motivo string) (dominio.Cita, error) {
	c, err := citaBloqueada(tx, id)
	if err != nil || c.Estado == estado {
		return c, err
	}
	if !dominio.PuedePasar(c.Estado, estado) {
		return c, sdk.ErrConflicto("La cita no puede cambiar a ese estado.")
	}
	if c.Estado == "atendida" {
		escrita, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM dental.evolucion WHERE cita_id = $1 AND anulada_en IS NULL)`, id)
		if err != nil {
			return c, err
		}
		if escrita {
			return c, sdk.ErrConflicto("La atención ya está en la historia clínica. Anúlala allí para cambiar la cita.")
		}
	}
	if !dominio.Ocupa(c.Estado) {
		if err := libre(tx, id, c.EspecialistaID, c.Fecha, c.Inicio, c.Minutos); err != nil {
			if s, ok := err.(*sdk.Error); ok && s.Campos != nil {
				return c, sdk.ErrConflicto("Su hora ya está ocupada. Muévela a otra.")
			}
			return c, err
		}
	}
	if estado != "cancelada" {
		motivo = ""
	}
	c.Estado, c.MotivoCancelacion = estado, motivo
	_, err = tx.Ejecutar(`UPDATE dental.cita SET estado = $2, motivo_cancelacion = $3 WHERE id = $1`, id, estado, motivo)
	return c, err
}
