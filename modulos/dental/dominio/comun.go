// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// errores junta los mensajes por campo.
type errores map[string]string

// texto limpia un campo y comprueba su largo. Con min 0 puede faltar.
func (e errores) texto(campo string, v *string, min, max int) {
	*v = strings.TrimSpace(*v)
	switch n := utf8.RuneCountInString(*v); {
	case n < min:
		e[campo] = "Completa este dato."
	case n > max:
		e[campo] = fmt.Sprintf("Usa hasta %d caracteres.", max)
	}
}

func (e errores) uno(campo, v string, opciones ...string) {
	if !slices.Contains(opciones, v) {
		e[campo] = "Elige una opción."
	}
}

var reMonto = regexp.MustCompile(`^\d{1,9}(\.\d{1,2})?$`)

func (e errores) monto(campo string, v *string) {
	*v = strings.TrimSpace(*v)
	if !reMonto.MatchString(*v) {
		e[campo] = "Escribe un monto con hasta 2 decimales. Ejemplo: 150.50"
	}
}

func (e errores) montoPositivo(campo string, v *string) {
	e.monto(campo, v)
	if e[campo] == "" && strings.Trim(*v, "0.") == "" {
		e[campo] = "El monto debe ser mayor que cero."
	}
}

var rePorcentaje = regexp.MustCompile(`^(100(\.0{1,2})?|\d{1,2}(\.\d{1,2})?)$`)

func (e errores) porcentaje(campo string, v *string) {
	if *v = strings.TrimSpace(*v); *v == "" {
		*v = "0"
	}
	if !rePorcentaje.MatchString(*v) {
		e[campo] = "Escribe un porcentaje de 0 a 100."
	}
}

// EsFecha dice si v es una fecha real, como 2026-12-30.
func EsFecha(v string) bool {
	t, err := time.Parse(time.DateOnly, v)
	return err == nil && t.Year() >= 1900 && t.Year() <= 2200
}

func (e errores) fecha(campo, v string, obligatoria bool) {
	if (v != "" || obligatoria) && !EsFecha(v) {
		e[campo] = "Elige una fecha válida."
	}
}
