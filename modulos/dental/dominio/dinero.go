package dominio

import (
	"fmt"
	"slices"
	"time"
)

// MaximoLineas de un presupuesto o de una atención.
const MaximoLineas = 100

// MaximoCuotas mensuales de un presupuesto.
const MaximoCuotas = 60

// Linea es un tratamiento de un presupuesto. Importe es el precio con el
// descuento ya aplicado.
type Linea struct {
	ID             string `json:"id"`
	PresupuestoID  string `json:"presupuesto_id"`
	TratamientoID  string `json:"tratamiento_id"`
	Nombre         string `json:"nombre"`
	Pieza          *int   `json:"pieza"`
	Caras          string `json:"caras"`
	Precio         string `json:"precio"`
	Importe        string `json:"importe"`
	HechaEn        string `json:"hecha_en"`
	EspecialistaID string `json:"especialista_id"`
}

// DatosLinea es lo que se ingresa. Pieza es nil si es toda la boca.
type DatosLinea struct {
	TratamientoID string `json:"tratamiento_id"`
	Pieza         *int   `json:"pieza"`
	Caras         string `json:"caras"`
	Precio        string `json:"precio"`
}

func normalizarLineas(e errores, campo string, ls []DatosLinea) []DatosLinea {
	if len(ls) > MaximoLineas {
		e[campo] = fmt.Sprintf("Usa hasta %d tratamientos.", MaximoLineas)
		return ls
	}
	r := make([]DatosLinea, 0, len(ls))
	for i, l := range ls {
		var ok bool
		propios := errores{}
		propios.monto("precio", &l.Precio)
		if l.Caras, ok = ordenarCaras(l.Caras); !ok || l.Caras != "" && l.Pieza == nil {
			propios["caras"] = "Revisa las caras."
		}
		if l.Pieza != nil && !EsPieza(*l.Pieza) {
			propios["pieza"] = "Esa pieza no existe."
		}
		for _, m := range propios {
			e[campo] = fmt.Sprintf("Tratamiento %d: %s", i+1, m)
		}
		r = append(r, l)
	}
	return r
}

// Describir escribe una línea en palabras: «Resina, pieza 16 (OM)».
func (l Linea) Describir() string {
	r := l.Nombre
	if l.Pieza != nil {
		r += fmt.Sprintf(", pieza %d", *l.Pieza)
	}
	if l.Caras != "" {
		r += " (" + l.Caras + ")"
	}
	return r
}

// Presupuesto o plan de tratamiento de un paciente.
type Presupuesto struct {
	ID             string `json:"id"`
	Numero         int    `json:"numero"`
	PacienteID     string `json:"paciente_id"`
	Paciente       string `json:"paciente"`
	Telefono       string `json:"telefono"`
	EspecialistaID string `json:"especialista_id"`
	Fecha          string `json:"fecha"`
	Estado         string `json:"estado"`
	Descuento      string `json:"descuento"`
	Notas          string `json:"notas"`
	Directo        bool   `json:"directo"`
	// Con Cuotas se paga Inicial al aprobar y una Cuota por mes desde PrimeraCuota.
	Cuotas       int    `json:"cuotas"`
	Inicial      string `json:"inicial"`
	PrimeraCuota string `json:"primera_cuota"`
	Cuota        string `json:"cuota"`
	Vencidas     int    `json:"vencidas"` // cuántas ya corresponde pagar
	Subtotal     string `json:"subtotal"`
	Total        string `json:"total"`
	Lineas       int    `json:"lineas"`
	Hechas       int    `json:"hechas"`
}

// PresupuestoCompleto agrega sus tratamientos.
type PresupuestoCompleto struct {
	Presupuesto Presupuesto `json:"presupuesto"`
	Lineas      []Linea     `json:"lineas"`
}

// Pasos que puede dar un presupuesto. Volver a borrador exige que no se haya
// hecho nada, y cerrarlo, que se haya hecho algo.
var pasosPresupuesto = map[string][]string{
	"borrador":  {"aprobado", "rechazado"},
	"rechazado": {"borrador"},
	"aprobado":  {"borrador", "cerrado"},
	"cerrado":   {"aprobado"},
}

