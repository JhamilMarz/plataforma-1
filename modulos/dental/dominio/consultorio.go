package dominio

import (
	"regexp"
	"slices"
	"time"
)

// Ajustes del consultorio. Abre y Cierra son minutos desde medianoche.
type Ajustes struct {
	CodigoPais string `json:"codigo_pais"`
	Abre       int    `json:"abre"`
	Cierra     int    `json:"cierra"`
	Telefono   string `json:"telefono"`
	Direccion  string `json:"direccion"`
	// Especialidades que atiende: ids de la lista Especialidades.
	Especialidades []string `json:"especialidades"`
	// Sillones que se usan a la vez. Con 0 la agenda no los controla.
	Sillones int `json:"sillones"`
	// Validez en días de un presupuesto. Con 0 no vence.
	Validez int `json:"validez"`
	// Guardado es false mientras nadie los revisó.
	Guardado bool `json:"guardado"`
}

var reCodigoPais = regexp.MustCompile(`^\d{1,4}$`)

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Ajustes) Normalizar() (Ajustes, map[string]string) {
	e := errores{}
	e.texto("telefono", &d.Telefono, 0, 40)
	e.texto("direccion", &d.Direccion, 0, 200)
	if !reCodigoPais.MatchString(d.CodigoPais) {
		e["codigo_pais"] = "Escribe solo números. Ejemplo: 591"
	}
	if d.Abre < 0 || d.Cierra > 1440 || d.Abre >= d.Cierra {
		e["cierra"] = "Debe cerrar después de abrir."
	}
	if len(d.Especialidades) == 0 {
		e["especialidades"] = "Elige al menos una."
	}
	if d.Sillones < 0 || d.Sillones > 100 {
		e["sillones"] = "Escribe entre 0 y 100."
	}
	if d.Validez < 0 || d.Validez > 365 {
		e["validez"] = "Escribe entre 0 y 365."
	}
	for _, x := range d.Especialidades {
		if !slices.ContainsFunc(Especialidades, func(y Especialidad) bool { return y.ID == x }) {
			e["especialidades"] = "Elige de la lista."
		}
	}
	slices.Sort(d.Especialidades)
	d.Especialidades = slices.Compact(d.Especialidades)
	return d, e
}

// Especialidad que un consultorio puede encender. Decide qué tratamientos se
// proponen y si se usa el odontograma.
type Especialidad struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Odontograma bool   `json:"odontograma"`
	Aviso       string `json:"aviso"` // qué revisar antes de ofrecerla
}

// Especialidades que existen, en el orden en que se muestran.
var Especialidades = []Especialidad{
	{"general", "Odontología general", true, ""},
	{"ortodoncia", "Ortodoncia", true, ""},
	{"cirugia", "Cirugía e implantes", true, ""},
	{"estetica", "Estética", false, "Cada país define quién puede aplicar toxina y rellenos. Revisa la norma del tuyo."},
	{"capilar", "Medicina capilar", false, "El implante capilar corresponde a un médico en varios países. Revisa la norma del tuyo y registra su matrícula."},
}

// Especialista es quien atiende.
type Especialista struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Especialidad string `json:"especialidad"`
	Matricula    string `json:"matricula"`
	Color        int    `json:"color"`
	Comision     string `json:"comision"`
	Activo       bool   `json:"activo"`
}

