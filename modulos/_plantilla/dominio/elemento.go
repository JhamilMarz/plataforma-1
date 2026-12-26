// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Elemento es la entidad de ejemplo.
type Elemento struct {
	ID       string    `json:"id"`
	Nombre   string    `json:"nombre"`
	CreadoEn time.Time `json:"creado_en"`
}

// DatosElemento es lo que la persona ingresa.
type DatosElemento struct {
	Nombre string `json:"nombre"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosElemento) Normalizar() (DatosElemento, map[string]string) {
	d.Nombre = strings.TrimSpace(d.Nombre)
	errs := map[string]string{}
	if n := utf8.RuneCountInString(d.Nombre); n == 0 || n > 200 {
		errs["nombre"] = "Escribe un nombre de hasta 200 caracteres."
	}
	return d, errs
}
