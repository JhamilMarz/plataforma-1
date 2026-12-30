// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	colAjustes      = `codigo_pais, abre, cierra, telefono, direccion, especialidades, sillones, validez, guardado`
	colEspecialista = `id::text, nombre, especialidad, matricula, color, comision::text, activo`
	colTratamiento  = `id::text, nombre, categoria, precio::text, minutos, por_pieza, atiende, deja, activo`
	// zona de la empresa, para saber qué día es allí. La deja FijarZona.
	zona = `coalesce((SELECT zona FROM dental.ajustes), 'America/La_Paz')`
)

// Hoy es la fecha del consultorio.
func Hoy(tx sdk.Tx) (string, error) {
	return sdk.Valor[string](tx, `SELECT (now() AT TIME ZONE `+zona+`)::date::text`)
}

// FijarZona copia la zona horaria de la empresa, que las vistas de cuentas usan
// para saber qué cuotas vencieron. No escribe nada si no cambió.
func FijarZona(tx sdk.Tx, zona string) error {
	_, err := tx.Ejecutar(`INSERT INTO dental.ajustes (zona) SELECT $1 WHERE NOT EXISTS (SELECT 1 FROM dental.ajustes WHERE zona = $1)
		ON CONFLICT (tenant_id) DO UPDATE SET zona = excluded.zona`, zona)
	return err
}

// Base trae lo que usan casi todas las pantallas.
func Base(tx sdk.Tx, zona string) (b dominio.Base, err error) {
	b.Especialidades = dominio.Especialidades
	b.Marcas, b.Condiciones, b.CategoriasGasto = dominio.Marcas, dominio.Condiciones, dominio.CategoriasGasto
	if b.Hoy, err = sdk.Valor[string](tx, `SELECT (now() AT TIME ZONE $1)::date::text`, zona); err != nil {
		return b, err
	}
	if b.Ajustes, err = ajustes(tx); err != nil {
		return b, err
	}
	if b.Especialistas, err = sdk.Filas[dominio.Especialista](tx, `SELECT `+colEspecialista+` FROM dental.especialista ORDER BY id`); err != nil {
		return b, err
	}
	b.Tratamientos, err = sdk.Filas[dominio.Tratamiento](tx, `SELECT `+colTratamiento+` FROM dental.tratamiento ORDER BY categoria, nombre`)
	return b, err
}

// ajustes son los del consultorio o, si nadie los guardó, los iniciales.
func ajustes(tx sdk.Tx) (dominio.Ajustes, error) {
	as, err := sdk.Filas[dominio.Ajustes](tx, `SELECT `+colAjustes+` FROM dental.ajustes`)
	if err != nil || len(as) > 0 {
		return append(as, dominio.Ajustes{})[0], err
	}
	return dominio.Ajustes{Abre: 480, Cierra: 1200, Especialidades: []string{"general"}, Validez: 30}, nil
}

// GuardarAjustes reemplaza los del consultorio.
func GuardarAjustes(tx sdk.Tx, d dominio.Ajustes) error {
	_, err := tx.Ejecutar(`
		INSERT INTO dental.ajustes (codigo_pais, abre, cierra, telefono, direccion, especialidades, sillones, validez, guardado)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true)
		ON CONFLICT (tenant_id) DO UPDATE SET codigo_pais = $1, abre = $2, cierra = $3, telefono = $4, direccion = $5, especialidades = $6, sillones = $7, validez = $8, guardado = true`,
		d.CodigoPais, d.Abre, d.Cierra, d.Telefono, d.Direccion, d.Especialidades, d.Sillones, d.Validez)
	return err
}

// siguienteNumero da el próximo de presupuestos o recibos. La fila queda
// bloqueada hasta terminar, así que dos personas no reciben el mismo.
func siguienteNumero(tx sdk.Tx, columna string) (int, error) {
	return sdk.Valor[int](tx, `INSERT INTO dental.ajustes (`+columna+`) VALUES (1)
		ON CONFLICT (tenant_id) DO UPDATE SET `+columna+` = dental.ajustes.`+columna+` + 1 RETURNING `+columna)
}

// GuardarEspecialista crea uno si id está vacío, o lo modifica.
func GuardarEspecialista(tx sdk.Tx, id string, d dominio.DatosEspecialista) (dominio.Especialista, error) {
	if id == "" {
		return sdk.Fila[dominio.Especialista](tx, `
			INSERT INTO dental.especialista (nombre, especialidad, matricula, color, comision, activo)
			VALUES ($1, $2, $3, $4, $5::text::numeric, $6) RETURNING `+colEspecialista,
			d.Nombre, d.Especialidad, d.Matricula, d.Color, d.Comision, d.Activo)
	}
	return sdk.Fila[dominio.Especialista](tx, `
		UPDATE dental.especialista SET nombre = $2, especialidad = $3, matricula = $4, color = $5, comision = $6::text::numeric, activo = $7
		WHERE id = $1 RETURNING `+colEspecialista, id, d.Nombre, d.Especialidad, d.Matricula, d.Color, d.Comision, d.Activo)
}

// GuardarTratamiento crea uno si id está vacío, o lo modifica. Los presupuestos
// ya hechos conservan el nombre y el precio que tenían.
func GuardarTratamiento(tx sdk.Tx, id string, d dominio.DatosTratamiento) (t dominio.Tratamiento, err error) {
	if id == "" {
		t, err = sdk.Fila[dominio.Tratamiento](tx, `
			INSERT INTO dental.tratamiento (nombre, categoria, precio, minutos, por_pieza, atiende, deja, activo)
			VALUES ($1, $2, $3::text::numeric, $4, $5, $6, $7, $8) RETURNING `+colTratamiento,
			d.Nombre, d.Categoria, d.Precio, d.Minutos, d.PorPieza, d.Atiende, d.Deja, d.Activo)
	} else {
		t, err = sdk.Fila[dominio.Tratamiento](tx, `
			UPDATE dental.tratamiento SET nombre = $2, categoria = $3, precio = $4::text::numeric, minutos = $5, por_pieza = $6, atiende = $7, deja = $8, activo = $9
			WHERE id = $1 RETURNING `+colTratamiento, id, d.Nombre, d.Categoria, d.Precio, d.Minutos, d.PorPieza, d.Atiende, d.Deja, d.Activo)
	}
	if sdk.EsDuplicado(err, "tratamiento_nombre") {
		return t, sdk.ErrDatos(map[string]string{"nombre": "Ya existe un tratamiento con este nombre."})
	}
	return t, err
}

// AgregarHabituales crea los tratamientos comunes que falten de las
// especialidades encendidas, sin precio.
func AgregarHabituales(tx sdk.Tx) (n int64, err error) {
	a, err := ajustes(tx)
	if err != nil {
		return 0, err
	}
	for _, x := range a.Especialidades {
		for _, d := range dominio.Habituales[x] {
			r, err := tx.Ejecutar(`
				INSERT INTO dental.tratamiento (nombre, categoria, precio, minutos, por_pieza, atiende, deja, activo)
				VALUES ($1, $2, 0, $3, $4, $5, $6, true) ON CONFLICT DO NOTHING`, d.Nombre, d.Categoria, d.Minutos, d.PorPieza, d.Atiende, d.Deja)
			if err != nil {
				return n, err
			}
			n += r
		}
	}
	return n, nil
}

// referencia convierte una clave que no existe en un error de ese campo.
func referencia(err error, claves map[string]string) error {
	for clave, campo := range claves {
		if sdk.EsReferencia(err, clave) {
			return sdk.ErrDatos(map[string]string{campo: "Elige una opción de la lista."})
		}
	}
	return err
}
