package datos

import (
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

const (
	leerOportunidad = `
		SELECT o.id::text, o.titulo, o.contacto_id::text, p.nombre AS contacto, p.empresa, p.telefono, o.monto::text,
		  o.etapa_id::text, e.nombre AS etapa, o.etapa_desde, o.cierre_previsto::text, o.responsable::text,
		  i.nombre AS responsable_nombre, o.estado, o.motivo, o.cerrada_el::text, o.espera_desde,
		  (SELECT min(vence) FROM crm.tarea t WHERE t.oportunidad_id = o.id AND t.hecha_en IS NULL)::text AS proxima, o.creado_en
		FROM crm.oportunidad o
		JOIN crm.contacto p ON p.id = o.contacto_id
		JOIN crm.etapa e ON e.id = o.etapa_id
		JOIN crm.integrante i ON i.usuario_id = o.responsable`
	// $3 es la persona elegida y $4 la búsqueda.
	filtroOportunidad = veOportunidad + ` AND ($3 = '' OR o.responsable::text = $3)
		AND ($4 = '' OR strpos(lower(o.titulo || ' ' || p.nombre || ' ' || p.empresa), lower($4)) > 0)`
)

// enEstado filtra por $5: un estado, espera (falta responder) o vacío para todas.
const enEstado = `($5 = '' OR o.estado = $5 OR ($5 = 'espera' AND o.espera_desde IS NOT NULL))`

// Tablero devuelve las ventas abiertas por etapa, primero las que cierran antes.
func Tablero(tx sdk.Tx, v Vista, busca string) (t dominio.Tablero, err error) {
	if t.Columnas, err = columnas(tx, v, busca); err != nil {
		return t, err
	}
	t.Oportunidades, err = sdk.Filas[dominio.Oportunidad](tx, leerOportunidad+`
		JOIN (SELECT o.id, row_number() OVER (PARTITION BY o.etapa_id ORDER BY o.cierre_previsto, o.id DESC) AS puesto
		  FROM crm.oportunidad o JOIN crm.contacto p ON p.id = o.contacto_id
		  WHERE o.estado = 'abierta' AND `+filtroOportunidad+`) x ON x.id = o.id AND x.puesto <= $5
		ORDER BY x.puesto`, v.Todo, v.Yo, v.De, busca, dominio.PorColumna)
	return t, err
}

func columnas(tx sdk.Tx, v Vista, busca string) ([]dominio.Columna, error) {
	return sdk.Filas[dominio.Columna](tx, `
		SELECT o.etapa_id::text, count(*) AS cantidad, sum(o.monto)::text AS monto
		FROM crm.oportunidad o JOIN crm.contacto p ON p.id = o.contacto_id
		WHERE o.estado = 'abierta' AND `+filtroOportunidad+` GROUP BY o.etapa_id`, v.Todo, v.Yo, v.De, busca)
}

// Oportunidades devuelve una lista, la más nueva primero. estado vacío son todas.
func Oportunidades(tx sdk.Tx, v Vista, cur sdk.Cursor, busca, estado string) ([]dominio.Oportunidad, error) {
	return sdk.Filas[dominio.Oportunidad](tx, leerOportunidad+` WHERE `+filtroOportunidad+`
		AND `+enEstado+` AND ($6::uuid IS NULL OR o.id < $6::uuid)
		ORDER BY o.id DESC LIMIT $7`, v.Todo, v.Yo, v.De, busca, estado, cur.Despues, cur.Limite+1)
}

// ContarOportunidades dice cuántas hay con esos filtros.
func ContarOportunidades(tx sdk.Tx, v Vista, busca, estado string) (int, error) {
	return sdk.Valor[int](tx, `
		SELECT count(*) FROM crm.oportunidad o JOIN crm.contacto p ON p.id = o.contacto_id
		WHERE `+filtroOportunidad+` AND `+enEstado, v.Todo, v.Yo, v.De, busca, estado)
}

// Oportunidad devuelve una que la persona puede ver.
func Oportunidad(tx sdk.Tx, v Vista, id string) (dominio.Oportunidad, error) {
	return sdk.Fila[dominio.Oportunidad](tx, leerOportunidad+` WHERE `+veOportunidad+` AND o.id = $3`, v.Todo, v.Yo, id)
}

// FichaOportunidad reúne lo que se ve de una venta.
func FichaOportunidad(tx sdk.Tx, v Vista, id string) (f dominio.FichaOportunidad, err error) {
	if f.Oportunidad, err = Oportunidad(tx, v, id); err != nil {
		return f, err
	}
	if f.Cotizaciones, err = sdk.Filas[dominio.Cotizacion](tx, leerCotizacion+` WHERE `+veOportunidad+`
		AND o.id = $3 ORDER BY q.id DESC`, v.Todo, v.Yo, id); err != nil {
		return f, err
	}
	if f.Tareas, err = tareasDe(tx, v, "oportunidad_id", id); err != nil {
		return f, err
	}
	f.Historia, err = historia(tx, v, "oportunidad_id", id)
	return f, err
}

func errEtapa() error {
	return sdk.ErrDatos(map[string]string{"etapa_id": "Esa etapa ya no existe. Recarga la página."})
}

// nombreEtapa devuelve ErrDatos si la etapa no existe.
func nombreEtapa(tx sdk.Tx, id string) (string, error) {
	if !sdk.EsID(id) {
		return "", errEtapa()
	}
	n, err := sdk.Valor[string](tx, `SELECT nombre FROM crm.etapa WHERE id = $1`, id)
	if esNoEncontrado(err) {
		return "", errEtapa()
	}
	return n, err
}

// CrearOportunidad registra una venta, con su cliente si es nuevo.
func CrearOportunidad(tx sdk.Tx, v Vista, d dominio.DatosOportunidad) (string, error) {
	responsable, err := Asignar(tx, v, d.Responsable, "")
	if err != nil {
		return "", err
	}
	if d.EtapaID == "" {
		d.EtapaID, err = sdk.Valor[string](tx, `SELECT id::text FROM crm.etapa ORDER BY orden, id LIMIT 1`)
	} else {
		_, err = nombreEtapa(tx, d.EtapaID)
	}
	if err != nil {
		return "", err
	}
	contacto, err := elegirCliente(tx, d.Cliente)
	if err != nil {
		return "", err
	}
	return sdk.Valor[string](tx, `
		INSERT INTO crm.oportunidad (titulo, contacto_id, monto, etapa_id, cierre_previsto, responsable, espera_desde, creado_por)
		VALUES ($1, $2, $3::text::numeric, $4, nullif($5::text, '')::date, $6, CASE WHEN $7 THEN now() END, $8) RETURNING id::text`,
		d.Titulo, contacto, d.Monto, d.EtapaID, d.CierrePrevisto, responsable, d.Espera, tx.UsuarioID())
}

// bloquear reserva una venta que la persona ve, para que dos cambios a la vez
// no se pisen, y devuelve cómo está.
func bloquear(tx sdk.Tx, v Vista, id string) (dominio.Oportunidad, error) {
	if _, err := tx.Ejecutar(`SELECT 1 FROM crm.oportunidad WHERE id = $1 FOR UPDATE`, id); err != nil {
		return dominio.Oportunidad{}, err
	}
	return Oportunidad(tx, v, id)
}

func abierta(tx sdk.Tx, v Vista, id string) (dominio.Oportunidad, error) {
	o, err := bloquear(tx, v, id)
	if err == nil && o.Estado != "abierta" {
		err = sdk.ErrConflicto("Esta venta ya está cerrada. Reábrela para cambiarla.")
	}
	return o, err
}

// CambiarOportunidad reemplaza los datos de una venta abierta. Una etapa vacía
// deja la que tiene.
func CambiarOportunidad(tx sdk.Tx, v Vista, id string, d dominio.DatosOportunidad) error {
	o, err := abierta(tx, v, id)
	if err != nil {
		return err
	}
	if d.Responsable == "" {
		d.Responsable = o.Responsable
	}
	responsable, err := Asignar(tx, v, d.Responsable, o.Responsable)
	if err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE crm.oportunidad SET titulo = $2, monto = $3::text::numeric, cierre_previsto = nullif($4::text, '')::date, responsable = $5
		WHERE id = $1`, id, d.Titulo, d.Monto, d.CierrePrevisto, responsable); err != nil {
		return err
	}
	if d.EtapaID != "" && d.EtapaID != o.EtapaID {
		return moverDesde(tx, o, d.EtapaID)
	}
	return nil
}

// MoverOportunidad la pasa a otra etapa. Si estaba cerrada, la reabre.
func MoverOportunidad(tx sdk.Tx, v Vista, id, etapa string) error {
	o, err := bloquear(tx, v, id)
	if err != nil || (o.Estado == "abierta" && o.EtapaID == etapa) {
		return err
	}
	return moverDesde(tx, o, etapa)
}

func moverDesde(tx sdk.Tx, o dominio.Oportunidad, etapa string) error {
	nombre, err := nombreEtapa(tx, etapa)
	if err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`
		UPDATE crm.oportunidad SET etapa_id = $2, etapa_desde = now(), estado = 'abierta', motivo = '', cerrada_el = NULL
		WHERE id = $1`, o.ID, etapa); err != nil {
		return err
	}
	texto := "Pasó de «" + o.Etapa + "» a «" + nombre + "»"
	if o.Estado != "abierta" {
		texto = "Reabrió la venta en «" + nombre + "»"
		if _, err := tx.Ejecutar(`UPDATE crm.cotizacion SET estado = 'enviada' WHERE oportunidad_id = $1 AND estado = 'aceptada'`, o.ID); err != nil {
			return err
		}
	}
	return anotarCambio(tx, "oportunidad", o.ID, texto)
}

// EsperarRespuesta anota que el cliente escribió, o que ya se le respondió.
func EsperarRespuesta(tx sdk.Tx, v Vista, id string, espera bool) error {
	if _, err := abierta(tx, v, id); err != nil {
		return err
	}
	if !espera {
		return atender(tx, "id", id)
	}
	_, err := tx.Ejecutar(`UPDATE crm.oportunidad SET espera_desde = coalesce(espera_desde, now()) WHERE id = $1`, id)
	return err
}

// atender quita la espera de una venta, o de todas las de un cliente, y guarda
// cuánto tardó la primera respuesta. columna es "id" o "contacto_id".
func atender(tx sdk.Tx, columna, id string) error {
	_, err := tx.Ejecutar(`
		UPDATE crm.oportunidad SET espera_desde = NULL,
		  respuesta_min = coalesce(respuesta_min, floor(extract(epoch FROM now() - espera_desde) / 60)::integer)
		WHERE `+columna+` = $1 AND espera_desde IS NOT NULL`, id)
	return err
}

// CerrarOportunidad la termina, ganada o perdida.
func CerrarOportunidad(tx sdk.Tx, v Vista, id string, d dominio.Cierre) error {
	if _, err := abierta(tx, v, id); err != nil {
		return err
	}
	if err := atender(tx, "id", id); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`DELETE FROM crm.tarea WHERE oportunidad_id = $1 AND cotizacion_id IS NOT NULL AND hecha_en IS NULL`, id); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`UPDATE crm.oportunidad SET estado = $2, motivo = $3, cerrada_el = $4::text::date WHERE id = $1`, id, d.Estado, d.Motivo, d.Fecha); err != nil {
		return err
	}
	texto := "Venta ganada"
	if d.Estado == "perdida" {
		texto = "Venta perdida: " + d.Motivo
	}
	return anotarCambio(tx, "oportunidad", id, texto)
}

// EliminarOportunidad la borra con sus cotizaciones, tareas y notas.
func EliminarOportunidad(tx sdk.Tx, v Vista, id string) error {
	return una(tx.Ejecutar(`DELETE FROM crm.oportunidad o WHERE `+veOportunidad+` AND id = $3`, v.Todo, v.Yo, id))
}

const leerCotizacion = `
	SELECT q.id::text, q.numero, o.id::text AS oportunidad_id, o.titulo AS oportunidad, o.estado = 'abierta' AS abierta,
	  p.nombre AS contacto, p.empresa, p.telefono, q.estado, q.fecha::text, q.vence::text, q.lineas, q.descuento::text,
	  q.subtotal::text, q.total::text, q.nota, i.nombre AS vendedor, q.creado_en
	FROM crm.cotizacion q
	JOIN crm.oportunidad o ON o.id = q.oportunidad_id
	JOIN crm.contacto p ON p.id = o.contacto_id
	JOIN crm.integrante i ON i.usuario_id = o.responsable`

// Cotizacion devuelve una de una venta que la persona puede ver.
func Cotizacion(tx sdk.Tx, v Vista, id string) (dominio.Cotizacion, error) {
	return sdk.Fila[dominio.Cotizacion](tx, leerCotizacion+` WHERE `+veOportunidad+` AND q.id = $3`, v.Todo, v.Yo, id)
}

// Las cuentas se hacen en PostgreSQL, con decimales exactos. $1 son las líneas
// y $2 el descuento.
const cuentas = `
	WITH s AS (SELECT sum(round(cantidad * precio, 2)) AS subtotal
	  FROM jsonb_to_recordset($1::text::jsonb) AS x (cantidad numeric, precio numeric))
	SELECT subtotal::text, round(subtotal * (100 - $2::text::numeric) / 100, 2)::text AS total FROM s`

type suma struct{ Subtotal, Total string }

func calcular(tx sdk.Tx, d dominio.DatosCotizacion) (suma, error) {
	s, err := sdk.Fila[suma](tx, cuentas, aJSON(d.Lineas), d.Descuento)
	if err == nil && len(s.Subtotal) > len("9999999999.99") { // lo que admite el monto de una venta
		err = sdk.ErrDatos(map[string]string{"lineas": "El total es demasiado grande. Revisa cantidades y precios."})
	}
	return s, err
}

// CrearCotizacion agrega una a una venta abierta, con el número siguiente.
func CrearCotizacion(tx sdk.Tx, v Vista, oportunidad string, d dominio.DatosCotizacion) (string, error) {
	if _, err := abierta(tx, v, oportunidad); err != nil {
		return "", err
	}
	s, err := calcular(tx, d)
	if err != nil {
		return "", err
	}
	numero, err := siguiente(tx, "ultima_cotizacion")
	if err != nil {
		return "", err
	}
	return sdk.Valor[string](tx, `
		INSERT INTO crm.cotizacion (numero, oportunidad_id, fecha, vence, lineas, descuento, subtotal, total, nota, creado_por)
		VALUES ($1, $2, $3::text::date, nullif($4::text, '')::date, $5::text::jsonb, $6::text::numeric, $7::text::numeric, $8::text::numeric, $9, $10)
		RETURNING id::text`, numero, oportunidad, d.Fecha, d.Vence, aJSON(d.Lineas), d.Descuento, s.Subtotal, s.Total, d.Nota, tx.UsuarioID())
}

// siguiente da el próximo número. La fila queda reservada hasta confirmar, así
// que no se repite ni se salta. contador es una columna de crm.ajuste.
func siguiente(tx sdk.Tx, contador string) (int, error) {
	return sdk.Valor[int](tx, `UPDATE crm.ajuste SET `+contador+` = `+contador+` + 1 RETURNING `+contador)
}

// cotizable devuelve una cotización que todavía se puede cambiar.
func cotizable(tx sdk.Tx, v Vista, id string) (dominio.Cotizacion, error) {
	q, err := Cotizacion(tx, v, id)
	if err != nil {
		return q, err
	}
	if _, err := abierta(tx, v, q.OportunidadID); err != nil {
		return q, err
	}
	// Otra persona pudo cambiarla mientras se esperaba por la venta.
	if q, err = Cotizacion(tx, v, id); err == nil && q.Estado != "borrador" && q.Estado != "enviada" {
		err = sdk.ErrConflicto("Esta cotización ya tiene respuesta del cliente. Crea otra para cambiarla.")
	}
	return q, err
}

// CambiarCotizacion reemplaza el contenido de una sin respuesta.
func CambiarCotizacion(tx sdk.Tx, v Vista, id string, d dominio.DatosCotizacion) error {
	if _, err := cotizable(tx, v, id); err != nil {
		return err
	}
	s, err := calcular(tx, d)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`
		UPDATE crm.cotizacion SET fecha = $2::text::date, vence = nullif($3::text, '')::date, lineas = $4::text::jsonb,
		  descuento = $5::text::numeric, subtotal = $6::text::numeric, total = $7::text::numeric, nota = $8 WHERE id = $1`,
		id, d.Fecha, d.Vence, aJSON(d.Lineas), d.Descuento, s.Subtotal, s.Total, d.Nota)
	return err
}

// ResponderCotizacion anota qué pasó. Enviarla programa un recordatorio, y
// aceptarla gana la venta con su total.
func ResponderCotizacion(tx sdk.Tx, v Vista, id string, d dominio.EstadoCotizacion) error {
	q, err := cotizable(tx, v, id)
	if err != nil || q.Estado == d.Estado {
		return err
	}
	if _, err := tx.Ejecutar(`UPDATE crm.cotizacion SET estado = $2 WHERE id = $1`, id, d.Estado); err != nil {
		return err
	}
	verbo := map[string]string{"enviada": "Envió", "aceptada": "El cliente aceptó", "rechazada": "El cliente rechazó"}[d.Estado]
	if err := anotarCambio(tx, "oportunidad", q.OportunidadID, verbo+" la cotización "+numeroLargo(q.Numero)); err != nil {
		return err
	}
	switch d.Estado {
	case "enviada":
		if err := atender(tx, "id", q.OportunidadID); err != nil {
			return err
		}
		return recordarCotizacion(tx, q, d.Fecha)
	case "rechazada":
		_, err := tx.Ejecutar(`DELETE FROM crm.tarea WHERE cotizacion_id = $1 AND hecha_en IS NULL`, id)
		return err
	}
	if _, err := tx.Ejecutar(`UPDATE crm.oportunidad SET monto = $2::text::numeric WHERE id = $1`, q.OportunidadID, q.Total); err != nil {
		return err
	}
	return CerrarOportunidad(tx, v, q.OportunidadID, dominio.Cierre{Estado: "ganada", Fecha: d.Fecha})
}

// recordarCotizacion agenda preguntar por ella, salvo que la venta ya tenga
// algo que hacer hasta ese día o la empresa lo haya apagado.
func recordarCotizacion(tx sdk.Tx, q dominio.Cotizacion, fecha string) error {
	_, err := tx.Ejecutar(`
		INSERT INTO crm.tarea (titulo, tipo, vence, hora, responsable, contacto_id, oportunidad_id, cotizacion_id, creado_por)
		SELECT 'Preguntar por la cotización ' || $2::text, 'mensaje', $3::text::date + a.dias_cotizacion, '', o.responsable, o.contacto_id, o.id, $1::uuid, $4::uuid
		FROM crm.ajuste a, crm.oportunidad o
		WHERE a.dias_cotizacion > 0 AND o.id = $5 AND NOT EXISTS (SELECT 1 FROM crm.tarea t
		  WHERE t.oportunidad_id = o.id AND t.hecha_en IS NULL AND t.vence <= $3::text::date + a.dias_cotizacion)`,
		q.ID, numeroLargo(q.Numero), fecha, tx.UsuarioID(), q.OportunidadID)
	return err
}
