// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"image/jpeg"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaximoAudio alcanza para unos 40 minutos a 320 kbps.
	MaximoAudio = 100 << 20
	// MaximoPortada sobra: la pantalla la achica antes de enviarla.
	MaximoPortada = 512 << 10
	// MaximoCanciones y MaximoListas mantienen rápida la biblioteca, que se
	// entrega completa.
	MaximoCanciones = 5000
	MaximoListas    = 200
)

// Cancion es un mp3 del catálogo de la empresa, con lo que cada persona marcó.
type Cancion struct {
	ID           string     `json:"id"`
	Titulo       string     `json:"titulo"`
	Artista      string     `json:"artista"`
	Album        string     `json:"album"`
	ArtistaAlbum string     `json:"artista_album"`
	Pista        int        `json:"pista"`
	Anio         int        `json:"anio"`
	Genero       string     `json:"genero"`
	DuracionMs   int        `json:"duracion_ms"`
	Kbps         int        `json:"kbps"`
	Tamano       int64      `json:"tamano"`
	Portada      *string    `json:"portada" tstype:"string | null,required"`
	CreadoEn     time.Time  `json:"creado_en"`
	Favorita     *time.Time `json:"favorita" tstype:"string | null,required"` // desde cuándo le gusta a la persona
	Veces        int        `json:"veces"`
	Ultima       *time.Time `json:"ultima" tstype:"string | null,required"`
}

// Lista es una selección ordenada, propia de quien la creó.
type Lista struct {
	ID          string    `json:"id"`
	Nombre      string    `json:"nombre"`
	Descripcion string    `json:"descripcion"`
	CreadoEn    time.Time `json:"creado_en"`
	Canciones   []string  `json:"canciones"` // ids, en orden
}

// Biblioteca es todo lo que una persona puede escuchar.
type Biblioteca struct {
	Canciones []Cancion `json:"canciones"`
	Listas    []Lista   `json:"listas"`
}

// DatosCancion es lo que se puede corregir de una canción.
type DatosCancion struct {
	Titulo       string `json:"titulo"`
	Artista      string `json:"artista"`
	Album        string `json:"album"`
	ArtistaAlbum string `json:"artista_album"`
	Pista        int    `json:"pista"`
	Anio         int    `json:"anio"`
	Genero       string `json:"genero"`
}

// DatosLista es lo que la persona escribe de una lista.
type DatosLista struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

// Seleccion son canciones para agregar a una lista, o su nuevo orden.
type Seleccion struct {
	Canciones []string `json:"canciones"`
}

// Marca enciende o apaga el me gusta.
type Marca struct {
	Favorita bool `json:"favorita"`
}

// limpiar quita los espacios repetidos y los caracteres que no se ven.
func limpiar(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	return strings.Join(strings.Fields(s), " ")
}

func largo(s string, max int) bool { return utf8.RuneCountInString(s) > max }

func recortar(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return strings.TrimSpace(string(r[:max]))
	}
	return s
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosCancion) Normalizar() (DatosCancion, map[string]string) {
	errs := map[string]string{}
	for campo, v := range map[string]*string{"titulo": &d.Titulo, "artista": &d.Artista, "album": &d.Album, "artista_album": &d.ArtistaAlbum, "genero": &d.Genero} {
		if *v = limpiar(*v); largo(*v, 200) {
			errs[campo] = "Usa hasta 200 caracteres."
		}
	}
	if d.Titulo == "" {
		errs["titulo"] = "Escribe el título."
	}
	if d.Pista < 0 || d.Pista > 999 {
		errs["pista"] = "Escribe un número de 0 a 999."
	}
	if d.Anio < 0 || d.Anio > 2100 {
		errs["anio"] = "Escribe un año válido."
	}
	return d, errs
}

// Completar arregla lo que dicen las etiquetas de un mp3, que pueden faltar o
// venir mal. Sin título usa el nombre del archivo: "Artista - Título.mp3".
func (d DatosCancion) Completar(archivo string) DatosCancion {
	for _, v := range []*string{&d.Titulo, &d.Artista, &d.Album, &d.ArtistaAlbum, &d.Genero} {
		*v = recortar(limpiar(*v), 200)
	}
	if d.Titulo == "" {
		n := limpiar(archivo)
		if i := strings.LastIndexByte(n, '.'); i > 0 {
			n = n[:i]
		}
		partes := strings.Split(n, " - ")
		if len(partes) > 1 && strings.Trim(partes[0], "0123456789. ") == "" { // "01 - Título"
			partes = partes[1:]
		}
		if len(partes) > 1 && d.Artista == "" {
			d.Artista = recortar(limpiar(partes[0]), 200)
			partes = partes[1:]
		}
		if d.Titulo = recortar(limpiar(strings.Join(partes, " - ")), 200); d.Titulo == "" {
			d.Titulo = "Sin título"
		}
	}
	if d.Pista < 0 || d.Pista > 999 {
		d.Pista = 0
	}
	if d.Anio < 0 || d.Anio > 2100 {
		d.Anio = 0
	}
	return d
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosLista) Normalizar() (DatosLista, map[string]string) {
	d.Nombre, d.Descripcion = limpiar(d.Nombre), limpiar(d.Descripcion)
	errs := map[string]string{}
	if d.Nombre == "" || largo(d.Nombre, 100) {
		errs["nombre"] = "Escribe un nombre de hasta 100 caracteres."
	}
	if largo(d.Descripcion, 300) {
		errs["descripcion"] = "Usa hasta 300 caracteres."
	}
	return d, errs
}

// EsPortada dice si es un JPEG de hasta 1000 píxeles por lado. Solo lee su
// cabecera, para no gastar memoria.
func EsPortada(r io.Reader) bool {
	c, err := jpeg.DecodeConfig(r)
	return err == nil && c.Width > 0 && c.Width <= 1000 && c.Height > 0 && c.Height <= 1000
}
