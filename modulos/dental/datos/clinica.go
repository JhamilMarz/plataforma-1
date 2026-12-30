package datos

import (
	"fmt"
	"strings"

	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const colLinea = `l.id::text, l.presupuesto_id::text, l.tratamiento_id::text, l.nombre, l.pieza, l.caras, l.precio::text, l.importe::text,
	coalesce(l.hecha_en::text, '') AS hecha_en, coalesce(l.especialista_id::text, '') AS especialista_id,
	(SELECT count(*)::int FROM dental.evolucion e WHERE e.anulada_en IS NULL AND l.id = ANY(e.avances)
	  AND e.paciente_id = (SELECT paciente_id FROM dental.presupuesto WHERE id = l.presupuesto_id)) AS sesiones`

// Clinica trae la historia de un paciente.
func Clinica(tx sdk.Tx, paciente string) (c dominio.Clinica, err error) {
	if _, err = sdk.Valor[string](tx, `SELECT id::text FROM dental.paciente WHERE id = $1`, paciente); err != nil {
		return c, err
	}
	as, err := sdk.Filas[dominio.Antecedentes](tx, `SELECT alergias, medicamentos, condiciones, observaciones, true AS revisado
		FROM dental.antecedentes WHERE paciente_id = $1`, paciente)
	if err != nil {
		return c, err
	}
	c.Antecedentes.Condiciones = []string{}
	if len(as) > 0 {
		c.Antecedentes = as[0]
	}
	if c.Hallazgos, err = sdk.Filas[dominio.Hallazgo](tx, `SELECT id::text, pieza, cara, marca, creado_en
		FROM dental.hallazgo WHERE paciente_id = $1 AND retirado_en IS NULL ORDER BY pieza, id`, paciente); err != nil {
		return c, err
	}
	if c.Evoluciones, err = sdk.Filas[dominio.Evolucion](tx, `SELECT id::text, especialista_id::text, fecha::text, nota, indicaciones, hecho,
		anulada_en, motivo_anulacion, creado_en FROM dental.evolucion WHERE paciente_id = $1 ORDER BY fecha DESC, id DESC LIMIT 200`, paciente); err != nil {
		return c, err
	}
	// Lo pendiente todavía no lo hizo nadie: va quien lo presupuestó.
	c.Pendientes, err = sdk.Filas[dominio.Linea](tx, `SELECT `+strings.Replace(colLinea, "l.especialista_id", "b.especialista_id", 1)+` FROM dental.linea l JOIN dental.presupuesto b ON b.id = l.presupuesto_id
		WHERE b.paciente_id = $1 AND b.estado = 'aprobado' AND l.hecha_en IS NULL ORDER BY b.numero, l.orden`, paciente)
	if err != nil {
		return c, err
	}
	c.Marcado, err = sdk.Filas[dominio.Marcado](tx, `SELECT (creado_en AT TIME ZONE `+zona+`)::date::text AS fecha, marca, array_agg(DISTINCT pieza::int ORDER BY pieza::int) AS piezas
		FROM dental.hallazgo WHERE paciente_id = $1 AND evolucion_id IS NULL GROUP BY 1, 2 ORDER BY 1 DESC, 2 LIMIT 200`, paciente)
	return c, err
}

// GuardarAntecedentes reemplaza los de un paciente.
func GuardarAntecedentes(tx sdk.Tx, paciente string, d dominio.Antecedentes) error {
	_, err := tx.Ejecutar(`
		INSERT INTO dental.antecedentes (paciente_id, alergias, medicamentos, condiciones, observaciones, modificado_por)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id, paciente_id) DO UPDATE SET alergias = $2, medicamentos = $3, condiciones = $4, observaciones = $5, modificado_por = $6, modificado_en = now()`,
		paciente, d.Alergias, d.Medicamentos, d.Condiciones, d.Observaciones, tx.UsuarioID())
	if sdk.EsReferencia(err, "antecedentes_tenant_id_paciente_id_fkey") {
		return sdk.ErrNoEncontrado()
	}
	return err
}

// Marcar agrega una marca al odontograma. No falla si ya estaba.
func Marcar(tx sdk.Tx, paciente string, d dominio.DatosHallazgo) (dominio.Hallazgo, error) {
	_, err := tx.Ejecutar(`INSERT INTO dental.hallazgo (paciente_id, pieza, cara, marca, creado_por) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, paciente_id, pieza, cara, marca) WHERE retirado_en IS NULL DO NOTHING`, paciente, d.Pieza, d.Cara, d.Marca, tx.UsuarioID())
	if sdk.EsReferencia(err, "hallazgo_tenant_id_paciente_id_fkey") {
		return dominio.Hallazgo{}, sdk.ErrNoEncontrado()
	}
	if err != nil {
		return dominio.Hallazgo{}, err
	}
	return sdk.Fila[dominio.Hallazgo](tx, `SELECT id::text, pieza, cara, marca, creado_en FROM dental.hallazgo
		WHERE paciente_id = $1 AND pieza = $2 AND cara = $3 AND marca = $4 AND retirado_en IS NULL`, paciente, d.Pieza, d.Cara, d.Marca)
}

// Desmarcar retira una marca. La fila queda, para saber que existió.
func Desmarcar(tx sdk.Tx, id string) error {
	n, err := tx.Ejecutar(`UPDATE dental.hallazgo SET retirado_en = now() WHERE id = $1 AND retirado_en IS NULL`, id)
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

// Atender registra una atención completa y devuelve su id.
func Atender(tx sdk.Tx, paciente string, d dominio.DatosAtencion) (string, error) {
	// Bloquear al paciente evita registrar dos veces lo mismo.
	if _, err := sdk.Valor[string](tx, `SELECT id::text FROM dental.paciente WHERE id = $1 FOR NO KEY UPDATE`, paciente); err != nil {
		return "", err
	}
	if d.CitaID != "" {
		c, err := citaBloqueada(tx, d.CitaID)
		if err != nil {
			return "", err
		}
		if c.PacienteID != paciente {
			return "", sdk.ErrNoEncontrado()
		}
		if c.Estado != "atendida" && !dominio.PuedePasar(c.Estado, "atendida") {
			return "", sdk.ErrConflicto("La cita está cancelada o el paciente no asistió. Cámbiala antes de atender.")
		}
	}
	hoy, err := Hoy(tx)
	if err != nil {
		return "", err
	}
	evolucion, err := sdk.Valor[string](tx, `
		INSERT INTO dental.evolucion (paciente_id, especialista_id, cita_id, fecha, nota, indicaciones, hecho, creado_por)
		VALUES ($1, $2, nullif($3::text, '')::uuid, $4::text::date, $5, $6, '{}', $7) RETURNING id::text`,
		paciente, d.EspecialistaID, d.CitaID, hoy, d.Nota, d.Indicaciones, tx.UsuarioID())
	if sdk.EsDuplicado(err, "evolucion_cita") {
		return "", sdk.ErrConflicto("La atención de esta cita ya está registrada.")
	}
	if err != nil {
		return "", referencia(err, map[string]string{"evolucion_tenant_id_especialista_id_fkey": "especialista_id"})
	}
	if len(d.Hechas) > 0 {
		n, err := tx.Ejecutar(`
			UPDATE dental.linea l SET evolucion_id = $1, especialista_id = $2, hecha_en = $3::text::date
			FROM dental.presupuesto b WHERE b.id = l.presupuesto_id AND b.paciente_id = $4 AND b.estado = 'aprobado'
			  AND l.hecha_en IS NULL AND l.id = ANY($5::text[]::uuid[])`, evolucion, d.EspecialistaID, hoy, paciente, d.Hechas)
		if err != nil {
			return "", err
		}
		if n != int64(len(d.Hechas)) {
			return "", sdk.ErrConflicto("Uno de los tratamientos marcados ya se hizo o cambió. Recarga la página.")
		}
	}
	if len(d.Avances) > 0 {
		n, err := tx.Ejecutar(`UPDATE dental.evolucion SET avances = $2::text[]::uuid[] WHERE id = $1 AND cardinality($2::text[]) = (
			SELECT count(*) FROM dental.linea l JOIN dental.presupuesto b ON b.id = l.presupuesto_id
			WHERE b.paciente_id = $3 AND b.estado = 'aprobado' AND l.hecha_en IS NULL AND l.id = ANY($2::text[]::uuid[]))`, evolucion, d.Avances, paciente)
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", sdk.ErrConflicto("Uno de los tratamientos marcados ya se hizo o cambió. Recarga la página.")
		}
	}
	if len(d.Adicionales) > 0 {
		p := dominio.DatosPresupuesto{PacienteID: paciente, EspecialistaID: d.EspecialistaID, Descuento: "0", Inicial: "0", Lineas: d.Adicionales, Aprobar: true}
		id, err := crearPresupuesto(tx, p, true)
		if err != nil {
			return "", err
		}
		if _, err := tx.Ejecutar(`UPDATE dental.linea SET evolucion_id = $2, especialista_id = $3, hecha_en = $4::text::date WHERE presupuesto_id = $1`,
			id, evolucion, d.EspecialistaID, hoy); err != nil {
			return "", err
		}
	}
	if err := aplicar(tx, paciente, evolucion); err != nil {
		return "", err
	}
	if d.CitaID != "" {
		if _, err := tx.Ejecutar(`UPDATE dental.cita SET estado = 'atendida' WHERE id = $1`, d.CitaID); err != nil {
			return "", err
		}
	}
	// Sin fecha nueva, se quita el control que ya venció: es el de hoy.
	_, err = tx.Ejecutar(`UPDATE dental.paciente SET proximo_control = coalesce(nullif($2::text, '')::date,
		CASE WHEN proximo_control > $3::text::date THEN proximo_control END) WHERE id = $1`, paciente, d.Control, hoy)
	return evolucion, err
}

// aplicar lleva lo hecho en una atención al odontograma y a su texto.
func aplicar(tx sdk.Tx, paciente, evolucion string) error {
	type cambio struct {
		dominio.Linea
		Atiende, Deja string
	}
	cs, err := sdk.Filas[cambio](tx, `SELECT `+colLinea+`, t.atiende, t.deja FROM dental.linea l JOIN dental.tratamiento t ON t.id = l.tratamiento_id
		JOIN dental.presupuesto b ON b.id = l.presupuesto_id WHERE l.evolucion_id = $1 ORDER BY b.numero, l.orden`, evolucion)
	if err != nil {
		return err
	}
	hecho := make([]string, 0, len(cs))
	for _, c := range cs {
		hecho = append(hecho, c.Describir())
		if c.Pieza == nil {
			continue
		}
		// Una pieza que ya no está pierde sus demás marcas.
		retiradas, err := sdk.Filas[struct{ Cara string }](tx, `
			UPDATE dental.hallazgo SET retirado_en = now(), retirado_por = $3
			WHERE paciente_id = $1 AND pieza = $2 AND retirado_en IS NULL AND ($5 = 'ausente' AND marca <> 'ausente' OR $5 = 'implante' AND marca = 'ausente'
			  OR marca = $4 AND (cara = '' OR $6 = '' OR strpos($6, cara) > 0)) RETURNING cara`,
			paciente, *c.Pieza, evolucion, c.Atiende, c.Deja, c.Caras)
		if err != nil {
			return err
		}
		if c.Deja == "" {
			continue
		}
		caras := []string{""}
		if m, _ := dominio.BuscarMarca(c.Deja); m.PorCara {
			caras = strings.Split(c.Caras, "")
			if c.Caras == "" { // sin caras escritas, las que tenían el problema
				for _, r := range retiradas {
					if r.Cara != "" {
						caras = append(caras, r.Cara)
					}
				}
			}
			if len(caras) == 0 {
				caras = []string{"O"}
			}
		}
		if _, err := tx.Ejecutar(`INSERT INTO dental.hallazgo (paciente_id, pieza, cara, marca, evolucion_id, creado_por)
			SELECT $1, $2, x, $4, $5, $6 FROM unnest($3::text[]) x
			ON CONFLICT (tenant_id, paciente_id, pieza, cara, marca) WHERE retirado_en IS NULL DO NOTHING`,
			paciente, *c.Pieza, caras, c.Deja, evolucion, tx.UsuarioID()); err != nil {
			return err
		}
	}
	avances, err := sdk.Filas[dominio.Linea](tx, `SELECT `+colLinea+` FROM dental.linea l JOIN dental.presupuesto b ON b.id = l.presupuesto_id
		WHERE l.id = ANY((SELECT avances FROM dental.evolucion WHERE id = $1)::uuid[]) ORDER BY b.numero, l.orden`, evolucion)
	if err != nil {
		return err
	}
	for _, l := range avances {
		hecho = append(hecho, fmt.Sprintf("%s: sesión %d, sigue en otra", l.Describir(), l.Sesiones))
	}
	_, err = tx.Ejecutar(`UPDATE dental.evolucion SET hecho = $2 WHERE id = $1`, evolucion, hecho)
	return err
}

// AnularEvolucion deshace una atención: lo hecho vuelve a estar pendiente, el
// odontograma vuelve atrás y la cita queda en sala. El texto se conserva.
func AnularEvolucion(tx sdk.Tx, id, motivo string) error {
	paciente, err := sdk.Valor[string](tx, `SELECT p.id::text FROM dental.evolucion e JOIN dental.paciente p ON p.id = e.paciente_id WHERE e.id = $1 FOR NO KEY UPDATE OF p`, id)
	if err != nil {
		return err
	}
	n, err := tx.Ejecutar(`UPDATE dental.evolucion SET anulada_en = now(), motivo_anulacion = $2 WHERE id = $1 AND anulada_en IS NULL`, id, motivo)
	if err != nil {
		return err
	}
	if n == 0 {
		return sdk.ErrConflicto("Esta atención ya está anulada.")
	}
	for _, sql := range []string{
		`UPDATE dental.presupuesto b SET estado = 'rechazado' WHERE b.directo AND EXISTS (SELECT 1 FROM dental.linea l WHERE l.presupuesto_id = b.id AND l.evolucion_id = $1)`,
		`UPDATE dental.linea SET hecha_en = NULL, especialista_id = NULL, evolucion_id = NULL WHERE evolucion_id = $1`,
		`UPDATE dental.hallazgo SET retirado_en = now() WHERE evolucion_id = $1 AND retirado_en IS NULL`,
		`UPDATE dental.cita SET estado = 'en_sala' WHERE id = (SELECT cita_id FROM dental.evolucion WHERE id = $1)`,
	} {
		if _, err := tx.Ejecutar(sql, id); err != nil {
			return err
		}
	}
	_, err = tx.Ejecutar(`UPDATE dental.hallazgo h SET retirado_en = NULL, retirado_por = NULL
		WHERE h.retirado_por = $1 AND h.paciente_id = $2 AND NOT EXISTS (SELECT 1 FROM dental.hallazgo v WHERE v.paciente_id = h.paciente_id
		  AND v.pieza = h.pieza AND v.cara = h.cara AND v.marca = h.marca AND v.retirado_en IS NULL)`, id, paciente)
	return err
}

const colArchivo = `id::text, nombre, clase, tipo, tamano, pieza, creado_en`

// ListarArchivos de un paciente, los más nuevos primero.
func ListarArchivos(tx sdk.Tx, paciente string) ([]dominio.Archivo, error) {
	if _, err := sdk.Valor[string](tx, `SELECT id::text FROM dental.paciente WHERE id = $1`, paciente); err != nil {
		return nil, err
	}
	return sdk.Filas[dominio.Archivo](tx, `SELECT `+colArchivo+` FROM dental.archivo WHERE paciente_id = $1 ORDER BY id DESC LIMIT 500`, paciente)
}

// AgregarArchivo registra uno ya recibido.
func AgregarArchivo(tx sdk.Tx, paciente string, a sdk.Archivo, tipo string, d dominio.DatosArchivo, ejemplo bool) (dominio.Archivo, error) {
	r, err := sdk.Fila[dominio.Archivo](tx, `INSERT INTO dental.archivo (id, paciente_id, nombre, clase, tipo, tamano, pieza, ejemplo, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING `+colArchivo, a.ID, paciente, d.Nombre, d.Clase, tipo, a.Tamano, d.Pieza, ejemplo, tx.UsuarioID())
	if sdk.EsReferencia(err, "archivo_tenant_id_paciente_id_fkey") {
		return r, sdk.ErrNoEncontrado()
	}
	return r, err
}

// ArchivoGuardado dice cómo entregar uno.
type ArchivoGuardado struct {
	Tipo    string
	Ejemplo bool
}

// Archivo busca uno.
func Archivo(tx sdk.Tx, id string) (ArchivoGuardado, error) {
	return sdk.Fila[ArchivoGuardado](tx, `SELECT tipo, ejemplo FROM dental.archivo WHERE id = $1`, id)
}

// EliminarArchivo borra su fila.
func EliminarArchivo(tx sdk.Tx, id string) error {
	n, err := tx.Ejecutar(`DELETE FROM dental.archivo WHERE id = $1`, id)
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}
