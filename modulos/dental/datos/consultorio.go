// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	colAjustes      = `moneda, codigo_pais, zona, abre, cierra, telefono, direccion, especialidades, sillones, guardado`
	colEspecialista = `id::text, nombre, especialidad, matricula, color, comision::text, activo`
	colTratamiento  = `id::text, nombre, categoria, precio::text, minutos, por_pieza, atiende, deja, activo`
	// zona del consultorio, para saber qué día es allí.
	zona = `coalesce((SELECT zona FROM dental.ajustes), 'America/La_Paz')`
)

// Hoy es la fecha del consultorio.
func Hoy(tx sdk.Tx) (string, error) {
	return sdk.Valor[string](tx, `SELECT (now() AT TIME ZONE `+zona+`)::date::text`)
}

// Base trae lo que usan casi todas las pantallas.
func Base(tx sdk.Tx) (b dominio.Base, err error) {
	b.Especialidades = dominio.Especialidades
	b.Marcas, b.Condiciones, b.CategoriasGasto = dominio.Marcas, dominio.Condiciones, dominio.CategoriasGasto
	if b.Hoy, err = Hoy(tx); err != nil {
		return b, err
	}
	as, err := sdk.Filas[dominio.Ajustes](tx, `SELECT `+colAjustes+` FROM dental.ajustes`)
	if err != nil {
		return b, err
	}
	b.Ajustes = dominio.Ajustes{Moneda: "Bs", CodigoPais: "591", Zona: "America/La_Paz", Abre: 480, Cierra: 1200, Especialidades: []string{"general"}}
	if len(as) > 0 {
		b.Ajustes = as[0]
	}
	if b.Especialistas, err = sdk.Filas[dominio.Especialista](tx, `SELECT `+colEspecialista+` FROM dental.especialista ORDER BY id`); err != nil {
		return b, err
	}
	b.Tratamientos, err = sdk.Filas[dominio.Tratamiento](tx, `SELECT `+colTratamiento+` FROM dental.tratamiento ORDER BY categoria, nombre`)
	return b, err
}

// GuardarAjustes reemplaza los del consultorio.
func GuardarAjustes(tx sdk.Tx, d dominio.Ajustes) error {
	existe, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM pg_timezone_names WHERE name = $1)`, d.Zona)
	if err != nil {
		return err
	}
	if !existe {
		return sdk.ErrDatos(map[string]string{"zona": "Elige una zona horaria."})
	}
	_, err = tx.Ejecutar(`
		INSERT INTO dental.ajustes (moneda, codigo_pais, zona, abre, cierra, telefono, direccion, especialidades, sillones, guardado)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, true)
		ON CONFLICT (tenant_id) DO UPDATE SET moneda = $1, codigo_pais = $2, zona = $3, abre = $4, cierra = $5, telefono = $6, direccion = $7, especialidades = $8, sillones = $9, guardado = true`,
		d.Moneda, d.CodigoPais, d.Zona, d.Abre, d.Cierra, d.Telefono, d.Direccion, d.Especialidades, d.Sillones)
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
	b, err := Base(tx)
	if err != nil {
		return 0, err
	}
	for _, x := range b.Ajustes.Especialidades {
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