// CambiarPresupuesto devuelve por qué no se puede, o vacío.
func CambiarPresupuesto(p Presupuesto, a string) string {
	switch {
	case !slices.Contains(pasosPresupuesto[p.Estado], a) || p.Directo:
		return "Este presupuesto no puede cambiar a ese estado."
	case a == "borrador" && p.Hechas > 0:
		return "Ya se hizo parte de este presupuesto. Puedes cerrarlo."
	case a == "cerrado" && p.Hechas == 0:
		return "Todavía no se hizo nada. Puedes volverlo a borrador."
	}
	return ""
}

// DatosPresupuesto es lo que se ingresa al crear o modificar.
type DatosPresupuesto struct {
	PacienteID     string       `json:"paciente_id"`
	EspecialistaID string       `json:"especialista_id"`
	Descuento      string       `json:"descuento"`
	Notas          string       `json:"notas"`
	Lineas         []DatosLinea `json:"lineas"`
	Cuotas         int          `json:"cuotas"` // 0: paga según se atiende
	Inicial        string       `json:"inicial"`
	PrimeraCuota   string       `json:"primera_cuota"`
	Aprobar        bool         `json:"aprobar"` // el paciente ya aceptó
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosPresupuesto) Normalizar() (DatosPresupuesto, map[string]string) {
	e := errores{}
	e.porcentaje("descuento", &d.Descuento)
	e.texto("notas", &d.Notas, 0, 1000)
	d.Lineas = normalizarLineas(e, "lineas", d.Lineas)
	if len(d.Lineas) == 0 {
		e["lineas"] = "Agrega al menos un tratamiento."
	}
	if d.Inicial == "" || d.Cuotas == 0 {
		d.Inicial = "0"
	}
	if d.Cuotas == 0 {
		d.PrimeraCuota = ""
		return d, e
	}
	if d.Cuotas < 0 || d.Cuotas > MaximoCuotas {
		e["cuotas"] = fmt.Sprintf("Usa hasta %d cuotas.", MaximoCuotas)
	}
	e.monto("inicial", &d.Inicial)
	e.fecha("primera_cuota", d.PrimeraCuota, true)
	return d, e
}

// Estado que se pide para una cita o un presupuesto.
type Estado struct {
	Estado string `json:"estado"`
}

// Movimiento es dinero que entra (pago, ingreso) o sale (gasto, devolucion).
// El de un paciente también es su recibo.
type Movimiento struct {
	ID              string     `json:"id"`
	Numero          int        `json:"numero"`
	Tipo            string     `json:"tipo"`
	Metodo          string     `json:"metodo"`
	Monto           string     `json:"monto"`
	Fecha           string     `json:"fecha"`
	PacienteID      string     `json:"paciente_id"`
	Paciente        string     `json:"paciente"`
	CajaID          string     `json:"caja_id"`
	Categoria       string     `json:"categoria"`
	Concepto        string     `json:"concepto"`
	Autor           string     `json:"autor"`
	AnuladoEn       *time.Time `json:"anulado_en"`
	MotivoAnulacion string     `json:"motivo_anulacion"`
	CreadoEn        time.Time  `json:"creado_en"`
}

// CategoriasGasto agrupan los gastos en los reportes.
var CategoriasGasto = []string{"Alquiler", "Equipos", "Impuestos", "Insumos", "Laboratorio", "Publicidad", "Servicios", "Sueldos y honorarios", "Otros"}

