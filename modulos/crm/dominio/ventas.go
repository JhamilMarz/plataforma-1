package dominio

import (
	"fmt"
	"time"
)

// Oportunidad es una venta, en curso o cerrada.
type Oportunidad struct {
	ID                string     `json:"id"`
	Titulo            string     `json:"titulo"`
	ContactoID        string     `json:"contacto_id"`
	Contacto          string     `json:"contacto"`
	Empresa           string     `json:"empresa"`
	Telefono          string     `json:"telefono"`
	Monto             string     `json:"monto"`
	EtapaID           string     `json:"etapa_id"`
	Etapa             string     `json:"etapa"`
	EtapaDesde        time.Time  `json:"etapa_desde"`
	CierrePrevisto    *string    `json:"cierre_previsto"`
	Responsable       string     `json:"responsable"`
	ResponsableNombre string     `json:"responsable_nombre"`
	Estado            string     `json:"estado"` // abierta, ganada o perdida
	Motivo            string     `json:"motivo"`
	CerradaEl         *string    `json:"cerrada_el"`
	Proxima           *string    `json:"proxima"`      // fecha de su próxima tarea
	EsperaDesde       *time.Time `json:"espera_desde"` // el cliente escribió y falta responderle
	CreadoEn          time.Time  `json:"creado_en"`
}

// Espera anota que el cliente escribió, o que ya se le respondió.
type Espera struct {
	Espera bool `json:"espera"`
}

// DatosOportunidad es lo que se escribe de una venta. El cliente solo se usa al
// crearla. Sin etapa va a la primera, y sin responsable queda a quien la crea.
type DatosOportunidad struct {
	Titulo         string  `json:"titulo"`
	Cliente        Cliente `json:"cliente"`
	Monto          string  `json:"monto"`
	EtapaID        string  `json:"etapa_id"`
	CierrePrevisto string  `json:"cierre_previsto"`
	Responsable    string  `json:"responsable"`
	Espera         bool    `json:"espera"` // al crearla: falta responderle al cliente
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosOportunidad) Normalizar(nueva bool) (DatosOportunidad, Errores) {
	errs := Errores{}
	d.Titulo = texto(errs, "titulo", d.Titulo, 1, 160)
	d.Monto = monto(errs, "monto", d.Monto)
	fecha(errs, "cierre_previsto", d.CierrePrevisto, false)
	if nueva {
		d.Cliente = d.Cliente.normalizar(errs)
	}
	return d, errs
}

// CambioEtapa mueve una venta en el tablero.
type CambioEtapa struct {
	EtapaID string `json:"etapa_id"`
}

// Cierre termina una venta.
type Cierre struct {
	Estado string `json:"estado"` // ganada o perdida
	Motivo string `json:"motivo"`
	Fecha  string `json:"fecha"`
}

// Normalizar limpia los datos y devuelve los errores por campo. ahora es la
// hora del servidor: se acepta el día siguiente porque la persona puede estar
// en una zona horaria adelantada.
func (d Cierre) Normalizar(ahora time.Time) (Cierre, Errores) {
	errs := Errores{}
	uno(errs, "estado", d.Estado, "ganada", "perdida")
	if d.Estado == "perdida" {
		uno(errs, "motivo", d.Motivo, Motivos...)
	} else {
		d.Motivo = ""
	}
	fechaPasada(errs, "fecha", d.Fecha, ahora)
	return d, errs
}

func fechaPasada(errs Errores, campo, v string, ahora time.Time) {
	fecha(errs, campo, v, true)
	if v > ahora.UTC().AddDate(0, 0, 1).Format(time.DateOnly) {
		errs[campo] = "La fecha no puede ser futura."
	}
}

// Columna resume una etapa del tablero, con todas sus ventas y no solo las que
// se muestran.
type Columna struct {
	EtapaID  string `json:"etapa_id"`
	Cantidad int    `json:"cantidad"`
	Monto    string `json:"monto"`
}

// PorColumna es cuántas ventas muestra cada columna. El resto está en la lista.
const PorColumna = 50

// Tablero son las ventas abiertas por etapa.
type Tablero struct {
	Columnas      []Columna     `json:"columnas"`
	Oportunidades []Oportunidad `json:"oportunidades"`
}

// Linea es algo que se cotiza.
type Linea struct {
	Descripcion string `json:"descripcion"`
	Cantidad    string `json:"cantidad"`
	Precio      string `json:"precio"`
}

