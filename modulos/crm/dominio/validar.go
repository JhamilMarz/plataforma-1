// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Errores es un mensaje por campo.
type Errores = map[string]string

var (
	reMonto  = regexp.MustCompile(`^\d{1,10}(\.\d{1,2})?$`)
	reCorreo = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	reCodigo = regexp.MustCompile(`^\+[1-9]\d{0,3}$`)
	reHora   = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

// texto recorta los espacios y exige el largo. Con min 0 es opcional.
func texto(errs Errores, campo, v string, min, max int) string {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	if n > max {
		errs[campo] = fmt.Sprintf("Usa hasta %d caracteres.", max)
	} else if n < min {
		errs[campo] = "Completa este dato."
	}
	return v
}

// monto acepta "12.50" y "12,50". Vacío es cero.
func monto(errs Errores, campo, v string) string {
	v = strings.Replace(strings.TrimSpace(v), ",", ".", 1)
	if v == "" {
		return "0"
	}
	if !reMonto.MatchString(v) {
		errs[campo] = "Escribe un número de cero o más, sin separar los miles. Ejemplo: 1250.50"
	}
	return v
}

// EsFecha dice si v tiene la forma AAAA-MM-DD y existe.
func EsFecha(v string) bool {
	t, err := time.Parse(time.DateOnly, v)
	return err == nil && t.Year() >= 2000 && t.Year() < 2100
}

func fecha(errs Errores, campo, v string, obligatoria bool) {
	if (v != "" || obligatoria) && !EsFecha(v) {
		errs[campo] = "Elige una fecha."
	}
}

func uno(errs Errores, campo, v string, opciones ...string) {
	for _, o := range opciones {
		if v == o {
			return
		}
	}
	errs[campo] = "Elige una opción de la lista."
}
