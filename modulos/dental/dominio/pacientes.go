package dominio

import "time"

// Paciente con su cuenta. Saldo es realizado menos pagado: si es positivo debe,
// y si es negativo tiene un adelanto.
type Paciente struct {
	ID             string    `json:"id"`
	Nombre         string    `json:"nombre"`
	Documento      string    `json:"documento"`
	Nacimiento     string    `json:"nacimiento"`
	Edad           *int      `json:"edad"`
	Sexo           string    `json:"sexo"`
	Telefono       string    `json:"telefono"`
	Correo         string    `json:"correo"`
	Direccion      string    `json:"direccion"`
	Responsable    string    `json:"responsable"`
	Notas          string    `json:"notas"`
	ProximoControl string    `json:"proximo_control"`
	Activo         bool      `json:"activo"`
	CreadoEn       time.Time `json:"creado_en"`
	Saldo          string    `json:"saldo"`
}

// DatosPaciente es lo que se ingresa al crear o modificar.
type DatosPaciente struct {
	Nombre         string `json:"nombre"`
	Documento      string `json:"documento"`
	Nacimiento     string `json:"nacimiento"`
	Sexo           string `json:"sexo"`
	Telefono       string `json:"telefono"`
	Correo         string `json:"correo"`
	Direccion      string `json:"direccion"`
	Responsable    string `json:"responsable"`
	Notas          string `json:"notas"`
	ProximoControl string `json:"proximo_control"`
	Activo         bool   `json:"activo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosPaciente) Normalizar() (DatosPaciente, map[string]string) {
	e := errores{}
	e.texto("nombre", &d.Nombre, 1, 150)
	e.texto("documento", &d.Documento, 0, 40)
	e.texto("telefono", &d.Telefono, 0, 40)
	e.texto("correo", &d.Correo, 0, 200)
	e.texto("direccion", &d.Direccion, 0, 200)
	e.texto("responsable", &d.Responsable, 0, 200)
	e.texto("notas", &d.Notas, 0, 1000)
	e.fecha("nacimiento", d.Nacimiento, false)
	e.fecha("proximo_control", d.ProximoControl, false)
	e.uno("sexo", d.Sexo, "", "F", "M")
	return d, e
}

// Condiciones que cambian cómo se atiende a una persona.
var Condiciones = []string{"Anticoagulado", "Asma", "Cardiopatía", "Diabetes", "Embarazo", "Epilepsia", "Fumador",
	"Hepatitis", "Hipertensión", "Marcapasos", "Problemas de coagulación", "VIH"}

// Antecedentes son los datos médicos que se revisan antes de atender.
type Antecedentes struct {
	Alergias      string   `json:"alergias"`
	Medicamentos  string   `json:"medicamentos"`
	Condiciones   []string `json:"condiciones"`
	Observaciones string   `json:"observaciones"`
	// Revisado es false si nunca se llenaron.
	Revisado bool `json:"revisado"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Antecedentes) Normalizar() (Antecedentes, map[string]string) {
	e := errores{}
	e.texto("alergias", &d.Alergias, 0, 500)
	e.texto("medicamentos", &d.Medicamentos, 0, 500)
	e.texto("observaciones", &d.Observaciones, 0, 2000)
	if d.Condiciones == nil {
		d.Condiciones = []string{}
	}
	if len(d.Condiciones) > len(Condiciones) {
		e["condiciones"] = "Elige las condiciones de la lista."
	}
	for _, c := range d.Condiciones {
		e.uno("condiciones", c, Condiciones...)
	}
	return d, e
}

// Cita en la agenda. Inicio son minutos desde medianoche.
type Cita struct {
	ID             string `json:"id"`
	PacienteID     string `json:"paciente_id"`
	Paciente       string `json:"paciente"`
	Telefono       string `json:"telefono"`
	EspecialistaID string `json:"especialista_id"`
	Fecha          string `json:"fecha"`
	Inicio         int    `json:"inicio"`
	Minutos        int    `json:"minutos"`
	Motivo         string `json:"motivo"`
	Estado         string `json:"estado"`
	// MotivoCancelacion dice por qué se canceló.
	MotivoCancelacion string `json:"motivo_cancelacion"`
}

// DatosCita es lo que se ingresa al crear o modificar.
type DatosCita struct {
	PacienteID     string `json:"paciente_id"`
	EspecialistaID string `json:"especialista_id"`
	Fecha          string `json:"fecha"`
	Inicio         int    `json:"inicio"`
	Minutos        int    `json:"minutos"`
	Motivo         string `json:"motivo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosCita) Normalizar() (DatosCita, map[string]string) {
	e := errores{}
	e.texto("motivo", &d.Motivo, 0, 200)
	e.fecha("fecha", d.Fecha, true)
	if d.Minutos < 5 || d.Minutos > 480 {
		e["minutos"] = "Escribe entre 5 y 480 minutos."
	} else if d.Inicio < 0 || d.Inicio+d.Minutos > 1440 {
		e["inicio"] = "La cita debe terminar el mismo día."
	}
	return d, e
}

// Una cita solo cambia a estos estados. «atendida» llega al registrar la
// atención, o a mano si no se escribió en la historia.
var pasos = map[string][]string{
	"programada": {"confirmada", "en_sala", "atendida", "no_asistio", "cancelada"},
	"confirmada": {"programada", "en_sala", "atendida", "no_asistio", "cancelada"},
	"en_sala":    {"confirmada", "atendida", "no_asistio", "cancelada"},
	"no_asistio": {"programada", "en_sala"},
	"cancelada":  {"programada"},
	"atendida":   {"en_sala"},
}

// PuedePasar dice si una cita puede cambiar de un estado a otro.
func PuedePasar(de, a string) bool {
	for _, x := range pasos[de] {
		if x == a {
			return true
		}
	}
	return false
}

// Ocupa dice si una cita en ese estado reserva su hora.
func Ocupa(estado string) bool { return estado != "cancelada" && estado != "no_asistio" }

// Fecha es una fecha suelta, por ejemplo la del próximo control.
type Fecha struct {
	Fecha string `json:"fecha"`
}

// Inicio es el resumen del día. Lo que la persona no puede ver llega vacío.
type Inicio struct {
	Citas       []Cita     `json:"citas"`
	Controles   []Contacto `json:"controles"`
	Deudores    []Contacto `json:"deudores"`
	PorCobrar   string     `json:"por_cobrar"`
	Pendientes  int        `json:"pendientes"` // presupuestos sin respuesta
	PendMonto   string     `json:"pend_monto"`
	Nuevos      int        `json:"nuevos"` // pacientes de este mes
	NuevosAntes int        `json:"nuevos_antes"`
	Pacientes   int        `json:"pacientes"`
	Finanzas    *Meses     `json:"finanzas"`
}

// PorCobrar son los pacientes que deben, del que más debe al que menos.
type PorCobrar struct {
	Total      string   `json:"total"`
	Pacientes  int      `json:"pacientes"`
	CobradoHoy string   `json:"cobrado_hoy"`
	Deudores   []Deudor `json:"deudores"` // los primeros
}

// Deudor es un paciente con saldo. UltimoPago es vacío si nunca pagó.
type Deudor struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Telefono   string `json:"telefono"`
	Saldo      string `json:"saldo"`
	UltimoPago string `json:"ultimo_pago"`
}

// Contacto es una persona a la que conviene llamar.
type Contacto struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Telefono string `json:"telefono"`
	// Dato es la fecha del control o lo que debe.
	Dato string `json:"dato"`
}
