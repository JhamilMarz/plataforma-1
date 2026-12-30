package dominio

import (
	"slices"
	"strings"
	"time"
)

// Medios de pago que se eligen. Solo se anota cuál fue: el módulo no cobra.
var Medios = []string{Efectivo, "qr", "transferencia", "tarjeta"}

const (
	// Efectivo es el único medio que cambia lo que debe haber en la caja.
	Efectivo = "efectivo"
	// ASaldo pasa lo que estaba a favor en una orden a otra del mismo cliente.
	ASaldo = "saldo"
)

// Pago es dinero que entró o salió por una venta o compra.
type Pago struct {
	ID string `json:"id"`
	// Importe es positivo si paga la orden y negativo si es un reembolso.
	Importe   string    `json:"importe"`
	Medio     string    `json:"medio"`
	Fecha     string    `json:"fecha"`
	Corregido bool      `json:"corregido"` // se anuló con otro contrario
	Corrige   bool      `json:"corrige"`   // es el que anula a otro
	HechoPor  string    `json:"hecho_por"`
	CreadoEn  time.Time `json:"creado_en"`
}

// Cobro es un pago al guardar una orden. Importe vacío es todo lo que falta.
type Cobro struct {
	Medio   string `json:"medio"`
	Importe string `json:"importe"`
}

func (e errores) cobro(c Cobro, campo string) {
	e.si(!slices.Contains(Medios, c.Medio), campo, "Elige cómo se pagó.")
	if c.Importe != "" {
		e.dinero(c.Importe, campo)
		e.si(reCero.MatchString(c.Importe), campo, "El monto debe ser mayor que cero.")
	}
}

// DatosPago registra un pago de una orden, o un abono de un cliente que se
// reparte entre lo que debe, empezando por lo más antiguo.
type DatosPago struct {
	Clave   string `json:"clave"`
	Medio   string `json:"medio"`
	Importe string `json:"importe"` // vacío: todo lo que falta
	Fecha   string `json:"fecha"`
}

// Normalizar devuelve los errores por campo.
func (d DatosPago) Normalizar() (DatosPago, map[string]string) {
	e := errores{}
	e.id(d.Clave, "clave", "Vuelve a abrir la pantalla e intenta de nuevo.")
	e.fecha(d.Fecha, "fecha")
	e.cobro(Cobro{Medio: Efectivo, Importe: d.Importe}, "importe")
	e.si(!slices.Contains(Medios, d.Medio), "medio", "Elige cómo se pagó.")
	return d, e
}

// DatosSaldo es una deuda que ya existía antes de usar el sistema.
type DatosSaldo struct {
	Clave   string `json:"clave"`
	Importe string `json:"importe"`
	Fecha   string `json:"fecha"`
}

// Normalizar devuelve los errores por campo.
func (d DatosSaldo) Normalizar() (DatosSaldo, map[string]string) {
	e := errores{}
	e.id(d.Clave, "clave", "Vuelve a abrir la pantalla e intenta de nuevo.")
	e.fecha(d.Fecha, "fecha")
	e.dinero(d.Importe, "importe")
	e.si(reCero.MatchString(d.Importe), "importe", "El monto debe ser mayor que cero.")
	return d, e
}

// MedioTotal es un monto por medio de pago, o por motivo.
type MedioTotal struct {
	Nombre  string `json:"nombre"`
	Importe string `json:"importe"`
}

// Turno de caja de una persona. Los montos son null mientras está abierto si
// quien lo mira no tiene permiso de reportes: primero cuenta y después compara.
type Turno struct {
	ID         string     `json:"id"`
	HechoPor   string     `json:"hecho_por"`
	AbiertoEn  time.Time  `json:"abierto_en"`
	CerradoEn  *time.Time `json:"cerrado_en"`
	Inicial    string     `json:"inicial"`
	Esperado   *string    `json:"esperado"`
	Contado    *string    `json:"contado"`
	Diferencia *string    `json:"diferencia"`
	Nota       string     `json:"nota"`
}

// FichaTurno es un turno con su detalle.
type FichaTurno struct {
	Turno       Turno            `json:"turno"`
	Medios      []MedioTotal     `json:"medios"`
	Movimientos []MovimientoCaja `json:"movimientos"`
}

// MovimientoCaja es un ingreso o retiro de efectivo que no es de una orden.
type MovimientoCaja struct {
	ID       string    `json:"id"`
	Importe  string    `json:"importe"`
	Motivo   string    `json:"motivo"`
	CreadoEn time.Time `json:"creado_en"`
}

// MiCaja es la caja de quien pregunta. Turno es null si no la abrió.
type MiCaja struct {
	Abierta *FichaTurno `json:"abierta"`
	// Sugerido es lo que quedó al cerrar la última vez.
	Sugerido string `json:"sugerido"`
}

// AbrirCaja empieza un turno con el efectivo para dar cambio.
type AbrirCaja struct {
	Inicial string `json:"inicial"`
}

// Normalizar devuelve los errores por campo.
func (d AbrirCaja) Normalizar() (AbrirCaja, map[string]string) {
	d.Inicial = siVacio(d.Inicial, "0")
	e := errores{}
	e.dinero(d.Inicial, "inicial")
	return d, e
}

// CerrarCaja termina el turno con lo que la persona contó.
type CerrarCaja struct {
	Contado string `json:"contado"`
	Nota    string `json:"nota"`
}

// Normalizar devuelve los errores por campo.
func (d CerrarCaja) Normalizar() (CerrarCaja, map[string]string) {
	d.Nota = strings.TrimSpace(d.Nota)
	e := errores{}
	e.dinero(d.Contado, "contado")
	e.largo(d.Nota, "nota", 500)
	return d, e
}

// DatosMovimientoCaja mete o saca efectivo: gastos, retiros, cambio.
type DatosMovimientoCaja struct {
	Clave   string `json:"clave"`
	Sale    bool   `json:"sale"`
	Importe string `json:"importe"`
	Motivo  string `json:"motivo"`
	Fecha   string `json:"fecha"`
}

// Normalizar devuelve los errores por campo.
func (d DatosMovimientoCaja) Normalizar() (DatosMovimientoCaja, map[string]string) {
	d.Motivo = limpio(d.Motivo)
	e := errores{}
	e.id(d.Clave, "clave", "Vuelve a abrir la pantalla e intenta de nuevo.")
	e.fecha(d.Fecha, "fecha")
	e.dinero(d.Importe, "importe")
	e.si(reCero.MatchString(d.Importe), "importe", "El monto debe ser mayor que cero.")
	e.si(d.Motivo == "", "motivo", "Escribe para qué es.")
	e.largo(d.Motivo, "motivo", 120)
	return d, e
}
