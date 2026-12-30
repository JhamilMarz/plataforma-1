package dominio

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Tipos de orden.
const (
	Venta  = "venta"
	Compra = "compra"
)

// Estados de una orden. En una venta se entrega y en una compra se recibe.
const (
	Borrador   = "borrador"   // no aparta nada; en una venta sirve de cotización
	Confirmada = "confirmada" // falta entregar o recibir todo
	Parcial    = "parcial"    // se entregó o recibió una parte
	Completa   = "completa"
	Anulada    = "anulada" // lo entregado o recibido volvió
)

// MaximoLineas de una orden.
const MaximoLineas = 200

// OrdenResumen es una venta o compra en una lista.
type OrdenResumen struct {
	ID       string `json:"id"`
	Numero   int    `json:"numero"`
	Estado   string `json:"estado"`
	Contacto string `json:"contacto"`
	Fecha    string `json:"fecha"`
	Total    string `json:"total"`
	Saldo    string `json:"saldo"`
}

// Orden es una venta o compra completa.
type Orden struct {
	ID                string    `json:"id"`
	Numero            int       `json:"numero"`
	Estado            string    `json:"estado"`
	ContactoID        *string   `json:"contacto_id"`
	Contacto          string    `json:"contacto"`
	ContactoDocumento string    `json:"contacto_documento"`
	ContactoTelefono  string    `json:"contacto_telefono"`
	AlmacenID         string    `json:"almacen_id"`
	Almacen           string    `json:"almacen"`
	Fecha             string    `json:"fecha"`
	Nota              string    `json:"nota"`
	Subtotal          string    `json:"subtotal"`
	Descuento         string    `json:"descuento"`
	Total             string    `json:"total"`
	ValorDevuelto     string    `json:"valor_devuelto"`
	Pagado            string    `json:"pagado"`
	Saldo             string    `json:"saldo"` // negativo: hay dinero a favor
	Version           int       `json:"version"`
	HechoPor          string    `json:"hecho_por"`
	CreadoEn          time.Time `json:"creado_en"`
	Lineas            []Linea   `json:"lineas" db:"-"`
	Pagos             []Pago    `json:"pagos" db:"-"`
}

// Linea es un producto de una orden.
type Linea struct {
	ID          string `json:"id"`
	ArticuloID  string `json:"articulo_id"`
	Descripcion string `json:"descripcion"`
	SKU         string `json:"sku"`
	Unidad      string `json:"unidad"`
	Cantidad    string `json:"cantidad"`
	Precio      string `json:"precio"`
	Importe     string `json:"importe"`
	Hecho       string `json:"hecho"`
	Devuelto    string `json:"devuelto"`
	Existencia  string `json:"existencia"` // en el almacén de la orden
}

// Qué hacer al guardar una orden.
const (
	AlBorrador  = "borrador"
	AlConfirmar = "confirmar"
	AlCompletar = "completar" // confirma y entrega o recibe todo
)

// DatosOrden es lo que la persona ingresa.
type DatosOrden struct {
	// Clave la crea la pantalla: enviar dos veces la misma no crea dos órdenes.
	Clave      string `json:"clave"`
	ContactoID string `json:"contacto_id"` // vacío: sin cliente o proveedor
	AlmacenID  string `json:"almacen_id"`  // vacío: el principal
	Fecha      string `json:"fecha"`
	Nota       string `json:"nota"`
	Descuento  string `json:"descuento"`
	Accion     string `json:"accion"`
	// Version es la que la persona estaba viendo, al modificar.
	Version int          `json:"version"`
	Lineas  []DatosLinea `json:"lineas"`
	// Pagos que se hacen al guardar. Lo que falta queda a crédito.
	Pagos []Cobro `json:"pagos"`
}

