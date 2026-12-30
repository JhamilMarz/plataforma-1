package dominio

import (
	"strings"
	"time"
)

// Contacto es un cliente, o alguien que puede serlo.
type Contacto struct {
	ID       string    `json:"id"`
	Nombre   string    `json:"nombre"`
	Empresa  string    `json:"empresa"`
	Cargo    string    `json:"cargo"`
	Telefono string    `json:"telefono"`
	Correo   string    `json:"correo"`
	Origen   string    `json:"origen"`
	Notas    string    `json:"notas"`
	CreadoEn time.Time `json:"creado_en"`
}

// DatosContacto es lo que se escribe de un contacto. Solo el nombre es obligatorio.
type DatosContacto struct {
	Nombre   string `json:"nombre"`
	Empresa  string `json:"empresa"`
	Cargo    string `json:"cargo"`
	Telefono string `json:"telefono"`
	Correo   string `json:"correo"`
	Origen   string `json:"origen"`
	Notas    string `json:"notas"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosContacto) Normalizar() (DatosContacto, Errores) {
	errs := Errores{}
	d.Nombre = texto(errs, "nombre", d.Nombre, 1, 120)
	d.Empresa = texto(errs, "empresa", d.Empresa, 0, 120)
	d.Cargo = texto(errs, "cargo", d.Cargo, 0, 80)
	d.Notas = texto(errs, "notas", d.Notas, 0, 2000)
	d.Telefono = strings.Join(strings.Fields(d.Telefono), " ")
	if d.Telefono != "" {
		cifras := 0
		for i, r := range d.Telefono {
			switch {
			case r >= '0' && r <= '9':
				cifras++
			case r == '+' && i == 0, strings.ContainsRune(" -()", r):
			default:
				errs["telefono"] = "Usa solo números. Ejemplo: +591 70000000"
			}
		}
		if cifras < 6 || cifras > 15 {
			errs["telefono"] = "Escribe un teléfono de 6 a 15 números. Ejemplo: +591 70000000"
		}
	}
	d.Correo = strings.ToLower(texto(errs, "correo", d.Correo, 0, 200))
	if d.Correo != "" && !reCorreo.MatchString(d.Correo) {
		errs["correo"] = "Escribe un correo válido, como ana@ejemplo.com."
	}
	if d.Origen != "" {
		uno(errs, "origen", d.Origen, Origenes...)
	}
	return d, errs
}

// Inactivo es un cliente que compraba y dejó de hacerlo.
type Inactivo struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Empresa      string `json:"empresa"`
	Telefono     string `json:"telefono"`
	UltimaCompra string `json:"ultima_compra"`
	Compras      int    `json:"compras"`
	Comprado     string `json:"comprado"`
}

// MaximoImportar es cuántos clientes admite cada envío. La pantalla divide un
// archivo más grande.
const MaximoImportar = 200

// Importacion agrega muchos clientes a la vez.
type Importacion struct {
	Contactos []DatosContacto `json:"contactos"`
}

// ErrorFila dice por qué no se importó una fila, contada desde cero.
type ErrorFila struct {
	Fila    int    `json:"fila"`
	Mensaje string `json:"mensaje"`
}

// Importado es el resultado de una importación.
type Importado struct {
	Creados   int         `json:"creados"`
	Repetidos int         `json:"repetidos"`
	Errores   []ErrorFila `json:"errores"`
}

// Identidad son las claves con que se reconoce a un cliente ya registrado: los
// últimos ocho números de su teléfono, su correo o, si no tiene ninguno de los
// dos, su nombre y su empresa.
func (d DatosContacto) Identidad() []string {
	var claves []string
	cifras := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, d.Telefono)
	if cifras != "" {
		claves = append(claves, cifras[max(0, len(cifras)-8):])
	}
	if d.Correo != "" {
		claves = append(claves, d.Correo)
	}
	if len(claves) == 0 {
		claves = append(claves, strings.ToLower(d.Nombre+"|"+d.Empresa))
	}
	return claves
}

// Cliente elige un contacto existente, o crea uno nuevo en el mismo paso.
type Cliente struct {
	ContactoID string         `json:"contacto_id"`
	Nuevo      *DatosContacto `json:"nuevo"`
}

func (c Cliente) normalizar(errs Errores) Cliente {
	if c.Nuevo == nil {
		if c.ContactoID == "" {
			errs["contacto_id"] = "Elige un cliente o agrega uno nuevo."
		}
		return c
	}
	n, suyos := c.Nuevo.Normalizar()
	for campo, mensaje := range suyos {
		errs["nuevo_"+campo] = mensaje
	}
	return Cliente{Nuevo: &n}
}

// Seguimiento es una entrada de la historia de un cliente.
type Seguimiento struct {
	ID            string    `json:"id"`
	Tipo          string    `json:"tipo"`
	Texto         string    `json:"texto"`
	Autor         string    `json:"autor"`
	Propia        bool      `json:"propia"` // la escribió quien la mira, y puede eliminarla
	CreadoEn      time.Time `json:"creado_en"`
	OportunidadID *string   `json:"oportunidad_id"`
	Oportunidad   *string   `json:"oportunidad"`
	CasoID        *string   `json:"caso_id"`
	Caso          *string   `json:"caso"`
}

// Vinculo dice de qué trata una tarea o un seguimiento: una venta, un caso o
// solo un cliente.
type Vinculo struct {
	ContactoID    string `json:"contacto_id"`
	OportunidadID string `json:"oportunidad_id"`
	CasoID        string `json:"caso_id"`
}

// DatosSeguimiento es una nota escrita a mano.
type DatosSeguimiento struct {
	Tipo    string  `json:"tipo"`
	Texto   string  `json:"texto"`
	Vinculo Vinculo `json:"vinculo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosSeguimiento) Normalizar() (DatosSeguimiento, Errores) {
	errs := Errores{}
	d.Texto = texto(errs, "texto", d.Texto, 1, 4000)
	uno(errs, "tipo", d.Tipo, "nota", "llamada", "mensaje", "reunion")
	return d, errs
}

// FichaContacto es todo lo que se ve de un cliente.
type FichaContacto struct {
	Contacto      Contacto      `json:"contacto"`
	Oportunidades []Oportunidad `json:"oportunidades"`
	Casos         []Caso        `json:"casos"`
	Tareas        []Tarea       `json:"tareas"`
	Historia      []Seguimiento `json:"historia"`
}
