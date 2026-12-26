// Package dominio contiene las reglas de negocio, sin HTTP ni SQL.
package dominio

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Producto es un artículo del catálogo.
type Producto struct {
	ID       string    `json:"id"`
	SKU      string    `json:"sku"`
	Nombre   string    `json:"nombre"`
	Precio   string    `json:"precio"`
	CreadoEn time.Time `json:"creado_en"`
}

// DatosProducto es lo que la persona ingresa al crear o modificar.
type DatosProducto struct {
	SKU    string `json:"sku"`
	Nombre string `json:"nombre"`
	Precio string `json:"precio"`
}

var rePrecio = regexp.MustCompile(`^\d{1,10}(\.\d{1,2})?$`)

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosProducto) Normalizar() (DatosProducto, map[string]string) {
	d.SKU = strings.ToUpper(strings.TrimSpace(d.SKU))
	d.Nombre = strings.TrimSpace(d.Nombre)
	d.Precio = strings.TrimSpace(d.Precio)

	errs := map[string]string{}
	if n := utf8.RuneCountInString(d.SKU); n == 0 || n > 40 {
		errs["sku"] = "Escribe un SKU de hasta 40 caracteres."
	}
	if n := utf8.RuneCountInString(d.Nombre); n == 0 || n > 200 {
		errs["nombre"] = "Escribe un nombre de hasta 200 caracteres."
	}
	if !rePrecio.MatchString(d.Precio) {
		errs["precio"] = "Escribe un precio de cero o más, con hasta 2 decimales. Ejemplo: 12.50"
	}
	return d, errs
}