// DatosEspecialista es lo que se ingresa al crear o modificar.
type DatosEspecialista struct {
	Nombre       string `json:"nombre"`
	Especialidad string `json:"especialidad"`
	Matricula    string `json:"matricula"`
	Color        int    `json:"color"`
	Comision     string `json:"comision"`
	Activo       bool   `json:"activo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosEspecialista) Normalizar() (DatosEspecialista, map[string]string) {
	e := errores{}
	e.texto("nombre", &d.Nombre, 1, 120)
	e.texto("especialidad", &d.Especialidad, 0, 80)
	e.texto("matricula", &d.Matricula, 0, 40)
	e.porcentaje("comision", &d.Comision)
	if d.Color < 1 || d.Color > 8 {
		e["color"] = "Elige un color."
	}
	return d, e
}

// Tratamiento es un servicio del consultorio. Atiende y Deja son marcas del
// odontograma: al hacerlo, la primera se retira y la segunda se agrega.
type Tratamiento struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Precio    string `json:"precio"`
	Minutos   int    `json:"minutos"`
	PorPieza  bool   `json:"por_pieza"`
	Atiende   string `json:"atiende"`
	Deja      string `json:"deja"`
	Activo    bool   `json:"activo"`
}

// DatosTratamiento es lo que se ingresa al crear o modificar.
type DatosTratamiento struct {
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Precio    string `json:"precio"`
	Minutos   int    `json:"minutos"`
	PorPieza  bool   `json:"por_pieza"`
	Atiende   string `json:"atiende"`
	Deja      string `json:"deja"`
	Activo    bool   `json:"activo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosTratamiento) Normalizar() (DatosTratamiento, map[string]string) {
	e := errores{}
	e.texto("nombre", &d.Nombre, 1, 120)
	e.texto("categoria", &d.Categoria, 0, 60)
	e.monto("precio", &d.Precio)
	if d.Minutos < 5 || d.Minutos > 480 {
		e["minutos"] = "Escribe entre 5 y 480 minutos."
	}
	if m, _ := BuscarMarca(d.Atiende); d.Atiende != "" && !m.Pendiente {
		e["atiende"] = "Elige una opción."
	}
	if m, ok := BuscarMarca(d.Deja); d.Deja != "" && (!ok || m.Pendiente) {
		e["deja"] = "Elige una opción."
	}
	if !d.PorPieza && (d.Atiende != "" || d.Deja != "") {
		e["por_pieza"] = "Solo un tratamiento por pieza cambia el odontograma."
	}
	return d, e
}

// Habituales son los tratamientos comunes de cada especialidad, para empezar.
// El precio lo pone cada consultorio.
var Habituales = map[string][]DatosTratamiento{
	"general": {
		{Nombre: "Consulta y diagnóstico", Categoria: "Diagnóstico", Minutos: 30},
		{Nombre: "Radiografía periapical", Categoria: "Diagnóstico", Minutos: 10, PorPieza: true},
		{Nombre: "Limpieza dental", Categoria: "Prevención", Minutos: 45},
		{Nombre: "Aplicación de flúor", Categoria: "Prevención", Minutos: 20},
		{Nombre: "Sellante", Categoria: "Prevención", Minutos: 20, PorPieza: true, Deja: "sellante"},
		{Nombre: "Resina", Categoria: "Restauración", Minutos: 45, PorPieza: true, Atiende: "caries", Deja: "obturacion"},
		{Nombre: "Reconstrucción de pieza fracturada", Categoria: "Restauración", Minutos: 60, PorPieza: true, Atiende: "fractura", Deja: "obturacion"},
		{Nombre: "Tratamiento de conducto", Categoria: "Endodoncia", Minutos: 90, PorPieza: true, Atiende: "conducto", Deja: "endodoncia"},
		{Nombre: "Corona", Categoria: "Prótesis", Minutos: 60, PorPieza: true, Deja: "corona"},
		{Nombre: "Prótesis removible", Categoria: "Prótesis", Minutos: 60},
		{Nombre: "Extracción simple", Categoria: "Cirugía", Minutos: 40, PorPieza: true, Atiende: "extraccion", Deja: "ausente"},
		{Nombre: "Blanqueamiento", Categoria: "Estética dental", Minutos: 60},
	},
	"ortodoncia": {
		{Nombre: "Ortodoncia, evaluación", Categoria: "Ortodoncia", Minutos: 45},
		{Nombre: "Ortodoncia, tratamiento completo", Categoria: "Ortodoncia", Minutos: 60},
		{Nombre: "Ortodoncia, instalación", Categoria: "Ortodoncia", Minutos: 90},
		{Nombre: "Ortodoncia, control mensual", Categoria: "Ortodoncia", Minutos: 30},
		{Nombre: "Ortodoncia, retiro y retenedores", Categoria: "Ortodoncia", Minutos: 60},
	},
	"cirugia": {
		{Nombre: "Extracción de muela del juicio", Categoria: "Cirugía", Minutos: 90, PorPieza: true, Deja: "ausente"},
		{Nombre: "Implante", Categoria: "Cirugía", Minutos: 120, PorPieza: true, Deja: "implante"},
		{Nombre: "Injerto óseo", Categoria: "Cirugía", Minutos: 90, PorPieza: true},
		{Nombre: "Control postoperatorio", Categoria: "Cirugía", Minutos: 20},
	},
	"estetica": {
		{Nombre: "Estética, evaluación", Categoria: "Estética", Minutos: 30},
		{Nombre: "Toxina botulínica", Categoria: "Estética", Minutos: 45},
		{Nombre: "Ácido hialurónico", Categoria: "Estética", Minutos: 60},
	},
	"capilar": {
		{Nombre: "Capilar, evaluación", Categoria: "Medicina capilar", Minutos: 45},
		{Nombre: "Implante capilar", Categoria: "Medicina capilar", Minutos: 480},
		{Nombre: "Capilar, control", Categoria: "Medicina capilar", Minutos: 30},
	},
}

