package dominio

// Mes suma lo ganado en un mes.
type Mes struct {
	Mes      string `json:"mes"` // AAAA-MM
	Cantidad int    `json:"cantidad"`
	Monto    string `json:"monto"`
}

// Resumen es la página inicial.
type Resumen struct {
	Meses         []Mes         `json:"meses"` // los últimos seis, con el actual al final
	Meta          string        `json:"meta"`
	Abiertas      int           `json:"abiertas"`
	MontoAbierto  string        `json:"monto_abierto"`
	Pronostico    string        `json:"pronostico"`
	Columnas      []Columna     `json:"columnas"`
	TareasHoy     int           `json:"tareas_hoy"`
	Atrasadas     int           `json:"atrasadas"`
	CasosAbiertos int           `json:"casos_abiertos"`
	CasosEnCola   int           `json:"casos_en_cola"`
	Esperan       int           `json:"esperan"`
	Esperando     []Oportunidad `json:"esperando"` // clientes sin respuesta, primero quien más espera
	Inactivos     []Inactivo    `json:"inactivos"` // clientes que dejaron de comprar, los primeros
	Tareas        []Tarea       `json:"tareas"`    // atrasadas y de hoy, las primeras
	SinPaso       []Oportunidad `json:"sin_paso"`  // abiertas sin ninguna tarea pendiente
}

// Grupo suma ventas que comparten algo: persona, motivo u origen.
type Grupo struct {
	Nombre   string `json:"nombre"`
	Ganadas  int    `json:"ganadas"`
	Perdidas int    `json:"perdidas"`
	Monto    string `json:"monto"` // solo de las ganadas
}

// Reporte resume un periodo, contado por la fecha de cierre.
type Reporte struct {
	Ganadas          int     `json:"ganadas"`
	Perdidas         int     `json:"perdidas"`
	Monto            string  `json:"monto"`
	MontoPerdido     string  `json:"monto_perdido"`
	DiasPromedio     float64 `json:"dias_promedio"`     // desde que se crea hasta que se gana
	Respondidas      int     `json:"respondidas"`       // ventas creadas en el periodo que esperaron respuesta
	MinutosRespuesta int     `json:"minutos_respuesta"` // la mitad esperó menos que esto
	CasosNuevos      int     `json:"casos_nuevos"`
	CasosResueltos   int     `json:"casos_resueltos"`
	HorasResolucion  float64 `json:"horas_resolucion"`
	Meses            []Mes   `json:"meses"`
	Personas         []Grupo `json:"personas"`
	Motivos          []Grupo `json:"motivos"`
	Origenes         []Grupo `json:"origenes"`
}
