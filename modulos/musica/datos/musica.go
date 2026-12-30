// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/musica/dominio"
	"plataforma/sdk"
)

// $1 es siempre quién escucha: sus me gusta, su historial y sus listas.
const (
	leerCanciones = `
		SELECT c.id::text, titulo, artista, album, artista_album, pista, anio, genero, duracion_ms, kbps, tamano,
		  portada::text, c.creado_en, f.creado_en AS favorita, coalesce(r.veces, 0) AS veces, r.ultima
		FROM musica.cancion c
		LEFT JOIN musica.favorita f ON (f.tenant_id, f.cancion_id) = (c.tenant_id, c.id) AND f.usuario_id = $1
		LEFT JOIN musica.reproduccion r ON (r.tenant_id, r.cancion_id) = (c.tenant_id, c.id) AND r.usuario_id = $1`
	leerListas = `
		SELECT id::text, nombre, descripcion, creado_en,
		  ARRAY(SELECT cancion_id::text FROM musica.lista_cancion x WHERE x.lista_id = l.id ORDER BY posicion) AS canciones
		FROM musica.lista l WHERE usuario_id = $1`
)

// Biblioteca devuelve todo el catálogo, lo más nuevo primero, y las listas de
// la persona por nombre.
func Biblioteca(tx sdk.Tx) (b dominio.Biblioteca, err error) {
	if b.Canciones, err = sdk.Filas[dominio.Cancion](tx, leerCanciones+` ORDER BY c.id DESC`, tx.UsuarioID()); err != nil {
		return b, err
	}
	b.Listas, err = sdk.Filas[dominio.Lista](tx, leerListas+` ORDER BY lower(nombre), id`, tx.UsuarioID())
	return b, err
}

// Obtener devuelve una canción.
func Obtener(tx sdk.Tx, id string) (dominio.Cancion, error) {
	return sdk.Fila[dominio.Cancion](tx, leerCanciones+` WHERE c.id = $2`, tx.UsuarioID(), id)
}

// Ejemplo dice qué canción de muestra es. nil es una subida por alguien.
func Ejemplo(tx sdk.Tx, id string) (*int16, error) {
	return sdk.Valor[*int16](tx, `SELECT ejemplo FROM musica.cancion WHERE id = $1`, id)
}

// EjemploDePortada es Ejemplo a partir de la portada.
func EjemploDePortada(tx sdk.Tx, portada string) (*int16, error) {
	return sdk.Valor[*int16](tx, `SELECT ejemplo FROM musica.cancion WHERE portada = $1`, portada)
}

// Nueva es una canción por guardar.
type Nueva struct {
	ID, Huella string
	Tamano     int64
	Audio      dominio.Audio
	Ejemplo    *int16
}

// Insertar agrega una canción al catálogo.
func Insertar(tx sdk.Tx, n Nueva) error {
	// De a una por empresa, para que dos subidas a la vez no pasen el máximo.
	if _, err := tx.Ejecutar(`SELECT pg_advisory_xact_lock(hashtextextended('musica' || sdk.tenant_actual(), 0))`); err != nil {
		return err
	}
	total, err := sdk.Valor[int](tx, `SELECT count(*) FROM musica.cancion`)
	if err != nil {
		return err
	}
	if total >= dominio.MaximoCanciones {
		return sdk.ErrConflicto("La biblioteca llegó a su máximo de canciones. Elimina alguna para subir otra.")
	}
	d := n.Audio.Etiquetas
	_, err = tx.Ejecutar(`
		INSERT INTO musica.cancion (id, titulo, artista, album, artista_album, pista, anio, genero, duracion_ms, kbps, tamano, huella, ejemplo, portada, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::smallint, CASE WHEN $13::smallint IS NOT NULL THEN uuidv7() END, $14)`,
		n.ID, d.Titulo, d.Artista, d.Album, d.ArtistaAlbum, d.Pista, d.Anio, d.Genero, n.Audio.DuracionMs, n.Audio.Kbps, n.Tamano, n.Huella, n.Ejemplo, tx.UsuarioID())
	if sdk.EsDuplicado(err, "cancion_huella") {
		return sdk.ErrConflicto("Esta canción ya está en la biblioteca.")
	}
	return err
}

// Corregir cambia los datos de una canción.
func Corregir(tx sdk.Tx, id string, d dominio.DatosCancion) error {
	return una(tx.Ejecutar(`
		UPDATE musica.cancion SET titulo = $2, artista = $3, album = $4, artista_album = $5, pista = $6, anio = $7, genero = $8
		WHERE id = $1`, id, d.Titulo, d.Artista, d.Album, d.ArtistaAlbum, d.Pista, d.Anio, d.Genero))
}

// CambiarPortada pone otra y devuelve la anterior, si había.
func CambiarPortada(tx sdk.Tx, id, portada string) (anterior *string, err error) {
	return sdk.Valor[*string](tx, `UPDATE musica.cancion SET portada = $2 WHERE id = $1 RETURNING old.portada::text`, id, portada)
}

// Eliminar quita una canción, también de las listas, y devuelve su portada.
func Eliminar(tx sdk.Tx, id string) (portada *string, err error) {
	return sdk.Valor[*string](tx, `DELETE FROM musica.cancion WHERE id = $1 RETURNING portada::text`, id)
}

// Marcar enciende o apaga el me gusta de la persona.
func Marcar(tx sdk.Tx, id string, favorita bool) error {
	if !favorita {
		_, err := tx.Ejecutar(`DELETE FROM musica.favorita WHERE usuario_id = $1 AND cancion_id = $2`, tx.UsuarioID(), id)
		return err
	}
	_, err := tx.Ejecutar(`INSERT INTO musica.favorita (usuario_id, cancion_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tx.UsuarioID(), id)
	return ajena(err, "favorita_tenant_id_cancion_id_fkey")
}

// Escuchada suma una reproducción a la persona.
func Escuchada(tx sdk.Tx, id string) error {
	_, err := tx.Ejecutar(`
		INSERT INTO musica.reproduccion AS r (usuario_id, cancion_id) VALUES ($1, $2)
		ON CONFLICT (tenant_id, usuario_id, cancion_id) DO UPDATE SET veces = r.veces + 1, ultima = now()`, tx.UsuarioID(), id)
	return ajena(err, "reproduccion_tenant_id_cancion_id_fkey")
}

func una(n int64, err error) error {
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

func ajena(err error, restriccion string) error {
	if sdk.EsReferencia(err, restriccion) {
		return sdk.ErrNoEncontrado()
	}
	return err
}
