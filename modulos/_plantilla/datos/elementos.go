// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/plantilla/dominio"
	"plataforma/sdk"
)

const columnas = `id::text, nombre, creado_en`

// Listar devuelve los elementos más nuevos primero.
func Listar(tx sdk.Tx, cur sdk.Cursor) ([]dominio.Elemento, error) {
	return sdk.Filas[dominio.Elemento](tx, `
		SELECT `+columnas+` FROM plantilla.elemento
		WHERE ($1::uuid IS NULL OR id < $1::uuid)
		ORDER BY id DESC LIMIT $2`, cur.Despues, cur.Limite+1)
}

// Insertar crea un elemento.
func Insertar(tx sdk.Tx, d dominio.DatosElemento) (dominio.Elemento, error) {
	return sdk.Fila[dominio.Elemento](tx, `
		INSERT INTO plantilla.elemento (nombre, creado_por)
		VALUES ($1, $2) RETURNING `+columnas, d.Nombre, tx.UsuarioID())
}

// Ejemplos crea datos ficticios para desarrollo y pruebas.
func Ejemplos(tx sdk.Tx) error {
	_, err := Insertar(tx, dominio.DatosElemento{Nombre: "Elemento de ejemplo"})
	return err
}
