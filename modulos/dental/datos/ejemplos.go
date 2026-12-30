package datos

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"plataforma/modulos/dental/dominio"
	"plataforma/modulos/dental/muestras"
	"plataforma/sdk"
)

var precios = map[string]string{"Consulta y diagnóstico": "80", "Radiografía periapical": "40", "Limpieza dental": "150", "Aplicación de flúor": "70",
	"Sellante": "90", "Resina": "180", "Reconstrucción de pieza fracturada": "280", "Tratamiento de conducto": "650", "Corona": "900",
	"Prótesis removible": "1400", "Extracción simple": "150", "Extracción de muela del juicio": "450", "Implante": "3800", "Blanqueamiento": "600",
	"Ortodoncia, evaluación": "100", "Ortodoncia, tratamiento completo": "6000", "Ortodoncia, retiro y retenedores": "500", "Injerto óseo": "1500", "Control postoperatorio": "0", "Ortodoncia, instalación": "1800", "Ortodoncia, control mensual": "200"}

// Personas inventadas. El teléfono no existe.
var personas = []struct {
	nombre, nacimiento, sexo string
	control                  int // días desde hoy, 0 si no tiene
}{
	{"Lucía Vargas Peña", "1991-04-12", "F", 0}, {"Mateo Quispe Rojas", "1984-09-03", "M", -3},
	{"Valentina Suárez Lima", "2016-02-20", "F", 0}, {"Diego Fernández Cruz", "1975-11-28", "M", 0},
	{"Camila Torres Vega", "1999-07-15", "F", 4}, {"Andrés Molina Paz", "1968-01-09", "M", 0},
	{"Sofía Gutiérrez Ríos", "2003-05-30", "F", -8}, {"Joaquín Medina Soto", "1995-12-01", "M", 0},
	{"Elena Campos Ortiz", "1957-08-22", "F", 0}, {"Martín Aguilar Flores", "2010-03-17", "M", 0},
	{"Paula Rivera Núñez", "1988-10-05", "F", 60}, {"Tomás Herrera Luna", "1979-06-11", "M", 0},
}

// Ejemplos crea un consultorio ficticio con seis meses de trabajo.
func Ejemplos(tx sdk.Tx) error {
	hoy, err := Hoy(tx)
	if err != nil {
		return err
	}
	e := ejemplo{tx: tx, hoy: hoy, tratamientos: map[string]dominio.Tratamiento{}}
	for _, paso := range []func() error{e.consultorio, e.registrarPacientes, e.meses, e.clinica, e.agenda, e.turno} {
		if err := paso(); err != nil {
			return err
		}
	}
	return nil
}

type ejemplo struct {
	tx            sdk.Tx
	hoy           string
	especialistas []string
	pacientes     []string
	tratamientos  map[string]dominio.Tratamiento
}

func (e *ejemplo) consultorio() error {
	if err := GuardarAjustes(e.tx, dominio.Ajustes{CodigoPais: "591", Abre: 480, Cierra: 1140,
		Telefono: "+591 00000000", Direccion: "Av. Ejemplo 123", Especialidades: []string{"general", "ortodoncia", "cirugia"}, Sillones: 3, Validez: 30}); err != nil {
		return err
	}
	for i, d := range []dominio.DatosEspecialista{
		{Nombre: "Dra. Ana Salinas", Especialidad: "Odontología general", Matricula: "OD-0001", Comision: "40"},
		{Nombre: "Dr. Bruno Paredes", Especialidad: "Endodoncia", Matricula: "OD-0002", Comision: "45"},
		{Nombre: "Dra. Carla Méndez", Especialidad: "Ortodoncia", Matricula: "OD-0003", Comision: "50"},
	} {
		d.Color, d.Activo = []int{1, 3, 7}[i], true
		p, err := GuardarEspecialista(e.tx, "", d)
		if err != nil {
			return err
		}
		e.especialistas = append(e.especialistas, p.ID)
	}
	for _, d := range slices.Concat(dominio.Habituales["general"], dominio.Habituales["ortodoncia"], dominio.Habituales["cirugia"]) {
		d.Precio, d.Activo = precios[d.Nombre], true
		t, err := GuardarTratamiento(e.tx, "", d)
		if err != nil {
			return err
		}
		e.tratamientos[t.Nombre] = t
	}
	return nil
}

