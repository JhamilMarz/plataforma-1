package dominio

import "strings"

// Etapa es una columna del tablero de ventas.
type Etapa struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Probabilidad int    `json:"probabilidad"`
}

// Integrante es una persona del equipo.
type Integrante struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Meta   string `json:"meta"`
	Activo bool   `json:"activo"`
}

// Base es lo que casi todas las pantallas necesitan. Se pide una vez.
type Base struct {
	Moneda         string       `json:"moneda"`
	CodigoPais     string       `json:"codigo_pais"`     // para teléfonos escritos sin él: +591
	DiasCotizacion int          `json:"dias_cotizacion"` // cuándo recordar una cotización enviada; 0 es nunca
	DiasInactivo   int          `json:"dias_inactivo"`   // cuándo avisar que un cliente dejó de comprar; 0 es nunca
	Plantillas     []Plantilla  `json:"plantillas"`
	Etapas         []Etapa      `json:"etapas"`
	Equipo         []Integrante `json:"equipo"`
	Motivos        []string     `json:"motivos"`
	Origenes       []string     `json:"origenes"`
}

// Plantilla es un mensaje listo para enviar. {cliente}, {venta}, {vendedor} y
// {negocio} se completan al usarla.
type Plantilla struct {
	Nombre string `json:"nombre"`
	Texto  string `json:"texto"`
}

// PlantillasIniciales son las que recibe una empresa nueva.
var PlantillasIniciales = []Plantilla{
	{"Primer saludo", "Hola, {cliente}. Soy {vendedor}, de {negocio}. Gracias por escribirnos. ¿En qué te puedo ayudar?"},
	{"Retomar la venta", "Hola, {cliente}. Soy {vendedor}, de {negocio}. ¿Pudiste pensar en «{venta}»? Si tienes alguna duda, con gusto te ayudo."},
	{"Agradecer la compra", "Hola, {cliente}. Gracias por tu compra en {negocio}. Si necesitas algo, escríbenos por aquí."},
	{"Volver a escribir", "Hola, {cliente}. Soy {vendedor}, de {negocio}. Hace tiempo que no hablamos. ¿Necesitas algo?"},
}

// MaximoPlantillas mantiene corta la lista que se abre al escribir.
const MaximoPlantillas = 12

// EtapasIniciales son las que recibe una empresa nueva.
var EtapasIniciales = []Etapa{
	{Nombre: "Por contactar", Probabilidad: 10},
	{Nombre: "Con interés", Probabilidad: 30},
	{Nombre: "Cotización enviada", Probabilidad: 60},
	{Nombre: "En negociación", Probabilidad: 80},
}

// Motivos por los que se pierde una venta. Son fijos para poder contarlos.
var Motivos = []string{"Precio", "Eligió a otro", "Sin presupuesto", "Dejó de responder", "No era el momento", "Otro"}

// Origenes dice cómo llegó un cliente.
var Origenes = []string{"WhatsApp", "Instagram", "Facebook", "TikTok", "Recomendación", "Sitio web", "Visita al local", "Llamada", "Otro"}

// MaximoEtapas mantiene legible el tablero.
const MaximoEtapas = 8

// DatosAjustes reemplaza todos los ajustes. Las etapas van en su orden: una sin
// id es nueva, y la que falta se elimina.
type DatosAjustes struct {
	Moneda         string      `json:"moneda"`
	CodigoPais     string      `json:"codigo_pais"`
	DiasCotizacion int         `json:"dias_cotizacion"`
	DiasInactivo   int         `json:"dias_inactivo"`
	Plantillas     []Plantilla `json:"plantillas"`
	Etapas         []Etapa     `json:"etapas"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosAjustes) Normalizar() (DatosAjustes, Errores) {
	errs := Errores{}
	d.Moneda = texto(errs, "moneda", d.Moneda, 1, 5)
	d.CodigoPais = strings.TrimSpace(d.CodigoPais)
	if d.CodigoPais != "" && !reCodigo.MatchString(d.CodigoPais) {
		errs["codigo_pais"] = "Escribe el código con el signo más. Ejemplo: +591"
	}
	if d.DiasCotizacion < 0 || d.DiasCotizacion > 60 {
		errs["dias_cotizacion"] = "Usa de 0 a 60 días."
	}
	if d.DiasInactivo < 0 || d.DiasInactivo > 730 {
		errs["dias_inactivo"] = "Usa de 0 a 730 días."
	}
	plantillas := make([]Plantilla, len(d.Plantillas))
	for i, p := range d.Plantillas {
		suyos := Errores{}
		p.Nombre = texto(suyos, "nombre", p.Nombre, 1, 40)
		p.Texto = texto(suyos, "texto", p.Texto, 1, 1000)
		if len(suyos) > 0 {
			errs["plantillas"] = "Cada mensaje necesita un nombre de hasta 40 caracteres y un texto de hasta 1000."
		}
		plantillas[i] = p
	}
	if len(d.Plantillas) > MaximoPlantillas {
		errs["plantillas"] = "Puedes tener hasta 12 mensajes."
	}
	d.Plantillas = plantillas
	if len(d.Etapas) == 0 || len(d.Etapas) > MaximoEtapas {
		errs["etapas"] = "Deja entre 1 y 8 etapas."
	}
	vistas := map[string]bool{}
	etapas := make([]Etapa, len(d.Etapas))
	for i, e := range d.Etapas {
		e.Nombre = texto(errs, "etapas", e.Nombre, 1, 40)
		if errs["etapas"] != "" {
			errs["etapas"] = "Cada etapa necesita un nombre de hasta 40 caracteres, y puede haber entre 1 y 8."
		}
		clave := strings.ToLower(e.Nombre)
		if vistas[clave] || (e.ID != "" && vistas[e.ID]) {
			errs["etapas"] = "Hay dos etapas iguales."
		}
		vistas[clave] = true
		if e.ID != "" {
			vistas[e.ID] = true
		}
		if e.Probabilidad < 0 || e.Probabilidad > 100 {
			errs["etapas"] = "La probabilidad va de 0 a 100."
		}
		etapas[i] = e
	}
	d.Etapas = etapas
	return d, errs
}

// DatosIntegrante es lo que se cambia de una persona del equipo.
type DatosIntegrante struct {
	Meta   string `json:"meta"`
	Activo bool   `json:"activo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosIntegrante) Normalizar() (DatosIntegrante, Errores) {
	errs := Errores{}
	d.Meta = monto(errs, "meta", d.Meta)
	return d, errs
}

// Traspaso dice quién recibe el trabajo de otra persona.
type Traspaso struct {
	A string `json:"a"`
}

// Carga es el trabajo de una persona, para repartirlo bien.
type Carga struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Activo       bool   `json:"activo"`
	Meta         string `json:"meta"`
	GanadoMes    string `json:"ganado_mes"`
	Abiertas     int    `json:"abiertas"`
	MontoAbierto string `json:"monto_abierto"`
	Tareas       int    `json:"tareas"`
	Atrasadas    int    `json:"atrasadas"`
	Casos        int    `json:"casos"`
}
