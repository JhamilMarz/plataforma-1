package dominio

import "time"

// Caso es una consulta o un reclamo de un cliente.
type Caso struct {
	ID                string     `json:"id"`
	Numero            int        `json:"numero"`
	Asunto            string     `json:"asunto"`
	Descripcion       string     `json:"descripcion"`
	ContactoID        string     `json:"contacto_id"`
	Contacto          string     `json:"contacto"`
	Telefono          string     `json:"telefono"`
	Prioridad         string     `json:"prioridad"` // baja, normal o alta
	Estado            string     `json:"estado"`    // nuevo, en_curso, esperando o resuelto
	Responsable       *string    `json:"responsable"`
	ResponsableNombre *string    `json:"responsable_nombre"`
	ResueltoEn        *time.Time `json:"resuelto_en"`
	CreadoEn          time.Time  `json:"creado_en"`
}

// DatosCaso es lo que se escribe de un caso. Sin responsable queda en la cola.
type DatosCaso struct {
	Asunto      string  `json:"asunto"`
	Descripcion string  `json:"descripcion"`
	Cliente     Cliente `json:"cliente"`
	Prioridad   string  `json:"prioridad"`
	Responsable string  `json:"responsable"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosCaso) Normalizar(nuevo bool) (DatosCaso, Errores) {
	errs := Errores{}
	d.Asunto = texto(errs, "asunto", d.Asunto, 1, 160)
	d.Descripcion = texto(errs, "descripcion", d.Descripcion, 0, 4000)
	uno(errs, "prioridad", d.Prioridad, "baja", "normal", "alta")
	if nuevo {
		d.Cliente = d.Cliente.normalizar(errs)
	}
	return d, errs
}

// EstadoCaso mueve un caso.
type EstadoCaso struct {
	Estado string `json:"estado"`
}

// Normalizar devuelve los errores por campo.
func (d EstadoCaso) Normalizar() (EstadoCaso, Errores) {
	errs := Errores{}
	uno(errs, "estado", d.Estado, "nuevo", "en_curso", "esperando", "resuelto")
	return d, errs
}

// FichaCaso es todo lo que se ve de un caso.
type FichaCaso struct {
	Caso     Caso          `json:"caso"`
	Tareas   []Tarea       `json:"tareas"`
	Historia []Seguimiento `json:"historia"`
}

// Tarea es algo por hacer en una fecha.
type Tarea struct {
	ID                string     `json:"id"`
	Titulo            string     `json:"titulo"`
	Tipo              string     `json:"tipo"` // tarea, llamada, mensaje o reunion
	Vence             string     `json:"vence"`
	Hora              string     `json:"hora"` // HH:MM, o vacía
	Responsable       string     `json:"responsable"`
	ResponsableNombre string     `json:"responsable_nombre"`
	ContactoID        *string    `json:"contacto_id"`
	Contacto          *string    `json:"contacto"`
	Telefono          *string    `json:"telefono"`
	OportunidadID     *string    `json:"oportunidad_id"`
	Oportunidad       *string    `json:"oportunidad"`
	CasoID            *string    `json:"caso_id"`
	Caso              *string    `json:"caso"`
	HechaEn           *time.Time `json:"hecha_en"`
}

// DatosTarea es lo que se escribe de una tarea. El vínculo solo se usa al crearla.
type DatosTarea struct {
	Titulo      string  `json:"titulo"`
	Tipo        string  `json:"tipo"`
	Vence       string  `json:"vence"`
	Hora        string  `json:"hora"`
	Responsable string  `json:"responsable"`
	Vinculo     Vinculo `json:"vinculo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosTarea) Normalizar() (DatosTarea, Errores) {
	errs := Errores{}
	d.Titulo = texto(errs, "titulo", d.Titulo, 1, 200)
	uno(errs, "tipo", d.Tipo, "tarea", "llamada", "mensaje", "reunion")
	fecha(errs, "vence", d.Vence, true)
	if d.Hora != "" && !reHora.MatchString(d.Hora) {
		errs["hora"] = "Escribe la hora como 14:30."
	}
	return d, errs
}

// Hecha termina una tarea, o deshace haberla terminado. El resultado es
// opcional y queda en la historia del cliente.
type Hecha struct {
	Hecha     bool   `json:"hecha"`
	Resultado string `json:"resultado"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d Hecha) Normalizar() (Hecha, Errores) {
	errs := Errores{}
	d.Resultado = texto(errs, "resultado", d.Resultado, 0, 2000)
	return d, errs
}
