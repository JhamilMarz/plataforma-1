// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	reDinero   = regexp.MustCompile(`^\d{1,11}(\.\d{1,2})?$`)
	reCosto    = regexp.MustCompile(`^\d{1,9}(\.\d{1,4})?$`)
	reCantidad = regexp.MustCompile(`^\d{1,9}(\.\d{1,3})?$`)
	reCero     = regexp.MustCompile(`^0*(\.0*)?$`)
	reID       = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reCorreo   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	reEspacios = regexp.MustCompile(`\s+`)
)

// errores junta un mensaje por campo.
type errores map[string]string

func (e errores) si(falla bool, campo, mensaje string) {
	if falla && e[campo] == "" {
		e[campo] = mensaje
	}
}

func (e errores) largo(valor, campo string, max int) {
	e.si(utf8.RuneCountInString(valor) > max, campo, fmt.Sprintf("Usa hasta %d caracteres.", max))
}

func (e errores) dinero(valor, campo string) {
	e.si(!reDinero.MatchString(valor), campo, "Escribe un monto de cero o más, con hasta 2 decimales.")
}

func (e errores) costo(valor, campo string) {
	e.si(!reCosto.MatchString(valor), campo, "Escribe un monto de cero o más, con hasta 4 decimales.")
}

func (e errores) cantidad(valor, campo string) {
	e.si(!reCantidad.MatchString(valor), campo, "Escribe una cantidad de cero o más, con hasta 3 decimales.")
}

func (e errores) cantidadPositiva(valor, campo string) {
	e.cantidad(valor, campo)
	e.si(reCero.MatchString(valor), campo, "La cantidad debe ser mayor que cero.")
}

func (e errores) id(valor, campo, mensaje string) {
	e.si(!reID.MatchString(valor), campo, mensaje)
}

func (e errores) fecha(valor, campo string) {
	f, err := time.Parse(time.DateOnly, valor)
	e.si(err != nil || f.Year() < 2000, campo, "Elige una fecha válida.")
	e.si(err == nil && !FechaDeOperacion(valor), campo, "La fecha no puede ser futura.")
}

// FechaDeOperacion acepta desde el año 2000 hasta mañana, porque en otra zona
// horaria ya puede ser el día siguiente.
func FechaDeOperacion(v string) bool {
	f, err := time.Parse(time.DateOnly, v)
	return err == nil && f.Year() >= 2000 && !f.After(time.Now().UTC().AddDate(0, 0, 1))
}

// FechaValida dice si v es una fecha AAAA-MM-DD.
func FechaValida(v string) bool {
	_, err := time.Parse(time.DateOnly, v)
	return err == nil
}

// limpio quita los espacios sobrantes.
func limpio(s string) string { return reEspacios.ReplaceAllString(strings.TrimSpace(s), " ") }

func siVacio(v, otro string) string {
	if v = strings.TrimSpace(v); v == "" {
		return otro
	}
	return v
}

// EsCero dice si una cantidad ya validada es cero.
func EsCero(v string) bool { return reCero.MatchString(v) }
