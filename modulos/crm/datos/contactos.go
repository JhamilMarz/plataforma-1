package datos

import (
	"errors"

	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

const (
	columnasContacto = `id::text, nombre, empresa, cargo, telefono, correo, origen, notas, creado_en`
	// Busca $1 en los textos, y en el teléfono sin importar cómo se separó.
	buscaContacto = `($1 = '' OR strpos(lower(nombre || ' ' || empresa || ' ' || correo), lower($1)) > 0
		OR (regexp_replace($1, '\D', '', 'g') <> '' AND $1 !~ '[[:alpha:]]'
		  AND strpos(regexp_replace(telefono, '\D', '', 'g'), regexp_replace($1, '\D', '', 'g')) > 0))`
)

// Contactos devuelve los más nuevos primero.
func Contactos(tx sdk.Tx, cur sdk.Cursor, busca string) ([]dominio.Contacto, error) {
	return sdk.Filas[dominio.Contacto](tx, `
		SELECT `+columnasContacto+` FROM crm.contacto
		WHERE `+buscaContacto+` AND ($2::uuid IS NULL OR id < $2::uuid)
		ORDER BY id DESC LIMIT $3`, busca, cur.Despues, cur.Limite+1)
}

// ContarContactos dice cuántos hay con esa búsqueda.
func ContarContactos(tx sdk.Tx, busca string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM crm.contacto WHERE `+buscaContacto, busca)
}

// Contacto devuelve uno.
func Contacto(tx sdk.Tx, id string) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `SELECT `+columnasContacto+` FROM crm.contacto WHERE id = $1`, id)
}

// CrearContacto agrega un cliente.
func CrearContacto(tx sdk.Tx, d dominio.DatosContacto) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `
		INSERT INTO crm.contacto (nombre, empresa, cargo, telefono, correo, origen, notas, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+columnasContacto,
		d.Nombre, d.Empresa, d.Cargo, d.Telefono, d.Correo, d.Origen, d.Notas, tx.UsuarioID())
}

// CambiarContacto reemplaza los datos de un cliente.
func CambiarContacto(tx sdk.Tx, id string, d dominio.DatosContacto) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `
		UPDATE crm.contacto SET nombre = $2, empresa = $3, cargo = $4, telefono = $5, correo = $6, origen = $7, notas = $8
		WHERE id = $1 RETURNING `+columnasContacto, id, d.Nombre, d.Empresa, d.Cargo, d.Telefono, d.Correo, d.Origen, d.Notas)
}

// EliminarContacto borra un cliente sin ventas ni casos, con sus notas y tareas.
func EliminarContacto(tx sdk.Tx, id string) error {
	err := una(tx.Ejecutar(`DELETE FROM crm.contacto WHERE id = $1`, id))
	if sdk.EsReferencia(err, "oportunidad_contacto") || sdk.EsReferencia(err, "caso_contacto") {
		return sdk.ErrConflicto("Este cliente tiene ventas o casos. Elimínalos primero, o consérvalo para no perder su historia.")
	}
	return err
}

// Importar agrega clientes y se salta los que ya existen o vienen repetidos.
func Importar(tx sdk.Tx, filas []dominio.DatosContacto) (repetidos int, err error) {
	var claves []string
	for _, d := range filas {
		claves = append(claves, d.Identidad()...)
	}
	// Las mismas claves que DatosContacto.Identidad.
	existentes, err := sdk.Filas[struct{ Clave string }](tx, `
		SELECT DISTINCT k AS clave FROM crm.contacto, LATERAL (VALUES (right(regexp_replace(telefono, '\D', '', 'g'), 8)), (correo),
		  (CASE WHEN telefono = '' AND correo = '' THEN lower(nombre || '|' || empresa) END)) AS x (k)
		WHERE k = ANY ($1::text[])`, claves)
	if err != nil {
		return 0, err
	}
	vistas := map[string]bool{}
	for _, e := range existentes {
		vistas[e.Clave] = true
	}
	nuevos := []dominio.DatosContacto{}
	for _, d := range filas {
		repetida := false
		for _, k := range d.Identidad() {
			repetida = repetida || vistas[k]
			vistas[k] = true
		}
		if !repetida {
			nuevos = append(nuevos, d)
		}
	}
	_, err = tx.Ejecutar(`
		INSERT INTO crm.contacto (nombre, empresa, cargo, telefono, correo, origen, notas, creado_por)
		SELECT nombre, empresa, cargo, telefono, correo, origen, notas, $2 FROM jsonb_to_recordset($1::text::jsonb)
		  AS x (nombre text, empresa text, cargo text, telefono text, correo text, origen text, notas text)`, aJSON(nuevos), tx.UsuarioID())
	return len(filas) - len(nuevos), err
}