func (e *ejemplo) registrarPacientes() error {
	for i, x := range personas {
		p, err := GuardarPaciente(e.tx, "", dominio.DatosPaciente{Nombre: x.nombre, Nacimiento: x.nacimiento, Sexo: x.sexo, Activo: true,
			Documento: fmt.Sprintf("EJ-%04d", i+1), Telefono: fmt.Sprintf("000000%02d", i+1),
			Correo: strings.ToLower(strings.Fields(x.nombre)[0]) + "@ejemplo.test"})
		if err != nil {
			return err
		}
		e.pacientes = append(e.pacientes, p.ID)
		if _, err := e.tx.Ejecutar(`UPDATE dental.paciente SET creado_en = now() - $2::int * interval '1 day',
			proximo_control = CASE WHEN $3::int <> 0 THEN $4::text::date + $3::int END WHERE id = $1`, p.ID, (len(personas)-1-i)*15, x.control, e.hoy); err != nil {
			return err
		}
	}
	return nil
}

func (e *ejemplo) linea(nombre string, pieza int, caras string) dominio.DatosLinea {
	t := e.tratamientos[nombre]
	l := dominio.DatosLinea{TratamientoID: t.ID, Caras: caras, Precio: t.Precio}
	if pieza > 0 {
		l.Pieza = &pieza
	}
	return l
}

// meses crea atenciones pasadas, con sus pagos y los gastos de cada mes.
func (e *ejemplo) meses() error {
	nombres := []string{"Limpieza dental", "Consulta y diagnóstico", "Ortodoncia, control mensual", "Blanqueamiento", "Aplicación de flúor", "Prótesis removible"}
	for mes := 5; mes >= 0; mes-- {
		for i := range 9 - mes {
			t := e.tratamientos[nombres[(i*2+mes)%len(nombres)]]
			paciente, dias := e.pacientes[(i*5+mes)%8], mes*30+i*3+1
			ev, err := Atender(e.tx, paciente, dominio.DatosAtencion{EspecialistaID: e.especialistas[(i+mes)%3], Nota: "Atención sin complicaciones.",
				Adicionales: []dominio.DatosLinea{e.linea(t.Nombre, 0, "")}})
			if err != nil {
				return err
			}
			if err := e.atrasar(ev, dias); err != nil {
				return err
			}
			if err := e.dinero("pago", []string{"qr", "transferencia", "tarjeta"}[i%3], t.Precio, paciente, "", t.Nombre, dias); err != nil {
				return err
			}
			if _, err := e.tx.Ejecutar(`INSERT INTO dental.cita (paciente_id, especialista_id, fecha, inicio, minutos, motivo, estado, creado_por)
				VALUES ($1, $2, $3::text::date - $4::int, $5, 30, $6, $7, $8)`, paciente, e.especialistas[(i+mes)%3], e.hoy, dias, 540+i*60, t.Nombre,
				map[bool]string{true: "no_asistio", false: "atendida"}[i == 6], e.tx.UsuarioID()); err != nil {
				return err
			}
		}
		for _, g := range [][3]string{{"Alquiler", "700", "Alquiler del consultorio"}, {"Insumos", fmt.Sprint(180 + mes*25), "Guantes, resina y anestesia"}, {"Servicios", "140", "Luz, agua e internet"}} {
			if err := e.dinero("gasto", "transferencia", g[1], "", g[0], g[2], mes*30+2); err != nil {
				return err
			}
		}
	}
	return nil
}

