package datos

import (
	"plataforma/modulos/musica/dominio"
	"plataforma/sdk"
)

// ObtenerLista devuelve una lista de la persona. Las de otras no existen para ella.
func ObtenerLista(tx sdk.Tx, id string) (dominio.Lista, error) {
	return sdk.Fila[dominio.Lista](tx, leerListas+` AND id = $2`, tx.UsuarioID(), id)
}

// CrearLista crea una vacía.
func CrearLista(tx sdk.Tx, d dominio.DatosLista) (dominio.Lista, error) {
	n, err := sdk.Valor[int](tx, `SELECT count(*) FROM musica.lista WHERE usuario_id = $1`, tx.UsuarioID())
	if err != nil {
		return dominio.Lista{}, err
	}
	if n >= dominio.MaximoListas {
		return dominio.Lista{}, sdk.ErrConflicto("Llegaste al máximo de listas. Elimina alguna para crear otra.")
	}
	id, err := sdk.Valor[string](tx, `INSERT INTO musica.lista (usuario_id, nombre, descripcion) VALUES ($1, $2, $3) RETURNING id::text`,
		tx.UsuarioID(), d.Nombre, d.Descripcion)
	if err != nil {
		return dominio.Lista{}, err
	}
	return ObtenerLista(tx, id)
}

// CambiarLista cambia su nombre y descripción.
func CambiarLista(tx sdk.Tx, id string, d dominio.DatosLista) error {
	return una(tx.Ejecutar(`UPDATE musica.lista SET nombre = $3, descripcion = $4 WHERE id = $1 AND usuario_id = $2`, id, tx.UsuarioID(), d.Nombre, d.Descripcion))
}

// EliminarLista la borra. Las canciones siguen en la biblioteca.
func EliminarLista(tx sdk.Tx, id string) error {
	return una(tx.Ejecutar(`DELETE FROM musica.lista WHERE id = $1 AND usuario_id = $2`, id, tx.UsuarioID()))
}

// bloquear hace esperar a otro cambio de la misma lista, y comprueba de quién es.
func bloquear(tx sdk.Tx, id string) error {
	_, err := sdk.Valor[int](tx, `SELECT 1 FROM musica.lista WHERE id = $1 AND usuario_id = $2 FOR UPDATE`, id, tx.UsuarioID())
	return err
}

// Las canciones que no existen se ignoran: alguien pudo eliminarlas mientras tanto.
const agregar = `
	INSERT INTO musica.lista_cancion (lista_id, cancion_id, posicion)
	SELECT $1, c.id, $3 + x.orden FROM unnest($2::text[]::uuid[]) WITH ORDINALITY AS x (id, orden)
	JOIN musica.cancion c ON c.id = x.id ORDER BY x.orden
	ON CONFLICT (tenant_id, lista_id, cancion_id) DO NOTHING`

// Agregar pone canciones al final. Las que ya están no se repiten.
func Agregar(tx sdk.Tx, id string, canciones []string) error {
	if err := bloquear(tx, id); err != nil {
		return err
	}
	ultima, err := sdk.Valor[int](tx, `SELECT coalesce(max(posicion), 0) FROM musica.lista_cancion WHERE lista_id = $1`, id)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(agregar, id, canciones, ultima)
	return err
}

// Ordenar deja la lista exactamente con esas canciones, en ese orden.
func Ordenar(tx sdk.Tx, id string, canciones []string) error {
	if err := bloquear(tx, id); err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`DELETE FROM musica.lista_cancion WHERE lista_id = $1`, id); err != nil {
		return err
	}
	_, err := tx.Ejecutar(agregar, id, canciones, 0)
	return err
}
