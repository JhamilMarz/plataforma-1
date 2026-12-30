package dominio

import (
	"slices"
	"strings"
	"time"
)

// Marca es algo que se anota en el odontograma.
type Marca struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	// Pendiente: es un problema por atender. Si no, algo ya hecho o existente.
	Pendiente bool `json:"pendiente"`
	// PorCara: va en una cara de la pieza. Si no, en la pieza entera.
	PorCara bool `json:"por_cara"`
}

// Marcas del odontograma, en el orden en que se muestran.
var Marcas = []Marca{
	{"caries", "Caries", true, true},
	{"fractura", "Fractura", true, false},
	{"conducto", "Necesita conducto", true, false},
	{"extraccion", "Por extraer", true, false},
	{"obturacion", "Obturación", false, true},
	{"sellante", "Sellante", false, true},
	{"corona", "Corona", false, false},
	{"endodoncia", "Conducto hecho", false, false},
	{"implante", "Implante", false, false},
	{"ausente", "Ausente", false, false},
}

// BuscarMarca devuelve la marca con ese id, si existe.
func BuscarMarca(id string) (Marca, bool) {
	i := slices.IndexFunc(Marcas, func(m Marca) bool { return m.ID == id })
	if i < 0 {
		return Marca{}, false
	}
	return Marcas[i], true
}

// Caras de una pieza: vestibular, lingual o palatina, mesial, distal y oclusal
// o incisal.
const Caras = "VLMDO"

// EsPieza reconoce la numeración FDI: 11 a 48 los permanentes y 51 a 85 los de
// leche.
func EsPieza(n int) bool {
	cuadrante, diente := n/10, n%10
	return cuadrante >= 1 && cuadrante <= 4 && diente >= 1 && diente <= 8 ||
		cuadrante >= 5 && cuadrante <= 8 && diente >= 1 && diente <= 5
}

// ordenarCaras deja cada cara una vez y en el orden de Caras. ok es false si
// alguna no existe.
func ordenarCaras(v string) (r string, ok bool) {
	for _, c := range Caras {
		if strings.ContainsRune(v, c) {
			r += string(c)
		}
	}
	return r, strings.Trim(v, Caras) == ""
}

// Hallazgo es una marca vigente del odontograma.
type Hallazgo struct {
	ID       string    `json:"id"`
	Pieza    int       `json:"pieza"`
	Cara     string    `json:"cara"`
	Marca    string    `json:"marca"`
	CreadoEn time.Time `json:"creado_en"`
}

// DatosHallazgo es lo que se marca.
type DatosHallazgo struct {
	Pieza int    `json:"pieza"`
	Cara  string `json:"cara"`
	Marca string `json:"marca"`
}

// Normalizar devuelve los errores por campo.
func (d DatosHallazgo) Normalizar() (DatosHallazgo, map[string]string) {
	e := errores{}
	if !EsPieza(d.Pieza) {
		e["pieza"] = "Esa pieza no existe."
	}
	m, ok := BuscarMarca(d.Marca)
	switch {
	case !ok:
		e["marca"] = "Elige una marca."
	case m.PorCara && (len(d.Cara) != 1 || !strings.Contains(Caras, d.Cara)):
		e["cara"] = "Elige una cara de la pieza."
	case !m.PorCara:
		d.Cara = ""
	}
	return d, e
}

// Evolucion es una atención en la historia clínica.
type Evolucion struct {
	ID              string     `json:"id"`
	EspecialistaID  string     `json:"especialista_id"`
	Fecha           string     `json:"fecha"`
	Nota            string     `json:"nota"`
	Indicaciones    string     `json:"indicaciones"`
	Hecho           []string   `json:"hecho"`
	AnuladaEn       *time.Time `json:"anulada_en"`
	MotivoAnulacion string     `json:"motivo_anulacion"`
	CreadoEn        time.Time  `json:"creado_en"`
}

// Clinica es todo lo que se ve al atender.
type Clinica struct {
	Antecedentes Antecedentes `json:"antecedentes"`
	Hallazgos    []Hallazgo   `json:"hallazgos"`
	Evoluciones  []Evolucion  `json:"evoluciones"`
	// Pendientes son las líneas aprobadas que faltan hacer.
	Pendientes []Linea `json:"pendientes"`
	// Marcado es lo que se anotó en el odontograma cada día, fuera de una atención.
	Marcado []Marcado `json:"marcado"`
}

// Marcado son las piezas que recibieron una marca en una fecha.
type Marcado struct {
	Fecha  string `json:"fecha"`
	Marca  string `json:"marca"`
	Piezas []int  `json:"piezas"`
}

// DatosAtencion es lo que se registra al terminar de atender. Un solo envío
// escribe la historia, marca lo hecho, actualiza el odontograma y la cuenta.
type DatosAtencion struct {
	CitaID         string       `json:"cita_id"`
	EspecialistaID string       `json:"especialista_id"`
	Nota           string       `json:"nota"`
	Indicaciones   string       `json:"indicaciones"`
	Hechas         []string     `json:"hechas"`      // líneas de un presupuesto
	Avances        []string     `json:"avances"`     // líneas que siguen en otra sesión
	Adicionales    []DatosLinea `json:"adicionales"` // hecho hoy sin presupuesto
	Control        string       `json:"control"`     // próximo control, o vacío
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosAtencion) Normalizar() (DatosAtencion, map[string]string) {
	e := errores{}
	e.texto("nota", &d.Nota, 0, 5000)
	e.texto("indicaciones", &d.Indicaciones, 0, 2000)
	e.fecha("control", d.Control, false)
	d.Hechas, d.Avances = sinRepetir(d.Hechas), sinRepetir(d.Avances)
	if len(d.Hechas)+len(d.Avances) > MaximoLineas {
		e["hechas"] = "Son demasiados tratamientos para una atención."
	}
	if slices.ContainsFunc(d.Avances, func(x string) bool { return slices.Contains(d.Hechas, x) }) {
		e["hechas"] = "Un tratamiento está terminado o sigue en otra sesión, no las dos cosas."
	}
	d.Adicionales = normalizarLineas(e, "adicionales", d.Adicionales)
	if d.Nota == "" && len(d.Hechas) == 0 && len(d.Avances) == 0 && len(d.Adicionales) == 0 {
		e["nota"] = "Escribe qué se hizo o marca un tratamiento."
	}
	return d, e
}

func sinRepetir(v []string) []string {
	v = append([]string{}, v...)
	slices.Sort(v)
	return slices.Compact(v)
}

// Motivo de una anulación.
type Motivo struct {
	Motivo string `json:"motivo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Motivo) Normalizar() (Motivo, map[string]string) {
	e := errores{}
	e.texto("motivo", &d.Motivo, 1, 300)
	return d, e
}
