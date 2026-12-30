package datos

import (
	"fmt"

	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

const leerCaso = `
	SELECT c.id::text, c.numero, c.asunto, c.descripcion, c.contacto_id::text, p.nombre AS contacto, p.telefono, c.prioridad,
	  c.estado, c.responsable::text, i.nombre AS responsable_nombre, c.resuelto_en, c.creado_en
	FROM crm.caso c
	JOIN crm.contacto p ON p.id = c.contacto_id
	LEFT JOIN crm.integrante i ON i.usuario_id = c.responsable`

// Filtros de casos: $3 persona, $4 búsqueda, $5 cuáles: abiertos, cola,
// resueltos o vacío para todos. La cola se ve aunque se elija una persona.
const filtroCaso = veCaso + ` AND ($3 = '' OR c.responsable::text = $3 OR (c.responsable IS NULL AND $5 = 'cola'))
	AND ($4 = '' OR strpos(lower(c.asunto || ' ' || p.nombre || ' ' || p.empresa || ' #' || c.numero), lower($4)) > 0)
	AND ($5 = '' OR ($5 = 'abiertos' AND c.estado <> 'resuelto') OR ($5 = 'resueltos' AND c.estado = 'resuelto')
	  OR ($5 = 'cola' AND c.estado <> 'resuelto' AND c.responsable IS NULL))`

func numeroLargo(n int) string { return fmt.Sprintf("%04d", n) }

// Casos devuelve una lista, el más nuevo primero.
func Casos(tx sdk.Tx, v Vista, cur sdk.Cursor, busca, ver string) ([]dominio.Caso, error) {
	return sdk.Filas[dominio.Caso](tx, leerCaso+` WHERE `+filtroCaso+` AND ($6::uuid IS NULL OR c.id < $6::uuid)
		ORDER BY c.id DESC LIMIT $7`, v.Todo, v.Yo, v.De, busca, ver, cur.Despues, cur.Limite+1)
}

// ContarCasos dice cuántos hay con esos filtros.
func ContarCasos(tx sdk.Tx, v Vista, busca, ver string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM crm.caso c JOIN crm.contacto p ON p.id = c.contacto_id WHERE `+filtroCaso, v.Todo, v.Yo, v.De, busca, ver)
}

// Caso devuelve uno que la persona puede ver.
func Caso(tx sdk.Tx, v Vista, id string) (dominio.Caso, error) {
	return sdk.Fila[dominio.Caso](tx, leerCaso+` WHERE `+veCaso+` AND c.id = $3`, v.Todo, v.Yo, id)
}

// FichaCaso reúne lo que se ve de un caso.
func FichaCaso(tx sdk.Tx, v Vista, id string) (f dominio.FichaCaso, err error) {
	if f.Caso, err = Caso(tx, v, id); err != nil {
		return f, err
	}
	if f.Tareas, err = tareasDe(tx, v, "caso_id", id); err != nil {
		return f, err
	}
	f.Historia, err = historia(tx, v, "caso_id", id)
	return f, err
}

// asignarCaso es Asignar, pero vacío significa la cola.
func asignarCaso(tx sdk.Tx, v Vista, elegido, antes string) (*string, error) {
	if elegido == "" {
		return nil, nil
	}
	r, err := Asignar(tx, v, elegido, antes)
	return &r, err
}

// CrearCaso registra un caso, con su cliente si es nuevo.
func CrearCaso(tx sdk.Tx, v Vista, d dominio.DatosCaso) (string, error) {
	responsable, err := asignarCaso(tx, v, d.Responsable, "")
	if err != nil {
		return "", err
	}
	contacto, err := elegirCliente(tx, d.Cliente)
	if err != nil {
		return "", err
	}
	numero, err := siguiente(tx, "ultimo_caso")
	if err != nil {
		return "", err
	}
	return sdk.Valor[string](tx, `
		INSERT INTO crm.caso (numero, asunto, descripcion, contacto_id, prioridad, responsable, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text`,
		numero, d.Asunto, d.Descripcion, contacto, d.Prioridad, responsable, tx.UsuarioID())
}

// bloquearCaso reserva un caso y devuelve cómo está. Si otra persona lo tomó
// mientras se miraba, lo dice en vez de responder que no existe.
func bloquearCaso(tx sdk.Tx, v Vista, id string) (dominio.Caso, error) {
	if err := una(tx.Ejecutar(`SELECT 1 FROM crm.caso WHERE id = $1 FOR UPDATE`, id)); err != nil {
		return dominio.Caso{}, err
	}
	c, err := Caso(tx, v, id)
	if esNoEncontrado(err) {
		err = sdk.ErrConflicto("Otra persona del equipo ya está atendiendo este caso.")
	}
	return c, err
}

// CambiarCaso reemplaza los datos de un caso.
func CambiarCaso(tx sdk.Tx, v Vista, id string, d dominio.DatosCaso) error {
	c, err := bloquearCaso(tx, v, id)
	if err != nil {
		return err
	}
	antes := ""
	if c.Responsable != nil {
		antes = *c.Responsable
	}
	responsable, err := asignarCaso(tx, v, d.Responsable, antes)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`UPDATE crm.caso SET asunto = $2, descripcion = $3, prioridad = $4, responsable = $5 WHERE id = $1`,
		id, d.Asunto, d.Descripcion, d.Prioridad, responsable)
	return err
}

// MoverCaso cambia su estado. Atenderlo o resolverlo sin responsable se lo
// asigna a quien lo hace.
func MoverCaso(tx sdk.Tx, v Vista, id, estado string) error {
	c, err := bloquearCaso(tx, v, id)
	if err != nil || (c.Estado == estado && c.Responsable != nil) {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE crm.caso SET estado = $2, resuelto_en = CASE WHEN $2 = 'resuelto' THEN coalesce(resuelto_en, now()) END,
		  responsable = CASE WHEN $2 = 'nuevo' THEN responsable ELSE coalesce(responsable, $3::uuid) END
		WHERE id = $1`, id, estado, v.Yo); err != nil || c.Estado == estado {
		return err
	}
	texto := map[string]string{"nuevo": "Marcó el caso como nuevo", "en_curso": "Empezó a atender el caso",
		"esperando": "Quedó a la espera del cliente", "resuelto": "Resolvió el caso"}[estado]
	if c.Estado == "resuelto" {
		texto = "Reabrió el caso"
	}
	return anotarCambio(tx, "caso", id, texto)
}

// EliminarCaso lo borra con sus tareas y notas.
func EliminarCaso(tx sdk.Tx, v Vista, id string) error {
	return una(tx.Ejecutar(`DELETE FROM crm.caso c WHERE `+veCaso+` AND id = $3`, v.Todo, v.Yo, id))
}

// El título de una venta o un caso ajeno no se muestra, aunque la tarea sí.
const leerTarea = `
	SELECT t.id::text, t.titulo, t.tipo, t.vence::text, t.hora, t.responsable::text, i.nombre AS responsable_nombre,
	  t.contacto_id::text, p.nombre AS contacto, p.telefono, o.id::text AS oportunidad_id, o.titulo AS oportunidad,
	  c.id::text AS caso_id, c.asunto AS caso, t.hecha_en
	FROM crm.tarea t
	JOIN crm.integrante i ON i.usuario_id = t.responsable
	LEFT JOIN crm.contacto p ON p.id = t.contacto_id
	LEFT JOIN crm.oportunidad o ON o.id = t.oportunidad_id AND ` + veOportunidad + `
	LEFT JOIN crm.caso c ON c.id = t.caso_id AND ` + veCaso

// Filtros de tareas: $3 persona, $4 cuáles, $5 hoy. Las hechas van de la última
// a la primera, y las demás por fecha.
const filtroTarea = veTarea + ` AND ($3 = '' OR t.responsable::text = $3) AND CASE $4
	WHEN 'hechas' THEN t.hecha_en IS NOT NULL
	WHEN 'hoy' THEN t.hecha_en IS NULL AND t.vence <= $5::text::date
	WHEN 'proximas' THEN t.hecha_en IS NULL AND t.vence > $5::text::date
	ELSE t.hecha_en IS NULL AND $5::text <> '' END`

// Tareas devuelve una página. ver es hoy (con las atrasadas), proximas, hechas
// o vacío para todas las pendientes.
func Tareas(tx sdk.Tx, v Vista, cur sdk.Cursor, ver, hoy string) ([]dominio.Tarea, error) {
	// El cursor es el id de la última vista: su lugar se busca en la tabla.
	orden, sigue := `t.vence, t.hora, t.id`, `(t.vence, t.hora, t.id) > (SELECT vence, hora, id FROM crm.tarea WHERE id = $6::uuid)`
	if ver == "hechas" {
		orden, sigue = `t.hecha_en DESC, t.id DESC`, `(t.hecha_en, t.id) < (SELECT hecha_en, id FROM crm.tarea WHERE id = $6::uuid)`
	}
	return sdk.Filas[dominio.Tarea](tx, leerTarea+` WHERE `+filtroTarea+` AND ($6::uuid IS NULL OR `+sigue+`)
		ORDER BY `+orden+` LIMIT $7`, v.Todo, v.Yo, v.De, ver, hoy, cur.Despues, cur.Limite+1)
}

// ContarTareas dice cuántas hay con esos filtros.
func ContarTareas(tx sdk.Tx, v Vista, ver, hoy string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM crm.tarea t WHERE `+filtroTarea, v.Todo, v.Yo, v.De, ver, hoy)
}

// Agenda devuelve las tareas entre dos fechas, hechas o no.
func Agenda(tx sdk.Tx, v Vista, desde, hasta string) ([]dominio.Tarea, error) {
	return sdk.Filas[dominio.Tarea](tx, leerTarea+` WHERE `+veTarea+` AND ($3 = '' OR t.responsable::text = $3)
		AND t.vence BETWEEN $4::text::date AND $5::text::date ORDER BY t.vence, t.hora, t.id LIMIT 1000`, v.Todo, v.Yo, v.De, desde, hasta)
}

// tareasDe devuelve las pendientes de un contacto, una venta o un caso. Las
// terminadas ya están en su historia.
func tareasDe(tx sdk.Tx, v Vista, columna, id string) ([]dominio.Tarea, error) {
	return sdk.Filas[dominio.Tarea](tx, leerTarea+` WHERE `+veTarea+` AND t.`+columna+` = $3 AND t.hecha_en IS NULL
		ORDER BY t.vence, t.hora, t.id LIMIT 100`, v.Todo, v.Yo, id)
}

// CrearTarea agrega una tarea.
func CrearTarea(tx sdk.Tx, v Vista, d dominio.DatosTarea) (string, error) {
	responsable, err := Asignar(tx, v, d.Responsable, "")
	if err != nil {
		return "", err
	}
	l, err := vincular(tx, v, d.Vinculo)
	if err != nil {
		return "", err
	}
	return sdk.Valor[string](tx, `
		INSERT INTO crm.tarea (titulo, tipo, vence, hora, responsable, contacto_id, oportunidad_id, caso_id, creado_por)
		VALUES ($1, $2, $3::text::date, $4, $5, $6, $7, $8, $9) RETURNING id::text`,
		d.Titulo, d.Tipo, d.Vence, d.Hora, responsable, l.contacto, l.oportunidad, l.caso, tx.UsuarioID())
}

func bloquearTarea(tx sdk.Tx, v Vista, id string) (dominio.Tarea, error) {
	if _, err := tx.Ejecutar(`SELECT 1 FROM crm.tarea WHERE id = $1 FOR UPDATE`, id); err != nil {
		return dominio.Tarea{}, err
	}
	return sdk.Fila[dominio.Tarea](tx, leerTarea+` WHERE `+veTarea+` AND t.id = $3`, v.Todo, v.Yo, id)
}

// CambiarTarea reemplaza los datos de una tarea pendiente.
func CambiarTarea(tx sdk.Tx, v Vista, id string, d dominio.DatosTarea) error {
	t, err := bloquearTarea(tx, v, id)
	if err != nil {
		return err
	}
	if t.HechaEn != nil {
		return sdk.ErrConflicto("Esta tarea ya está terminada.")
	}
	if d.Responsable == "" {
		d.Responsable = t.Responsable
	}
	responsable, err := Asignar(tx, v, d.Responsable, t.Responsable)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`UPDATE crm.tarea SET titulo = $2, tipo = $3, vence = $4::text::date, hora = $5, responsable = $6 WHERE id = $1`,
		id, d.Titulo, d.Tipo, d.Vence, d.Hora, responsable)
	return err
}

// TerminarTarea la marca hecha y lo cuenta en la historia del cliente, o lo deshace.
func TerminarTarea(tx sdk.Tx, v Vista, id string, d dominio.Hecha) error {
	t, err := bloquearTarea(tx, v, id)
	if err != nil || (t.HechaEn != nil) == d.Hecha {
		return err
	}
	if !d.Hecha {
		if _, err := tx.Ejecutar(`DELETE FROM crm.seguimiento WHERE tarea_id = $1`, id); err != nil {
			return err
		}
		_, err := tx.Ejecutar(`UPDATE crm.tarea SET hecha_en = NULL WHERE id = $1`, id)
		return err
	}
	if _, err := tx.Ejecutar(`UPDATE crm.tarea SET hecha_en = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if t.Tipo != "tarea" {
		if err := (lazo{t.ContactoID, t.OportunidadID, t.CasoID}).atender(tx); err != nil {
			return err
		}
	}
	texto := t.Titulo
	if d.Resultado != "" {
		texto += "\n" + d.Resultado
	}
	_, err = tx.Ejecutar(`
		INSERT INTO crm.seguimiento (tipo, texto, contacto_id, oportunidad_id, caso_id, tarea_id, creado_por)
		SELECT tipo, $2, contacto_id, oportunidad_id, caso_id, id, $3 FROM crm.tarea WHERE id = $1 AND contacto_id IS NOT NULL`, id, texto, tx.UsuarioID())
	return err
}

// EliminarTarea la borra.
func EliminarTarea(tx sdk.Tx, v Vista, id string) error {
	return una(tx.Ejecutar(`DELETE FROM crm.tarea t WHERE `+veTarea+` AND id = $3`, v.Todo, v.Yo, id))
}