func sumarDias(fecha string, n int) string {
	t, _ := time.Parse(time.DateOnly, fecha)
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// atrasar pasa una atención recién creada a una fecha anterior.
func (e *ejemplo) atrasar(evolucion string, dias int) error {
	for _, sql := range []string{
		`UPDATE dental.presupuesto SET fecha = $2::text::date - $3::int WHERE directo AND id IN (SELECT presupuesto_id FROM dental.linea WHERE evolucion_id = $1)`,
		`UPDATE dental.linea SET hecha_en = $2::text::date - $3::int WHERE evolucion_id = $1`,
		`UPDATE dental.evolucion SET fecha = $2::text::date - $3::int WHERE id = $1`,
	} {
		if _, err := e.tx.Ejecutar(sql, evolucion, e.hoy, dias); err != nil {
			return err
		}
	}
	return nil
}

func (e *ejemplo) dinero(tipo, metodo, monto, paciente, categoria, concepto string, dias int) error {
	m, err := Registrar(e.tx, dominio.DatosMovimiento{Tipo: tipo, Metodo: metodo, Monto: monto, PacienteID: paciente, Categoria: categoria, Concepto: concepto}, "Recepción", true)
	if err != nil {
		return err
	}
	_, err = e.tx.Ejecutar(`UPDATE dental.movimiento SET fecha = $2::text::date - $3::int WHERE id = $1`, m.ID, e.hoy, dias)
	return err
}

// clinica llena la historia de una paciente y deja presupuestos en marcha.
func (e *ejemplo) clinica() error {
	lucia := e.pacientes[0]
	if err := GuardarAntecedentes(e.tx, lucia, dominio.Antecedentes{Alergias: "Penicilina", Medicamentos: "Losartán 50 mg", Condiciones: []string{"Hipertensión"}}); err != nil {
		return err
	}
	for _, h := range []dominio.DatosHallazgo{{Pieza: 16, Cara: "O", Marca: "caries"}, {Pieza: 16, Cara: "M", Marca: "caries"}, {Pieza: 26, Cara: "O", Marca: "caries"},
		{Pieza: 36, Marca: "conducto"}, {Pieza: 46, Cara: "O", Marca: "obturacion"}, {Pieza: 11, Cara: "D", Marca: "caries"}, {Pieza: 48, Marca: "ausente"},
		{Pieza: 18, Marca: "ausente"}, {Pieza: 24, Marca: "corona"}, {Pieza: 38, Marca: "extraccion"}} {
		if _, err := Marcar(e.tx, lucia, h); err != nil {
			return err
		}
	}
	id, err := CrearPresupuesto(e.tx, dominio.DatosPresupuesto{PacienteID: lucia, EspecialistaID: e.especialistas[0], Descuento: "10", Inicial: "0", Aprobar: true,
		Lineas: []dominio.DatosLinea{e.linea("Resina", 16, "MO"), e.linea("Resina", 26, "O"), e.linea("Tratamiento de conducto", 36, ""), e.linea("Corona", 36, "")}})
	if err != nil {
		return err
	}
	p, err := Presupuesto(e.tx, id)
	if err != nil {
		return err
	}
	ev, err := Atender(e.tx, lucia, dominio.DatosAtencion{EspecialistaID: e.especialistas[0], Hechas: []string{p.Lineas[0].ID},
		Nota: "Se retiró la caries y se restauró con resina. Buena tolerancia a la anestesia.", Indicaciones: "No comer hasta que pase la anestesia."})
	if err != nil {
		return err
	}
	if err := e.atrasar(ev, 6); err != nil {
		return err
	}
	// El conducto necesita dos sesiones y ya tuvo la primera.
	sesion, err := Atender(e.tx, lucia, dominio.DatosAtencion{EspecialistaID: e.especialistas[1], Avances: []string{p.Lineas[2].ID},
		Nota: "Apertura y limpieza del conducto. Queda con medicación y cierre temporal.", Indicaciones: "Paracetamol 500 mg cada 8 horas si hay dolor."})
	if err != nil {
		return err
	}
	if err := e.atrasar(sesion, 2); err != nil {
		return err
	}
	// Uno que venció sin respuesta y otro que no se aceptó.
	for _, x := range []struct{ sql, tratamiento string }{
		{`UPDATE dental.presupuesto SET fecha = $2::text::date - 50, vence = $2::text::date - 20 WHERE id = $1`, "Blanqueamiento"},
		{`UPDATE dental.presupuesto SET fecha = $2::text::date - 5, estado = 'rechazado', motivo_rechazo = 'Precio' WHERE id = $1`, "Prótesis removible"},
	} {
		id, err := CrearPresupuesto(e.tx, dominio.DatosPresupuesto{PacienteID: e.pacientes[10], EspecialistaID: e.especialistas[0], Descuento: "0", Inicial: "0",
			Lineas: []dominio.DatosLinea{e.linea(x.tratamiento, 0, "")}})
		if err != nil {
			return err
		}
		if _, err := e.tx.Ejecutar(x.sql, id, e.hoy); err != nil {
			return err
		}
	}
	for _, x := range []struct {
		paciente int
		aprobar  bool
		lineas   []dominio.DatosLinea
	}{
		{3, false, []dominio.DatosLinea{e.linea("Implante", 46, ""), e.linea("Corona", 46, "")}},
		{4, false, []dominio.DatosLinea{e.linea("Ortodoncia, instalación", 0, ""), e.linea("Ortodoncia, control mensual", 0, "")}},
		{7, true, []dominio.DatosLinea{e.linea("Extracción de muela del juicio", 48, ""), e.linea("Limpieza dental", 0, "")}},
	} {
		if _, err := CrearPresupuesto(e.tx, dominio.DatosPresupuesto{PacienteID: e.pacientes[x.paciente], EspecialistaID: e.especialistas[x.paciente%3], Descuento: "0", Inicial: "0",
			Aprobar: x.aprobar, Lineas: x.lineas}); err != nil {
			return err
		}
	}
	// Ortodoncia en cuotas, empezada hace tres meses y con una sin pagar.
	orto, err := CrearPresupuesto(e.tx, dominio.DatosPresupuesto{PacienteID: e.pacientes[9], EspecialistaID: e.especialistas[2], Descuento: "0", Aprobar: true,
		Cuotas: 18, Inicial: "1500", PrimeraCuota: sumarDias(e.hoy, -65), Lineas: []dominio.DatosLinea{e.linea("Ortodoncia, tratamiento completo", 0, "")}})
	if err != nil {
		return err
	}
	if _, err := e.tx.Ejecutar(`UPDATE dental.presupuesto SET fecha = $2::text::date - 95 WHERE id = $1`, orto, e.hoy); err != nil {
		return err
	}
	// Una paciente que no volvió a su control.
	if err := CambiarControl(e.tx, e.pacientes[6], sumarDias(e.hoy, -8)); err != nil {
		return err
	}
	for _, x := range []struct {
		monto, concepto string
		dias            int
	}{{"1500", "Inicial de ortodoncia", 95}, {"500", "Cuotas 1 y 2 de ortodoncia", 33}} {
		if err := e.dinero("pago", "transferencia", x.monto, e.pacientes[9], "", x.concepto, x.dias); err != nil {
			return err
		}
	}
	imagen, err := sdk.Valor[string](e.tx, `SELECT uuidv7()::text`)
	if err != nil {
		return err
	}
	_, err = AgregarArchivo(e.tx, lucia, sdk.Archivo{ID: imagen, Tamano: muestras.Tamano}, "image/png",
		dominio.DatosArchivo{Nombre: "Radiografía de ejemplo (dibujada)", Clase: "radiografia"}, true)
	return err
}

func (e *ejemplo) agenda() error {
	for _, x := range []struct {
		dia, inicio, minutos, paciente, especialista int
		motivo, estado                               string
	}{
		{0, 510, 45, 5, 0, "Limpieza dental", "atendida"}, {0, 570, 45, 0, 0, "Resina, pieza 26", "en_sala"}, {0, 630, 30, 1, 0, "Control", "confirmada"},
		{0, 540, 90, 3, 1, "Evaluación de implante", "confirmada"}, {0, 900, 60, 8, 1, "Prótesis removible", "programada"},
		{0, 600, 30, 9, 2, "Ortodoncia, control mensual", "confirmada"}, {0, 660, 30, 4, 2, "Ortodoncia, primera consulta", "programada"},
		{0, 960, 45, 2, 0, "Aplicación de flúor", "programada"}, {1, 540, 90, 0, 1, "Tratamiento de conducto, pieza 36", "programada"},
		{1, 600, 45, 11, 0, "Consulta y diagnóstico", "confirmada"}, {1, 900, 30, 9, 2, "Ortodoncia, control mensual", "programada"},
		{2, 570, 90, 7, 0, "Extracción de muela del juicio", "programada"}, {3, 660, 60, 8, 1, "Prótesis removible", "programada"},
		{-1, 540, 45, 7, 0, "Consulta y diagnóstico", "atendida"}, {-1, 660, 30, 6, 2, "Control", "no_asistio"}, {-2, 600, 60, 11, 1, "Limpieza dental", "atendida"},
	} {
		if _, err := e.tx.Ejecutar(`INSERT INTO dental.cita (paciente_id, especialista_id, fecha, inicio, minutos, motivo, estado, creado_por)
			VALUES ($1, $2, $3::text::date + $4::int, $5, $6, $7, $8, $9)`,
			e.pacientes[x.paciente], e.especialistas[x.especialista], e.hoy, x.dia, x.inicio, x.minutos, x.motivo, x.estado, e.tx.UsuarioID()); err != nil {
			return err
		}
	}
	_, err := e.tx.Ejecutar(`INSERT INTO dental.cita (paciente_id, especialista_id, fecha, inicio, minutos, motivo, estado, motivo_cancelacion, creado_por)
		VALUES ($1, $2, $3::text::date - 3, 600, 45, 'Limpieza dental', 'cancelada', 'Enfermedad', $4)`, e.pacientes[10], e.especialistas[0], e.hoy, e.tx.UsuarioID())
	return err
}

// turno deja una caja cerrada ayer y otra abierta hoy.
func (e *ejemplo) turno() error {
	ayer, err := AbrirCaja(e.tx, dominio.DatosApertura{Inicial: "100"}, "Recepción")
	if err != nil {
		return err
	}
	if err := e.dinero("pago", "efectivo", "100", e.pacientes[0], "", "A cuenta", 1); err != nil {
		return err
	}
	if _, err := CerrarCaja(e.tx, dominio.DatosCierre{Contado: "200", Retiro: "120"}); err != nil {
		return err
	}
	if _, err := e.tx.Ejecutar(`UPDATE dental.caja SET abierta_en = abierta_en - interval '1 day', cerrada_en = cerrada_en - interval '15 hours' WHERE id = $1`, ayer); err != nil {
		return err
	}
	if _, err := AbrirCaja(e.tx, dominio.DatosApertura{Inicial: "80"}, "Recepción"); err != nil {
		return err
	}
	if _, err := Atender(e.tx, e.pacientes[5], dominio.DatosAtencion{EspecialistaID: e.especialistas[0], Nota: "Limpieza completa. Encías sanas.",
		Adicionales: []dominio.DatosLinea{e.linea("Limpieza dental", 0, "")}}); err != nil {
		return err
	}
	if err := e.dinero("pago", "efectivo", "150", e.pacientes[5], "", "Limpieza dental", 0); err != nil {
		return err
	}
	return e.dinero("gasto", "efectivo", "35", "", "Insumos", "Agua y vasos", 0)
}
