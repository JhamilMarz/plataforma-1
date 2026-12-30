package dominio

import (
	"slices"
	"time"
)

// Movimiento es un cambio de existencias.
type Movimiento struct {
	ID         string    `json:"id"`
	Fecha      string    `json:"fecha"`
	Tipo       string    `json:"tipo"`
	ArticuloID string    `json:"articulo_id"`
	Articulo   string    `json:"articulo"`
	Unidad     string    `json:"unidad"`
	Almacen    string    `json:"almacen"`
	Cantidad   string    `json:"cantidad"` // negativa si sale
	Saldo      string    `json:"saldo"`
	OrdenID    *string   `json:"orden_id"`
	Numero     *int      `json:"numero"`
	Motivo     string    `json:"motivo"`
	Nota       string    `json:"nota"`
	HechoPor   string    `json:"hecho_por"`
	CreadoEn   time.Time `json:"creado_en"`
}

// Motivos de un ajuste.
var Motivos = []string{"conteo", "danado", "perdido", "vencido", "uso_interno", "otro"}

// Ajuste corrige lo que hay en un almacén. Se escribe lo contado, no la
// diferencia. Esperada es lo que la persona veía: si ya cambió, no se aplica.
type Ajuste struct {
	AlmacenID string `json:"almacen_id"`
	Cantidad  string `json:"cantidad"`
	Esperada  string `json:"esperada"`
	Motivo    string `json:"motivo"`
	Nota      string `json:"nota"`
	Fecha     string `json:"fecha"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Ajuste) Normalizar() (Ajuste, map[string]string) {
	d.Nota = limpio(d.Nota)
	e := errores{}
	e.id(d.AlmacenID, "almacen_id", "Elige un almacén.")
	e.cantidad(d.Cantidad, "cantidad")
	e.cantidad(d.Esperada, "esperada")
	e.si(!slices.Contains(Motivos, d.Motivo), "motivo", "Elige un motivo.")
	e.largo(d.Nota, "nota", 300)
	e.fecha(d.Fecha, "fecha")
	return d, e
}

// Traslado mueve un producto entre dos almacenes. Esperada es lo que había en
// el origen: así un envío repetido no traslada dos veces.
type Traslado struct {
	Desde    string `json:"desde"`
	Hacia    string `json:"hacia"`
	Cantidad string `json:"cantidad"`
	Esperada string `json:"esperada"`
	Nota     string `json:"nota"`
	Fecha    string `json:"fecha"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Traslado) Normalizar() (Traslado, map[string]string) {
	d.Nota = limpio(d.Nota)
	e := errores{}
	e.id(d.Desde, "desde", "Elige de dónde sale.")
	e.id(d.Hacia, "hacia", "Elige a dónde va.")
	e.si(d.Desde == d.Hacia, "hacia", "Elige un almacén distinto.")
	e.cantidadPositiva(d.Cantidad, "cantidad")
	e.cantidad(d.Esperada, "esperada")
	e.largo(d.Nota, "nota", 300)
	e.fecha(d.Fecha, "fecha")
	return d, e
}