// Inactivos son los clientes que compraron y llevan días sin hacerlo, primero
// quien más compró. No aparece quien tiene una venta abierta o una tarea
// pendiente, ni con quien se habló en el último mes. La compra la decide quien
// mira, pero lo demás cuenta para todo el equipo: así nadie escribe dos veces.
func Inactivos(tx sdk.Tx, v Vista, hoy string, limite int) ([]dominio.Inactivo, error) {
	return sdk.Filas[dominio.Inactivo](tx, `
		SELECT p.id::text, p.nombre, p.empresa, p.telefono, max(o.cerrada_el)::text AS ultima_compra, count(*) AS compras, sum(o.monto)::text AS comprado
		FROM crm.oportunidad o JOIN crm.contacto p ON p.id = o.contacto_id
		WHERE o.estado = 'ganada' AND `+mias+`
		  AND NOT EXISTS (SELECT 1 FROM crm.oportunidad x, crm.ajuste a WHERE x.contacto_id = p.id AND (x.estado = 'abierta'
		    OR (x.estado = 'ganada' AND (a.dias_inactivo = 0 OR x.cerrada_el > $4::text::date - a.dias_inactivo))))
		  AND NOT EXISTS (SELECT 1 FROM crm.tarea t WHERE t.contacto_id = p.id AND t.hecha_en IS NULL)
		  AND NOT EXISTS (SELECT 1 FROM crm.seguimiento s WHERE s.contacto_id = p.id AND s.tipo IN ('llamada', 'mensaje', 'reunion')
		    AND s.creado_en > $4::text::date - 30)
		GROUP BY p.id, p.nombre, p.empresa, p.telefono ORDER BY sum(o.monto) DESC, p.id LIMIT $5`, v.Todo, v.Yo, v.De, hoy, limite)
}