// DatosLinea es un producto de la orden.
type DatosLinea struct {
	ArticuloID string `json:"articulo_id"`
	Cantidad   string `json:"cantidad"`
	Precio     string `json:"precio"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosOrden) Normalizar() (DatosOrden, map[string]string) {
	d.Nota = strings.TrimSpace(d.Nota)
	d.Descuento = siVacio(d.Descuento, "0")
	e := errores{}
	e.id(d.Clave, "clave", "Vuelve a abrir la pantalla e intenta de nuevo.")
	if d.ContactoID != "" {
		e.id(d.ContactoID, "contacto_id", "Elige a alguien de la lista.")
	}
	if d.AlmacenID != "" {
		e.id(d.AlmacenID, "almacen_id", "Elige un almacén.")
	}
	e.fecha(d.Fecha, "fecha")
	e.largo(d.Nota, "nota", 1000)
	e.dinero(d.Descuento, "descuento")
	e.si(d.Accion != AlBorrador && d.Accion != AlConfirmar && d.Accion != AlCompletar, "accion", "La acción no es válida.")
	e.si(len(d.Lineas) == 0, "lineas", "Agrega al menos un producto.")
	e.si(len(d.Lineas) > MaximoLineas, "lineas", fmt.Sprintf("Usa hasta %d productos por documento.", MaximoLineas))
	vistos := map[string]bool{}
	for i, l := range d.Lineas {
		campo := fmt.Sprintf("lineas.%d", i)
		e.id(l.ArticuloID, campo, "Elige un producto de la lista.")
		e.si(vistos[l.ArticuloID], campo, "Este producto está repetido.")
		vistos[l.ArticuloID] = true
		e.cantidadPositiva(l.Cantidad, campo)
		e.costo(l.Precio, campo)
	}
	e.si(len(d.Pagos) > 0 && d.Accion == AlBorrador, "pagos", "Confirma antes de registrar un pago.")
	e.si(len(d.Pagos) > len(Medios), "pagos", "Son demasiados pagos.")
	for i, p := range d.Pagos {
		e.cobro(p, fmt.Sprintf("pagos.%d", i))
	}
	return d, e
}

// Paso entrega, recibe o devuelve lo de una orden, o cambia su estado.
type Paso struct {
	Version int    `json:"version"`
	Fecha   string `json:"fecha"`
	// Reembolso es el medio con que vuelve el dinero al devolver, anular o
	// cerrar. Vacío lo deja a favor.
	Reembolso string `json:"reembolso"`
	// Lineas vacía es todo lo pendiente.
	Lineas []PasoLinea `json:"lineas"`
}

// PasoLinea es cuánto de una línea.
type PasoLinea struct {
	LineaID  string `json:"linea_id"`
	Cantidad string `json:"cantidad"`
}

// Normalizar quita las líneas en cero y devuelve los errores por campo.
func (d Paso) Normalizar() (Paso, map[string]string) {
	e := errores{}
	e.fecha(d.Fecha, "fecha")
	e.si(d.Reembolso != "" && !slices.Contains(Medios, d.Reembolso), "reembolso", "Elige cómo vuelve el dinero.")
	e.si(len(d.Lineas) > MaximoLineas, "lineas", "Son demasiadas líneas.")
	vistas := map[string]bool{}
	var con []PasoLinea
	for i, l := range d.Lineas {
		campo := fmt.Sprintf("lineas.%d", i)
		e.id(l.LineaID, campo, "La línea no es válida.")
		e.cantidad(l.Cantidad, campo)
		e.si(vistas[l.LineaID], campo, "La línea está repetida.")
		vistas[l.LineaID] = true
		if !reCero.MatchString(l.Cantidad) {
			con = append(con, l)
		}
	}
	e.si(len(d.Lineas) > 0 && len(con) == 0, "lineas", "Escribe la cantidad de al menos un producto.")
	d.Lineas = con
	return d, e
}

// SePuedeModificar dice si todavía se cambian sus productos y precios.
func SePuedeModificar(estado string) bool { return estado == Borrador || estado == Confirmada }

// SePuedeMover dice si falta entregar o recibir.
func SePuedeMover(estado string) bool { return estado == Confirmada || estado == Parcial }

// SePuedeDevolver dice si hay algo entregado o recibido.
func SePuedeDevolver(estado string) bool { return estado == Parcial || estado == Completa }