// Base es lo que usan casi todas las pantallas. Hoy es la fecha del consultorio.
type Base struct {
	Hoy           string         `json:"hoy"`
	Ajustes       Ajustes        `json:"ajustes"`
	Especialistas []Especialista `json:"especialistas"`
	Tratamientos  []Tratamiento  `json:"tratamientos"`
	// Listas fijas del dominio, para no repetirlas en las pantallas.
	Especialidades  []Especialidad `json:"especialidades"`
	Marcas          []Marca        `json:"marcas"`
	Condiciones     []string       `json:"condiciones"`
	CategoriasGasto []string       `json:"categorias_gasto"`
}

// Archivo es una radiografía, foto o documento de un paciente.
type Archivo struct {
	ID       string    `json:"id"`
	Nombre   string    `json:"nombre"`
	Clase    string    `json:"clase"`
	Tipo     string    `json:"tipo"`
	Tamano   int64     `json:"tamano"`
	Pieza    *int      `json:"pieza"`
	CreadoEn time.Time `json:"creado_en"`
}

// MaximoArchivo es cuánto puede pesar uno, en bytes.
const MaximoArchivo = 15 << 20

// TipoDeArchivo reconoce el formato por sus primeros bytes. Devuelve vacío si
// no se acepta. No hay SVG ni HTML: podrían traer código.
func TipoDeArchivo(b []byte) string {
	s := string(b)
	for _, t := range []struct{ firma, tipo string }{
		{"\xff\xd8\xff", "image/jpeg"}, {"\x89PNG\r\n\x1a\n", "image/png"}, {"%PDF-", "application/pdf"},
	} {
		if len(s) >= len(t.firma) && s[:len(t.firma)] == t.firma {
			return t.tipo
		}
	}
	return ""
}

// DatosArchivo describe lo que se sube.
type DatosArchivo struct {
	Nombre string `json:"nombre"`
	Clase  string `json:"clase"`
	Pieza  *int   `json:"pieza"` // si muestra una sola
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosArchivo) Normalizar() (DatosArchivo, map[string]string) {
	e := errores{}
	e.texto("nombre", &d.Nombre, 1, 200)
	e.uno("clase", d.Clase, "radiografia", "foto", "documento", "consentimiento")
	if d.Pieza != nil && !EsPieza(*d.Pieza) {
		e["pieza"] = "Esa pieza no existe."
	}
	return d, e
}