// MaximoLineas de una cotización.
const MaximoLineas = 100

// Cotizacion es una propuesta de precio dentro de una venta.
type Cotizacion struct {
	ID            string    `json:"id"`
	Numero        int       `json:"numero"`
	OportunidadID string    `json:"oportunidad_id"`
	Oportunidad   string    `json:"oportunidad"`
	Abierta       bool      `json:"abierta"` // si la venta sigue abierta
	Contacto      string    `json:"contacto"`
	Empresa       string    `json:"empresa"`
	Telefono      string    `json:"telefono"`
	Estado        string    `json:"estado"` // borrador, enviada, aceptada o rechazada
	Fecha         string    `json:"fecha"`
	Vence         *string   `json:"vence"`
	Lineas        []Linea   `json:"lineas"`
	Descuento     string    `json:"descuento"` // porcentaje
	Subtotal      string    `json:"subtotal"`
	Total         string    `json:"total"`
	Nota          string    `json:"nota"`
	Vendedor      string    `json:"vendedor"`
	CreadoEn      time.Time `json:"creado_en"`
}

// DatosCotizacion es lo que se escribe de una cotización.
type DatosCotizacion struct {
	Fecha     string  `json:"fecha"`
	Vence     string  `json:"vence"`
	Lineas    []Linea `json:"lineas"`
	Descuento string  `json:"descuento"`
	Nota      string  `json:"nota"`
}

// Normalizar limpia los datos y devuelve los errores por campo. Los de una
// línea van en "lineas", con su número.
func (d DatosCotizacion) Normalizar() (DatosCotizacion, Errores) {
	errs := Errores{}
	fecha(errs, "fecha", d.Fecha, true)
	fecha(errs, "vence", d.Vence, false)
	if d.Vence != "" && d.Vence < d.Fecha {
		errs["vence"] = "Debe vencer después de su fecha."
	}
	d.Nota = texto(errs, "nota", d.Nota, 0, 2000)
	d.Descuento = monto(errs, "descuento", d.Descuento)
	if errs["descuento"] == "" && !hastaCien(d.Descuento) {
		errs["descuento"] = "El descuento va de 0 a 100."
	}
	if len(d.Lineas) == 0 || len(d.Lineas) > MaximoLineas {
		errs["lineas"] = "Agrega entre 1 y 100 líneas."
	}
	lineas := make([]Linea, len(d.Lineas))
	for i, l := range d.Lineas {
		suyos := Errores{}
		l.Descripcion = texto(suyos, "d", l.Descripcion, 1, 300)
		l.Cantidad = monto(suyos, "c", l.Cantidad)
		l.Precio = monto(suyos, "p", l.Precio)
		// Seis cifras de cantidad y nueve de precio no desbordan el total.
		if len(suyos) > 0 || cero(l.Cantidad) || enteros(l.Cantidad) > 6 || enteros(l.Precio) > 9 {
			errs["lineas"] = fmt.Sprintf("Revisa la línea %d: necesita descripción, una cantidad mayor que cero y un precio.", i+1)
			break
		}
		lineas[i] = l
	}
	d.Lineas = lineas
	return d, errs
}

func enteros(v string) int {
	for i, r := range v {
		if r == '.' {
			return i
		}
	}
	return len(v)
}

func cero(v string) bool {
	for _, r := range v {
		if r != '0' && r != '.' {
			return false
		}
	}
	return true
}

func hastaCien(v string) bool {
	var n float64
	_, err := fmt.Sscanf(v, "%g", &n)
	return err == nil && n <= 100
}

// EstadoCotizacion marca qué pasó con una cotización. La fecha es la del cierre
// si se acepta.
type EstadoCotizacion struct {
	Estado string `json:"estado"`
	Fecha  string `json:"fecha"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d EstadoCotizacion) Normalizar(ahora time.Time) (EstadoCotizacion, Errores) {
	errs := Errores{}
	uno(errs, "estado", d.Estado, "enviada", "aceptada", "rechazada")
	fechaPasada(errs, "fecha", d.Fecha, ahora)
	return d, errs
}

// FichaOportunidad es todo lo que se ve de una venta.
type FichaOportunidad struct {
	Oportunidad  Oportunidad   `json:"oportunidad"`
	Cotizaciones []Cotizacion  `json:"cotizaciones"`
	Tareas       []Tarea       `json:"tareas"`
	Historia     []Seguimiento `json:"historia"`
}