// elegirCliente devuelve el contacto elegido, o crea el nuevo.
func elegirCliente(tx sdk.Tx, c dominio.Cliente) (string, error) {
	if c.Nuevo != nil {
		n, err := CrearContacto(tx, *c.Nuevo)
		return n.ID, err
	}
	falta := sdk.ErrDatos(map[string]string{"contacto_id": "Ese cliente ya no existe. Elige otro."})
	if !sdk.EsID(c.ContactoID) {
		return "", falta
	}
	ok, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM crm.contacto WHERE id = $1)`, c.ContactoID)
	if err == nil && !ok {
		err = falta
	}
	return c.ContactoID, err
}

// FichaContacto reúne lo que la persona puede ver de un cliente.
func FichaContacto(tx sdk.Tx, v Vista, id string) (f dominio.FichaContacto, err error) {
	if f.Contacto, err = Contacto(tx, id); err != nil {
		return f, err
	}
	if f.Oportunidades, err = sdk.Filas[dominio.Oportunidad](tx, leerOportunidad+` WHERE `+veOportunidad+`
		AND o.contacto_id = $3 ORDER BY (o.estado = 'abierta') DESC, o.id DESC LIMIT 100`, v.Todo, v.Yo, id); err != nil {
		return f, err
	}
	if f.Casos, err = sdk.Filas[dominio.Caso](tx, leerCaso+` WHERE `+veCaso+`
		AND c.contacto_id = $3 ORDER BY (c.estado = 'resuelto'), c.id DESC LIMIT 100`, v.Todo, v.Yo, id); err != nil {
		return f, err
	}
	if f.Tareas, err = tareasDe(tx, v, "contacto_id", id); err != nil {
		return f, err
	}
	f.Historia, err = historia(tx, v, "contacto_id", id)
	return f, err
}

// historia devuelve lo último de un contacto, una venta o un caso. columna la
// escribe este paquete, nunca la persona. Si se ve la nota se decide por la
// venta o el caso del que cuelga.
func historia(tx sdk.Tx, v Vista, columna, id string) ([]dominio.Seguimiento, error) {
	return sdk.Filas[dominio.Seguimiento](tx, `
		SELECT s.id::text, s.tipo, s.texto, coalesce(i.nombre, 'Alguien del equipo') AS autor,
		  s.creado_por = $2::uuid AND s.tipo <> 'cambio' AND s.tarea_id IS NULL AS propia, s.creado_en,
		  o.id::text AS oportunidad_id, o.titulo AS oportunidad, c.id::text AS caso_id, c.asunto AS caso
		FROM crm.seguimiento s
		LEFT JOIN crm.integrante i ON i.usuario_id = s.creado_por
		LEFT JOIN crm.oportunidad o ON o.id = s.oportunidad_id
		LEFT JOIN crm.caso c ON c.id = s.caso_id
		WHERE s.`+columna+` = $3 AND (s.oportunidad_id IS NULL OR `+veOportunidad+`) AND (s.caso_id IS NULL OR `+veCaso+`)
		ORDER BY s.id DESC LIMIT 200`, v.Todo, v.Yo, id)
}

// lazo es un vínculo comprobado, listo para guardar.
type lazo struct{ contacto, oportunidad, caso *string }

// vincular comprueba que la persona ve de qué trata la nota o la tarea, y toma
// el cliente de la venta o del caso.
func vincular(tx sdk.Tx, v Vista, d dominio.Vinculo) (l lazo, err error) {
	for _, id := range []string{d.ContactoID, d.OportunidadID, d.CasoID} {
		if id != "" && !sdk.EsID(id) {
			return l, sdk.ErrNoEncontrado()
		}
	}
	var contacto string
	switch {
	case d.OportunidadID != "" && d.CasoID != "":
		return l, sdk.ErrSolicitud("Elige una venta o un caso, no los dos.")
	case d.OportunidadID != "":
		l.oportunidad = &d.OportunidadID
		contacto, err = sdk.Valor[string](tx, `SELECT contacto_id::text FROM crm.oportunidad o WHERE `+veOportunidad+` AND id = $3`, v.Todo, v.Yo, d.OportunidadID)
	case d.CasoID != "":
		l.caso = &d.CasoID
		contacto, err = sdk.Valor[string](tx, `SELECT contacto_id::text FROM crm.caso c WHERE `+veCaso+` AND id = $3`, v.Todo, v.Yo, d.CasoID)
	case d.ContactoID != "":
		contacto, err = sdk.Valor[string](tx, `SELECT id::text FROM crm.contacto WHERE id = $1`, d.ContactoID)
	default:
		return l, nil
	}
	l.contacto = &contacto
	return l, err
}

// atender quita la espera de lo que trata un contacto con el cliente. Hablar de
// un caso no responde a sus ventas.
func (l lazo) atender(tx sdk.Tx) error {
	switch {
	case l.oportunidad != nil:
		return atender(tx, "id", *l.oportunidad)
	case l.contacto != nil && l.caso == nil:
		return atender(tx, "contacto_id", *l.contacto)
	}
	return nil
}

// Anotar escribe una nota en la historia de un cliente.
func Anotar(tx sdk.Tx, v Vista, d dominio.DatosSeguimiento) (string, error) {
	l, err := vincular(tx, v, d.Vinculo)
	if err != nil {
		return "", err
	}
	if l.contacto == nil {
		return "", sdk.ErrSolicitud("Falta decir de qué cliente es la nota.")
	}
	if d.Tipo != "nota" {
		if err := l.atender(tx); err != nil {
			return "", err
		}
	}
	return sdk.Valor[string](tx, `
		INSERT INTO crm.seguimiento (tipo, texto, contacto_id, oportunidad_id, caso_id, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`, d.Tipo, d.Texto, l.contacto, l.oportunidad, l.caso, tx.UsuarioID())
}

// anotarCambio deja en la historia algo que hizo el sistema. tabla es
// "oportunidad" o "caso".
func anotarCambio(tx sdk.Tx, tabla, id, texto string) error {
	_, err := tx.Ejecutar(`
		INSERT INTO crm.seguimiento (tipo, texto, contacto_id, `+tabla+`_id, creado_por)
		SELECT 'cambio', $2, contacto_id, id, $3 FROM crm.`+tabla+` WHERE id = $1`, id, texto, tx.UsuarioID())
	return err
}

// EliminarNota borra una nota propia.
func EliminarNota(tx sdk.Tx, id string) error {
	return una(tx.Ejecutar(`DELETE FROM crm.seguimiento WHERE id = $1 AND creado_por = $2 AND tipo <> 'cambio' AND tarea_id IS NULL`, id, tx.UsuarioID()))
}

func esNoEncontrado(err error) bool {
	e, ok := errors.AsType[*sdk.Error](err)
	return ok && e.Estado == 404
}