// DatosMovimiento es lo que se ingresa.
type DatosMovimiento struct {
	Tipo       string `json:"tipo"`
	Metodo     string `json:"metodo"`
	Monto      string `json:"monto"`
	PacienteID string `json:"paciente_id"`
	Categoria  string `json:"categoria"`
	Concepto   string `json:"concepto"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosMovimiento) Normalizar() (DatosMovimiento, map[string]string) {
	e := errores{}
	e.uno("tipo", d.Tipo, "pago", "devolucion", "ingreso", "gasto")
	e.uno("metodo", d.Metodo, "efectivo", "qr", "transferencia", "tarjeta")
	e.montoPositivo("monto", &d.Monto)
	dePaciente := d.Tipo == "pago" || d.Tipo == "devolucion"
	if dePaciente != (d.PacienteID != "") {
		e["paciente_id"] = "Elige el paciente."
	}
	min := 1
	if dePaciente {
		min = 0
	}
	e.texto("concepto", &d.Concepto, min, 200)
	if d.Tipo == "gasto" {
		e.uno("categoria", d.Categoria, CategoriasGasto...)
	} else {
		d.Categoria = ""
	}
	return d, e
}

// Cuenta de un paciente. Exigible es lo que ya corresponde pagar: lo realizado, o
// las cuotas vencidas. Saldo es Exigible menos Pagado.
type Cuenta struct {
	Aprobado     string        `json:"aprobado"`
	Realizado    string        `json:"realizado"`
	Exigible     string        `json:"exigible"`
	Pagado       string        `json:"pagado"`
	Saldo        string        `json:"saldo"`
	PorHacer     string        `json:"por_hacer"`
	Presupuestos []Presupuesto `json:"presupuestos"`
	Movimientos  []Movimiento  `json:"movimientos"`
}

// Caja es el turno de una persona que cobra. Los montos suman lo registrado:
// Esperado es el efectivo que debe haber.
type Caja struct {
	ID          string     `json:"id"`
	Responsable string     `json:"responsable"`
	Inicial     string     `json:"inicial"`
	AbiertaEn   time.Time  `json:"abierta_en"`
	CerradaEn   *time.Time `json:"cerrada_en"`
	Entradas    string     `json:"entradas"` // en efectivo
	Salidas     string     `json:"salidas"`  // en efectivo
	Otros       string     `json:"otros"`    // neto por QR, transferencia y tarjeta
	Esperado    string     `json:"esperado"`
	Contado     string     `json:"contado"`
	Diferencia  string     `json:"diferencia"`
	Nota        string     `json:"nota"`
}

// MiCaja es la caja abierta de quien pregunta, o nil.
type MiCaja struct {
	Caja        *Caja        `json:"caja"`
	Movimientos []Movimiento `json:"movimientos"`
}

// DatosApertura abre una caja.
type DatosApertura struct {
	Inicial string `json:"inicial"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosApertura) Normalizar() (DatosApertura, map[string]string) {
	e := errores{}
	e.monto("inicial", &d.Inicial)
	return d, e
}

// DatosCierre cierra una caja con el efectivo contado.
type DatosCierre struct {
	Contado string `json:"contado"`
	Nota    string `json:"nota"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosCierre) Normalizar() (DatosCierre, map[string]string) {
	e := errores{}
	e.monto("contado", &d.Contado)
	e.texto("nota", &d.Nota, 0, 300)
	return d, e
}

// Meses son los ingresos y gastos de los últimos seis meses, el actual al
// final. Los montos son texto con dos decimales.
type Meses struct {
	Mes      []string `json:"mes"` // AAAA-MM
	Ingresos []string `json:"ingresos"`
	Gastos   []string `json:"gastos"`
}

// Reporte de un periodo.
type Reporte struct {
	Ingresos      string            `json:"ingresos"`
	Gastos        string            `json:"gastos"`
	Resultado     string            `json:"resultado"`
	Produccion    string            `json:"produccion"`
	Citas         int               `json:"citas"`
	Atendidas     int               `json:"atendidas"`
	Faltas        int               `json:"faltas"`
	Canceladas    int               `json:"canceladas"`
	Nuevos        int               `json:"nuevos"`
	Presupuestado string            `json:"presupuestado"`
	Aceptado      string            `json:"aceptado"`
	Meses         Meses             `json:"meses"`
	Metodos       []Monto           `json:"metodos"`
	Categorias    []Monto           `json:"categorias"`
	Tratamientos  []Monto           `json:"tratamientos"`
	Especialistas []PorEspecialista `json:"especialistas"`
}

// Monto es una parte de un total.
type Monto struct {
	Nombre   string `json:"nombre"`
	Cantidad int    `json:"cantidad"`
	Monto    string `json:"monto"`
}

// PorEspecialista es lo que hizo cada uno en el periodo.
type PorEspecialista struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Citas      int    `json:"citas"`
	Realizados int    `json:"realizados"`
	Produccion string `json:"produccion"`
	Comision   string `json:"comision"`
	Pago       string `json:"pago"`
}
