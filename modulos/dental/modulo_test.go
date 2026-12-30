package dental

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

const otraPersona = "00000000-0000-7000-9000-000000000002"

// consultorio es una empresa lista para atender.
type consultorio struct {
	conformidad.Cliente
	t                                  *testing.T
	e                                  *conformidad.Entorno
	hoy, doctora, doctor, ana          string
	resina, limpieza, conducto, extrae string
}

func preparar(t *testing.T) consultorio {
	t.Helper()
	e := conformidad.Preparar(t, Nuevo())
	c := consultorio{Cliente: e.ClienteTotal(conformidad.EmpresaA), t: t, e: e}
	c.doctora = crear[dominio.Especialista](c, "/especialistas", dominio.DatosEspecialista{Nombre: "Ana", Color: 1, Comision: "40", Activo: true}).ID
	c.doctor = crear[dominio.Especialista](c, "/especialistas", dominio.DatosEspecialista{Nombre: "Luis", Color: 2, Activo: true}).ID
	c.Pedir("POST", "/tratamientos/habituales", nil).Exigir(204)
	c.Pedir("POST", "/tratamientos/habituales", nil).Exigir(204) // no se repiten
	b := conformidad.JSON[dominio.Base](c.Pedir("GET", "/base", nil).Exigir(200))
	if len(b.Tratamientos) != len(dominio.Habituales["general"]) {
		t.Fatalf("hay %d tratamientos, se esperaban %d", len(b.Tratamientos), len(dominio.Habituales["general"]))
	}
	c.hoy = b.Hoy
	for _, x := range b.Tratamientos {
		switch x.Nombre {
		case "Resina":
			c.resina = x.ID
		case "Limpieza dental":
			c.limpieza = x.ID
		case "Tratamiento de conducto":
			c.conducto = x.ID
		case "Extracción simple":
			c.extrae = x.ID
		}
	}
	c.ana = c.paciente("Paciente Uno")
	return c
}

func crear[T any](c consultorio, ruta string, d any) T {
	c.t.Helper()
	return conformidad.JSON[T](c.Pedir("POST", ruta, d).Exigir(201))
}

func (c consultorio) paciente(nombre string) string {
	return crear[dominio.Paciente](c, "/pacientes", dominio.DatosPaciente{Nombre: nombre, Activo: true}).ID
}

func (c consultorio) cuenta(id string) dominio.Cuenta {
	c.t.Helper()
	return conformidad.JSON[dominio.Cuenta](c.Pedir("GET", "/pacientes/"+id+"/cuenta", nil).Exigir(200))
}

func (c consultorio) clinica(id string) dominio.Clinica {
	c.t.Helper()
	return conformidad.JSON[dominio.Clinica](c.Pedir("GET", "/pacientes/"+id+"/clinica", nil).Exigir(200))
}

func (c consultorio) marcas(id string) string {
	var r []string
	for _, h := range c.clinica(id).Hallazgos {
		r = append(r, fmt.Sprintf("%d%s:%s", h.Pieza, h.Cara, h.Marca))
	}
	slices.Sort(r)
	return strings.Join(r, " ")
}

func (c consultorio) pagar(tipo, metodo, monto string, estado int) conformidad.Respuesta {
	c.t.Helper()
	return c.Pedir("POST", "/movimientos", dominio.DatosMovimiento{Tipo: tipo, Metodo: metodo, Monto: monto, PacienteID: c.ana}).Exigir(estado)
}

func igual(t *testing.T, que string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: %v, se esperaba %v", que, got, want)
	}
}

func pieza(n int) *int { return &n }

// El recorrido completo: marcar, presupuestar, atender, cobrar y cerrar.
func TestRecorridoDeUnPaciente(t *testing.T) {
	c := preparar(t)
	for _, h := range []dominio.DatosHallazgo{{Pieza: 16, Cara: "O", Marca: "caries"}, {Pieza: 16, Cara: "M", Marca: "caries"}, {Pieza: 36, Marca: "conducto"}} {
		c.Pedir("POST", "/pacientes/"+c.ana+"/hallazgos", h).Exigir(201)
	}
	p := crear[dominio.PresupuestoCompleto](c, "/presupuestos", dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Descuento: "10", Lineas: []dominio.DatosLinea{
		{TratamientoID: c.resina, Pieza: pieza(16), Caras: "OM", Precio: "199.99"}, {TratamientoID: c.conducto, Pieza: pieza(36), Precio: "500"}}})
	igual(t, "importe con descuento", p.Lineas[0].Importe, "179.99")
	igual(t, "total", p.Presupuesto.Total, "629.99")
	igual(t, "caras en orden", p.Lineas[0].Caras, "MO")

	// Un borrador todavía no se puede realizar ni debe nada.
	atencion := dominio.DatosAtencion{EspecialistaID: c.doctora, Hechas: []string{p.Lineas[0].ID}, Control: "2030-01-15"}
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", atencion).Exigir(409)
	igual(t, "por hacer en borrador", c.cuenta(c.ana).PorHacer, "0.00")
	c.Pedir("PUT", "/presupuestos/"+p.Presupuesto.ID+"/estado", dominio.Estado{Estado: "aprobado"}).Exigir(200)

	cita := crear[dominio.Cita](c, "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: c.hoy, Inicio: 600, Minutos: 45})
	atencion.CitaID = cita.ID
	atencion.Adicionales = []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "100"}}
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", atencion).Exigir(201)

	h := c.clinica(c.ana)
	igual(t, "lo hecho", strings.Join(h.Evoluciones[0].Hecho, "; "), "Resina, pieza 16 (MO); Limpieza dental")
	igual(t, "odontograma", c.marcas(c.ana), "16M:obturacion 16O:obturacion 36:conducto")
	igual(t, "pendientes", len(h.Pendientes), 1)
	igual(t, "cita", conformidad.JSON[dominio.Cita](c.Pedir("GET", "/citas/"+cita.ID, nil).Exigir(200)).Estado, "atendida")
	igual(t, "control", conformidad.JSON[dominio.Paciente](c.Pedir("GET", "/pacientes/"+c.ana, nil).Exigir(200)).ProximoControl, "2030-01-15")
	x := c.cuenta(c.ana)
	igual(t, "cuenta", []string{x.Aprobado, x.Realizado, x.Pagado, x.Saldo, x.PorHacer}, []string{"729.99", "279.99", "0.00", "279.99", "450.00"})

	// La misma cita no se registra dos veces.
	atencion.Hechas = nil
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", atencion).Exigir(409)

	c.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "50"}).Exigir(204)
	c.pagar("pago", "efectivo", "200", 201)
	c.pagar("pago", "qr", "79.99", 201)
	igual(t, "saldo", c.cuenta(c.ana).Saldo, "0.00")
	caja := conformidad.JSON[dominio.Caja](c.Pedir("PUT", "/caja/cerrar", dominio.DatosCierre{Contado: "245"}).Exigir(200))
	igual(t, "cierre", []string{caja.Entradas, caja.Otros, caja.Esperado, caja.Diferencia}, []string{"200.00", "79.99", "250.00", "-5.00"})

	r := conformidad.JSON[dominio.Reporte](c.Pedir("GET", "/reportes?desde="+c.hoy+"&hasta="+c.hoy, nil).Exigir(200))
	igual(t, "reporte", []string{r.Ingresos, r.Produccion, r.Aceptado}, []string{"279.99", "279.99", "629.99"})
	igual(t, "comisión", []string{r.Especialistas[0].Produccion, r.Especialistas[0].Pago}, []string{"279.99", "112.00"})
}

func TestAnularUnaAtencionDeshaceTodo(t *testing.T) {
	c := preparar(t)
	for _, h := range []dominio.DatosHallazgo{{Pieza: 38, Cara: "O", Marca: "caries"}, {Pieza: 38, Marca: "extraccion"}} {
		c.Pedir("POST", "/pacientes/"+c.ana+"/hallazgos", h).Exigir(201)
	}
	antes := c.marcas(c.ana)
	p := crear[dominio.PresupuestoCompleto](c, "/presupuestos", dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Aprobar: true,
		Lineas: []dominio.DatosLinea{{TratamientoID: c.extrae, Pieza: pieza(38), Precio: "150"}}})
	cita := crear[dominio.Cita](c, "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: c.hoy, Inicio: 600, Minutos: 45})
	atencion := dominio.DatosAtencion{CitaID: cita.ID, EspecialistaID: c.doctora, Nota: "Error", Hechas: []string{p.Lineas[0].ID},
		Adicionales: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "100"}}}
	id := crear[map[string]string](c, "/pacientes/"+c.ana+"/atenciones", atencion)["id"]
	igual(t, "al extraer se quitan las demás marcas", c.marcas(c.ana), "38:ausente")
	c.Pedir("PUT", "/citas/"+cita.ID+"/estado", dominio.Estado{Estado: "en_sala"}).Exigir(409)

	c.Pedir("PUT", "/evoluciones/"+id+"/anular", dominio.Motivo{}).Exigir(422)
	c.Pedir("PUT", "/evoluciones/"+id+"/anular", dominio.Motivo{Motivo: "Era otro paciente"}).Exigir(204)
	c.Pedir("PUT", "/evoluciones/"+id+"/anular", dominio.Motivo{Motivo: "Otra vez"}).Exigir(409)
	igual(t, "odontograma", c.marcas(c.ana), antes)
	x := c.cuenta(c.ana)
	igual(t, "cuenta", []string{x.Realizado, x.PorHacer}, []string{"0.00", "150.00"})
	h := c.clinica(c.ana)
	if len(h.Evoluciones) != 1 || h.Evoluciones[0].AnuladaEn == nil || len(h.Evoluciones[0].Hecho) != 2 {
		t.Errorf("la atención anulada debe conservarse: %+v", h.Evoluciones)
	}
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", atencion).Exigir(201) // la cita quedó en sala
}

func TestAgendaSinChoques(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: "2030-01-10", Inicio: 600, Minutos: 60}
	a := crear[dominio.Cita](c, "/citas", d)
	for _, x := range []struct{ inicio, minutos, estado int }{{630, 30, 422}, {570, 31, 422}, {590, 120, 422}, {660, 30, 201}, {540, 60, 201}, {1430, 30, 422}} {
		d.Inicio, d.Minutos = x.inicio, x.minutos
		c.Pedir("POST", "/citas", d).Exigir(x.estado)
	}
	d.Inicio, d.Minutos, d.EspecialistaID = 600, 60, c.doctor
	b := crear[dominio.Cita](c, "/citas", d)
	d.EspecialistaID = c.doctora
	c.Pedir("PUT", "/citas/"+b.ID, d).Exigir(422)

	// Una cancelada libera su hora, y no vuelve si ya se ocupó.
	c.Pedir("PUT", "/citas/"+a.ID+"/estado", dominio.Estado{Estado: "cancelada"}).Exigir(422) // sin motivo
	x := conformidad.JSON[dominio.Cita](c.Pedir("PUT", "/citas/"+a.ID+"/estado", dominio.Estado{Estado: "cancelada", Motivo: "Está de viaje"}).Exigir(200))
	igual(t, "motivo", x.MotivoCancelacion, "Está de viaje")
	c.Pedir("PUT", "/citas/"+b.ID, d).Exigir(200)
	c.Pedir("PUT", "/citas/"+a.ID+"/estado", dominio.Estado{Estado: "programada"}).Exigir(409)
	c.Pedir("PUT", "/citas/"+b.ID+"/estado", dominio.Estado{Estado: "inventado"}).Exigir(409)
	l := conformidad.JSON[[]dominio.Cita](c.Pedir("GET", "/citas?desde=2030-01-10&hasta=2030-01-10", nil).Exigir(200))
	igual(t, "citas del día", len(l), 4)
	c.Pedir("GET", "/citas?desde=2030-01-10&hasta=2031-01-10", nil).Exigir(400)
}

// ajustar guarda los ajustes del consultorio con un cambio.
func (c consultorio) ajustar(cambio func(*dominio.Ajustes)) {
	c.t.Helper()
	a := conformidad.JSON[dominio.Base](c.Pedir("GET", "/base", nil).Exigir(200)).Ajustes
	a.CodigoPais = "591" // sin guardar, lo propone la pantalla
	cambio(&a)
	c.Pedir("PUT", "/ajustes", a).Exigir(204)
}

func TestLaAgendaCuentaLosSillones(t *testing.T) {
	c := preparar(t)
	citar := func(quien string, inicio, minutos, estado int) {
		t.Helper()
		c.Pedir("POST", "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: quien, Fecha: "2030-01-10", Inicio: inicio, Minutos: minutos}).Exigir(estado)
	}
	tercero := crear[dominio.Especialista](c, "/especialistas", dominio.DatosEspecialista{Nombre: "Eva", Color: 3, Activo: true}).ID
	c.ajustar(func(a *dominio.Ajustes) { a.Sillones = 2 })
	citar(c.doctora, 600, 30, 201)
	citar(c.doctora, 630, 30, 201)
	citar(c.doctor, 600, 30, 201)
	citar(tercero, 615, 30, 422) // los dos ocupados a las 10:15
	citar(tercero, 630, 60, 201) // a las 10:30 solo hay uno
	citar(c.doctor, 640, 10, 422)
	c.ajustar(func(a *dominio.Ajustes) { a.Sillones = 0 })
	citar(c.doctor, 640, 10, 201) // sin control de sillones

	// Con un sillón, dos especialistas no reservan la misma hora a la vez.
	c.ajustar(func(a *dominio.Ajustes) { a.Sillones = 1 })
	estados := make([]int, 6)
	var grupo sync.WaitGroup
	for i := range estados {
		grupo.Go(func() {
			estados[i] = c.Pedir("POST", "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: []string{c.doctora, c.doctor, tercero}[i%3], Fecha: "2030-01-11", Inicio: 600, Minutos: 30}).Estado
		})
	}
	grupo.Wait()
	slices.Sort(estados)
	igual(t, "una sola se guarda", estados, []int{201, 422, 422, 422, 422, 422})
}

func TestPagoEnCuotas(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Aprobar: true, Cuotas: 3, Inicial: "100", PrimeraCuota: "2999-01-01",
		Lineas: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "1100"}}}
	for _, malo := range []func(*dominio.DatosPresupuesto){
		func(d *dominio.DatosPresupuesto) { d.Cuotas = 61 }, func(d *dominio.DatosPresupuesto) { d.Cuotas = -1 }, func(d *dominio.DatosPresupuesto) { d.PrimeraCuota = "" },
		func(d *dominio.DatosPresupuesto) { d.Inicial = "1100" }, func(d *dominio.DatosPresupuesto) { d.Inicial = "x" },
	} {
		x := d
		malo(&x)
		c.Pedir("POST", "/presupuestos", x).Exigir(422)
	}
	d.PrimeraCuota = "2200-01-31"
	futuro := crear[dominio.PresupuestoCompleto](c, "/presupuestos", d)
	igual(t, "cuota", []any{futuro.Presupuesto.Cuota, futuro.Presupuesto.Vencidas}, []any{"333.33", 0})
	igual(t, "al aprobar debe el inicial", c.cuenta(c.ana).Saldo, "100.00")
	// Atender no adelanta las cuotas.
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Hechas: []string{futuro.Lineas[0].ID}}).Exigir(201)
	x := c.cuenta(c.ana)
	igual(t, "atendido", []string{x.Realizado, x.Saldo}, []string{"1100.00", "100.00"})
	c.pagar("pago", "qr", "100", 201)
	igual(t, "al día", c.cuenta(c.ana).Saldo, "0.00")

	// Vence una cuota hoy; las tres vencidas suman el total exacto.
	d.PacienteID, d.PrimeraCuota = c.paciente("Con una vencida"), c.hoy
	crear[dominio.PresupuestoCompleto](c, "/presupuestos", d)
	igual(t, "una vencida", c.cuenta(d.PacienteID).Saldo, "433.33")
	d.PacienteID, d.PrimeraCuota = c.paciente("Con todas vencidas"), "2020-01-31"
	crear[dominio.PresupuestoCompleto](c, "/presupuestos", d)
	igual(t, "todas vencidas", c.cuenta(d.PacienteID).Saldo, "1100.00")
	igual(t, "por cobrar", conformidad.JSON[dominio.Inicio](c.Pedir("GET", "/inicio", nil).Exigir(200)).PorCobrar, "1533.33")
}

// La zona es la de la empresa, también en las cuentas y si cambia después.
func TestLaZonaEsLaDeLaEmpresa(t *testing.T) {
	c := preparar(t)
	zona := func() (z string) {
		t.Helper()
		if err := c.e.EnTx(conformidad.EmpresaA, func(tx sdk.Tx) (err error) {
			z, err = sdk.Valor[string](tx, `SELECT zona FROM dental.ajustes`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return z
	}
	if z := zona(); z != conformidad.EmpresaA.Zona {
		t.Errorf("zona: %q", z)
	}
	otra := conformidad.EmpresaA
	otra.Zona = "America/Mexico_City"
	c.e.ClienteTotal(otra).Pedir("POST", "/pacientes", dominio.DatosPaciente{Nombre: "Paciente Dos"}).Exigir(201)
	if z := zona(); z != otra.Zona {
		t.Errorf("no siguió a la empresa: %q", z)
	}
}

func TestDosPersonasNoReservanLaMismaHora(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: "2030-01-10", Inicio: 600, Minutos: 30}
	var grupo sync.WaitGroup
	estados := make([]int, 8)
	for i := range estados {
		grupo.Go(func() { estados[i] = c.Pedir("POST", "/citas", d).Estado })
	}
	grupo.Wait()
	slices.Sort(estados)
	igual(t, "una sola se guarda", estados, []int{201, 422, 422, 422, 422, 422, 422, 422})
}

func TestCajaYPagos(t *testing.T) {
	c := preparar(t)
	c.pagar("pago", "efectivo", "10", 409) // sin caja
	c.Pedir("PUT", "/caja/cerrar", dominio.DatosCierre{Contado: "0"}).Exigir(409)
	c.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "20"}).Exigir(204)
	c.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "20"}).Exigir(409)
	for _, monto := range []string{"0", "0.00", "-5", "1.234", "x", ""} {
		c.pagar("pago", "efectivo", monto, 422)
	}
	pago := conformidad.JSON[dominio.Movimiento](c.pagar("pago", "efectivo", "100", 201))
	igual(t, "adelanto", c.cuenta(c.ana).Saldo, "-100.00")
	c.pagar("devolucion", "qr", "100.01", 409) // más de lo pagado
	gasto := dominio.DatosMovimiento{Tipo: "gasto", Metodo: "efectivo", Monto: "120.01", Categoria: "Insumos", Concepto: "Guantes"}
	c.Pedir("POST", "/movimientos", gasto).Exigir(409) // no hay tanto efectivo
	gasto.Monto = "110"
	g := crear[dominio.Movimiento](c, "/movimientos", gasto)
	igual(t, "números seguidos, sin saltos", g.Numero, pago.Numero+1)
	c.Pedir("PUT", "/movimientos/"+pago.ID+"/anular", dominio.Motivo{Motivo: "Error"}).Exigir(409) // dejaría la caja en negativo
	c.Pedir("PUT", "/movimientos/"+g.ID+"/anular", dominio.Motivo{Motivo: "Error"}).Exigir(204)
	c.Pedir("PUT", "/movimientos/"+pago.ID+"/anular", dominio.Motivo{Motivo: "Error"}).Exigir(204)
	c.Pedir("PUT", "/movimientos/"+pago.ID+"/anular", dominio.Motivo{Motivo: "Error"}).Exigir(409)
	igual(t, "anulado no cuenta", c.cuenta(c.ana).Pagado, "0.00")

	otro := conformidad.JSON[dominio.Movimiento](c.pagar("pago", "qr", "30", 201))
	c.Pedir("PUT", "/caja/cerrar", dominio.DatosCierre{Contado: "20"}).Exigir(200)
	c.Pedir("PUT", "/movimientos/"+otro.ID+"/anular", dominio.Motivo{Motivo: "Tarde"}).Exigir(409)
	c.pagar("devolucion", "transferencia", "30", 201) // con finanzas, sin caja

	// Cada persona tiene su caja, y no toca la de otra.
	b := c.e.Cliente(conformidad.EmpresaA, "dental.ver", "dental.cobrar").Como(otraPersona)
	d := dominio.DatosMovimiento{Tipo: "pago", Metodo: "qr", Monto: "5", PacienteID: c.ana}
	b.Pedir("POST", "/movimientos", d).Exigir(409)
	b.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "0"}).Exigir(204)
	m := conformidad.JSON[dominio.Movimiento](b.Pedir("POST", "/movimientos", d).Exigir(201))
	c.e.Cliente(conformidad.EmpresaA, "dental.cobrar").Pedir("PUT", "/movimientos/"+m.ID+"/anular", dominio.Motivo{Motivo: "Ajeno"}).Exigir(409)
	b.Pedir("GET", "/movimientos/"+g.ID, nil).Exigir(404) // los gastos son de finanzas
	b.Pedir("GET", "/movimientos/"+m.ID, nil).Exigir(200)
}

func TestEstadosDeUnPresupuesto(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Lineas: []dominio.DatosLinea{
		{TratamientoID: c.limpieza, Precio: "100"}, {TratamientoID: c.resina, Pieza: pieza(11), Precio: "50"}}}
	p := crear[dominio.PresupuestoCompleto](c, "/presupuestos", d)
	ruta := "/presupuestos/" + p.Presupuesto.ID
	estado := func(e string, codigo int) {
		t.Helper()
		c.Pedir("PUT", ruta+"/estado", dominio.Estado{Estado: e}).Exigir(codigo)
	}
	estado("cerrado", 409)
	estado("rechazado", 200)
	c.Pedir("PUT", ruta, d).Exigir(409)
	estado("borrador", 200)
	d.Descuento, d.Aprobar = "50", true
	p = conformidad.JSON[dominio.PresupuestoCompleto](c.Pedir("PUT", ruta, d).Exigir(200))
	igual(t, "modificado", []string{p.Presupuesto.Estado, p.Presupuesto.Total}, []string{"aprobado", "75.00"})
	c.Pedir("PUT", ruta, d).Exigir(409) // aprobado, ya no cambia
	estado("cerrado", 409)              // nada hecho
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctor, Hechas: []string{p.Lineas[0].ID}}).Exigir(201)
	estado("borrador", 409)
	estado("cerrado", 200)
	x := c.cuenta(c.ana)
	igual(t, "cerrado debe solo lo hecho", []string{x.Saldo, x.PorHacer}, []string{"50.00", "0.00"})

	for _, malo := range []dominio.DatosPresupuesto{
		{PacienteID: c.ana, EspecialistaID: c.doctora},
		{PacienteID: c.ana, EspecialistaID: c.doctora, Lineas: []dominio.DatosLinea{{TratamientoID: c.resina, Pieza: pieza(19), Precio: "1"}}},
		{PacienteID: c.ana, EspecialistaID: c.doctora, Lineas: []dominio.DatosLinea{{TratamientoID: "x", Precio: "1"}}},
		{PacienteID: c.ana, EspecialistaID: c.doctora, Descuento: "101", Lineas: d.Lineas},
		{PacienteID: c.doctora, EspecialistaID: c.doctora, Lineas: d.Lineas},
	} {
		c.Pedir("POST", "/presupuestos", malo).Exigir(422)
	}
}

func TestLoClinicoTieneSuPermiso(t *testing.T) {
	c := preparar(t)
	c.Pedir("PUT", "/pacientes/"+c.ana+"/antecedentes", dominio.Antecedentes{Alergias: "Penicilina", Condiciones: []string{"Diabetes"}}).Exigir(204)
	c.Pedir("PUT", "/pacientes/"+c.ana+"/antecedentes", dominio.Antecedentes{Condiciones: []string{"Inventada"}}).Exigir(422)
	recepcion := c.e.Cliente(conformidad.EmpresaA, "dental.ver", "dental.agendar", "dental.presupuestar", "dental.cobrar")
	recepcion.Pedir("GET", "/pacientes/"+c.ana+"/clinica", nil).Exigir(403)
	if r := recepcion.Pedir("GET", "/pacientes/"+c.ana, nil).Exigir(200); strings.Contains(string(r.Cuerpo), "Penicilina") {
		t.Error("recepción ve los antecedentes")
	}
	i := conformidad.JSON[dominio.Inicio](c.e.Cliente(conformidad.EmpresaA, "dental.ver").Pedir("GET", "/inicio", nil).Exigir(200))
	if i.Finanzas != nil || i.PorCobrar != "" {
		t.Error("el inicio muestra dinero a quien no puede verlo")
	}
}

func TestPacientes(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosPaciente{Nombre: "Paciente Dos", Documento: "77", Telefono: "70000000", Nacimiento: "2000-02-30", Activo: true}
	c.Pedir("POST", "/pacientes", d).Exigir(422)
	d.Nacimiento = "2000-02-29"
	p := crear[dominio.Paciente](c, "/pacientes", d)
	if p.Edad == nil || *p.Edad < 26 {
		t.Errorf("edad: %v", p.Edad)
	}
	c.Pedir("POST", "/pacientes", d).Exigir(422) // mismo documento
	c.paciente("Sin documento")                  // sin documento sí se repite
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Adicionales: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "10"}}}).Exigir(201)
	for q, n := range map[string]int{"": 3, "?q=dos": 1, "?q=7000": 1, "?q=%25": 0, "?filtro=deben": 1, "?filtro=archivados": 0, "?filtro=control": 0} {
		igual(t, "lista "+q, len(conformidad.JSON[sdk.Pagina[dominio.Paciente]](c.Pedir("GET", "/pacientes"+q, nil).Exigir(200)).Items), n)
		igual(t, "total "+q, conformidad.JSON[map[string]int](c.Pedir("GET", "/pacientes/total"+q, nil).Exigir(200))["total"], n)
	}
	d.Activo = false
	c.Pedir("PUT", "/pacientes/"+p.ID, d).Exigir(200)
	igual(t, "archivados", len(conformidad.JSON[sdk.Pagina[dominio.Paciente]](c.Pedir("GET", "/pacientes?filtro=archivados", nil).Exigir(200)).Items), 1)
	c.Pedir("PUT", "/pacientes/"+c.ana+"/control", dominio.Fecha{Fecha: c.hoy}).Exigir(204)
	igual(t, "por llamar", len(conformidad.JSON[dominio.Inicio](c.Pedir("GET", "/inicio", nil).Exigir(200)).Controles), 1)
}

func TestArchivos(t *testing.T) {
	c := preparar(t)
	ruta := "/pacientes/" + c.ana + "/archivos?nombre=placa.png&clase=radiografia&pieza=16"
	png := []byte("\x89PNG\r\n\x1a\n contenido")
	a := conformidad.JSON[dominio.Archivo](c.Pedir("POST", ruta, png).Exigir(201))
	igual(t, "pieza", *a.Pieza, 16)
	c.Pedir("POST", ruta+"9", png).Exigir(422)
	igual(t, "contenido", string(c.Pedir("GET", "/archivos/"+a.ID, nil).Exigir(200).Cuerpo), string(png))
	usado := c.e.EspacioUsado()
	c.Pedir("POST", ruta, []byte("<svg onload=alert(1)>")).Exigir(400)
	c.Pedir("POST", "/pacientes/"+c.ana+"/archivos?nombre=x&clase=otra", png).Exigir(422)
	c.Pedir("POST", "/pacientes/"+c.doctora+"/archivos?nombre=x&clase=foto", png).Exigir(404)
	igual(t, "sin archivos sueltos", c.e.EspacioUsado(), usado)
	c.Pedir("DELETE", "/archivos/"+a.ID, nil).Exigir(204)
	igual(t, "espacio al borrar", c.e.EspacioUsado(), 0)
}

func TestOtraEmpresaNoSeMezcla(t *testing.T) {
	c := preparar(t)
	b := c.e.ClienteTotal(conformidad.EmpresaB)
	b.Pedir("POST", "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: c.hoy, Inicio: 600, Minutos: 30}).Exigir(422)
	b.Pedir("POST", "/pacientes/"+c.ana+"/hallazgos", dominio.DatosHallazgo{Pieza: 11, Marca: "corona"}).Exigir(404)
	b.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Nota: "x"}).Exigir(404)
	b.Pedir("PUT", "/pacientes/"+c.ana+"/antecedentes", dominio.Antecedentes{}).Exigir(404)
	b.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "0"}).Exigir(204)
	b.Pedir("POST", "/movimientos", dominio.DatosMovimiento{Tipo: "pago", Metodo: "qr", Monto: "1", PacienteID: c.ana}).Exigir(422)
}

// Un conducto en dos sesiones: la primera avanza sin cobrarse, la segunda lo termina.
func TestTratamientoEnVariasSesiones(t *testing.T) {
	c := preparar(t)
	c.Pedir("POST", "/pacientes/"+c.ana+"/hallazgos", dominio.DatosHallazgo{Pieza: 36, Marca: "conducto"}).Exigir(201)
	p := crear[dominio.PresupuestoCompleto](c, "/presupuestos", dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Aprobar: true,
		Lineas: []dominio.DatosLinea{{TratamientoID: c.conducto, Pieza: pieza(36), Precio: "500"}}})
	linea := p.Lineas[0].ID
	ruta := "/pacientes/" + c.ana + "/atenciones"
	c.Pedir("POST", ruta, dominio.DatosAtencion{EspecialistaID: c.doctora, Hechas: []string{linea}, Avances: []string{linea}}).Exigir(422)
	id := crear[map[string]string](c, ruta, dominio.DatosAtencion{EspecialistaID: c.doctora, Avances: []string{linea}})["id"]
	h := c.clinica(c.ana)
	igual(t, "historia", h.Evoluciones[0].Hecho, "[Tratamiento de conducto, pieza 36: sesión 1, sigue en otra]")
	igual(t, "sesiones", h.Pendientes[0].Sesiones, 1)
	igual(t, "sigue marcado", c.marcas(c.ana), "36:conducto")
	igual(t, "todavía no debe", c.cuenta(c.ana).Saldo, "0.00")
	igual(t, "lo marcado queda en la historia", fmt.Sprint(h.Marcado), fmt.Sprintf("[{%s conducto [36]}]", c.hoy))
	c.Pedir("PUT", "/evoluciones/"+id+"/anular", dominio.Motivo{Motivo: "Error"}).Exigir(204)
	igual(t, "anulada no cuenta", c.clinica(c.ana).Pendientes[0].Sesiones, 0)
	c.Pedir("POST", ruta, dominio.DatosAtencion{EspecialistaID: c.doctora, Hechas: []string{linea}}).Exigir(201)
	igual(t, "terminado", c.marcas(c.ana), "36:endodoncia")
	c.Pedir("POST", ruta, dominio.DatosAtencion{EspecialistaID: c.doctora, Avances: []string{linea}}).Exigir(409)
	// La línea de otro paciente no se toca.
	c.Pedir("POST", "/pacientes/"+c.paciente("Otro")+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Avances: []string{linea}}).Exigir(409)
}

func TestPresupuestoQueVence(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Lineas: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "100"}}}
	p := crear[dominio.PresupuestoCompleto](c, "/presupuestos", d).Presupuesto
	igual(t, "vale 30 días", p.Vencido, false)
	if err := c.e.EnTx(conformidad.EmpresaA, func(tx sdk.Tx) error {
		_, err := tx.Ejecutar(`UPDATE dental.presupuesto SET vence = $1::text::date - 1`, c.hoy)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	c.ajustar(func(a *dominio.Ajustes) { a.Validez = 0 })
	otro := crear[dominio.PresupuestoCompleto](c, "/presupuestos", d).Presupuesto
	igual(t, "sin plazo", []any{otro.Vence, otro.Vencido}, []any{"", false})
	for estado, n := range map[string]int{"vencido": 1, "borrador": 1, "": 2, "rechazado": 0} {
		igual(t, "lista "+estado, len(conformidad.JSON[sdk.Pagina[dominio.Presupuesto]](c.Pedir("GET", "/presupuestos?estado="+estado, nil).Exigir(200)).Items), n)
		igual(t, "total "+estado, conformidad.JSON[map[string]int](c.Pedir("GET", "/presupuestos/total?estado="+estado, nil).Exigir(200))["total"], n)
	}
	c.ajustar(func(a *dominio.Ajustes) { a.Validez = 15 })
	estado := func(e, motivo string) dominio.Presupuesto {
		t.Helper()
		return conformidad.JSON[dominio.PresupuestoCompleto](c.Pedir("PUT", "/presupuestos/"+p.ID+"/estado", dominio.Estado{Estado: e, Motivo: motivo}).Exigir(200)).Presupuesto
	}
	igual(t, "motivo", estado("rechazado", "Precio").MotivoRechazo, "Precio")
	r := conformidad.JSON[dominio.Reporte](c.Pedir("GET", "/reportes?desde="+c.hoy+"&hasta="+c.hoy, nil).Exigir(200))
	igual(t, "respuestas", []any{r.Respuestas, r.Rechazos}, "[{0 1 1 0} [{Precio 1 }]]")
	x := estado("borrador", "")
	igual(t, "vuelve a valer", []any{x.Vencido, x.Vence > c.hoy, x.MotivoRechazo}, []any{false, true, ""})
}

// Los pagos cubren primero lo que ya se debe, del más antiguo al más nuevo.
func TestSaldoDeCadaPresupuesto(t *testing.T) {
	c := preparar(t)
	d := dominio.DatosPresupuesto{PacienteID: c.ana, EspecialistaID: c.doctora, Aprobar: true, Cuotas: 3, Inicial: "100", PrimeraCuota: "2200-01-31",
		Lineas: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "1000"}}}
	crear[dominio.PresupuestoCompleto](c, "/presupuestos", d)
	d.Cuotas = 0
	d.Lineas[0].Precio = "80"
	crear[dominio.PresupuestoCompleto](c, "/presupuestos", d) // aprobado y sin hacer
	c.Pedir("POST", "/pacientes/"+c.ana+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Adicionales: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: "50"}}}).Exigir(201)
	reparto := func(want string) {
		t.Helper()
		var r []string
		for _, p := range c.cuenta(c.ana).Presupuestos { // el más nuevo primero
			r = append(r, p.Pagado+"/"+p.Falta)
		}
		igual(t, "reparto", strings.Join(r, " "), want)
	}
	reparto("0.00/50.00 0.00/80.00 0.00/1000.00")
	c.pagar("pago", "qr", "120", 201)
	reparto("20.00/30.00 0.00/80.00 100.00/900.00")
	c.pagar("pago", "qr", "40", 201)
	reparto("50.00/0.00 0.00/80.00 110.00/890.00")
	x := conformidad.JSON[dominio.Movimiento](c.pagar("pago", "qr", "950", 201))
	igual(t, "saldo en el recibo", x.Saldo, "-960.00")
	reparto("50.00/0.00 60.00/20.00 1000.00/0.00")
}

func TestPorCobrar(t *testing.T) {
	c := preparar(t)
	for i, x := range []string{"Debe poco", "Debe más"} {
		c.Pedir("POST", "/pacientes/"+c.paciente(x)+"/atenciones", dominio.DatosAtencion{EspecialistaID: c.doctora, Adicionales: []dominio.DatosLinea{{TratamientoID: c.limpieza, Precio: fmt.Sprint(100 * (i + 1))}}}).Exigir(201)
	}
	c.pagar("pago", "qr", "30", 201) // un adelanto no resta de lo que deben otros
	r := conformidad.JSON[dominio.PorCobrar](c.Pedir("GET", "/por-cobrar", nil).Exigir(200))
	igual(t, "por cobrar", []any{r.Total, r.Pacientes, r.CobradoHoy, r.Deudores[0].Nombre, r.Deudores[0].UltimoPago}, []any{"300.00", 2, "30.00", "Debe más", ""})
}

func TestCerrarDejandoCambio(t *testing.T) {
	c := preparar(t)
	c.Pedir("POST", "/caja", dominio.DatosApertura{Inicial: "300"}).Exigir(204)
	c.Pedir("PUT", "/caja/cerrar", dominio.DatosCierre{Contado: "300", Retiro: "300.01"}).Exigir(422)
	x := conformidad.JSON[dominio.Caja](c.Pedir("PUT", "/caja/cerrar", dominio.DatosCierre{Contado: "300", Retiro: "220"}).Exigir(200))
	igual(t, "queda", []string{x.Diferencia, x.Queda}, []string{"0.00", "80.00"})
	igual(t, "propone empezar con eso", conformidad.JSON[dominio.MiCaja](c.Pedir("GET", "/caja", nil).Exigir(200)).Quedo, "80.00")
}

func TestReportesDeAgendaYBalance(t *testing.T) {
	c := preparar(t)
	c.ajustar(func(a *dominio.Ajustes) { a.Sillones, a.Abre, a.Cierra = 2, 480, 720 })
	citar := func(fecha string, inicio, minutos int) string {
		return crear[dominio.Cita](c, "/citas", dominio.DatosCita{PacienteID: c.ana, EspecialistaID: c.doctora, Fecha: fecha, Inicio: inicio, Minutos: minutos}).ID
	}
	citar("2030-01-07", 450, 60) // lunes: media hora antes de abrir y media dentro
	citar("2030-01-07", 570, 60) // de 9:30 a 10:30
	cancelada := citar("2030-01-08", 600, 60)
	c.Pedir("PUT", "/citas/"+cancelada+"/estado", dominio.Estado{Estado: "cancelada", Motivo: "Enfermedad"}).Exigir(200)
	r := conformidad.JSON[dominio.Reporte](c.Pedir("GET", "/reportes?desde=2030-01-07&hasta=2030-01-13", nil).Exigir(200))
	igual(t, "ocupación", r.Ocupacion, "{19 2 [{1 8 25} {1 9 25} {1 10 25} {1 11 0}]}")
	igual(t, "cancelaciones", r.Cancelaciones, "[{Enfermedad 1 }]")
	igual(t, "días", len(r.Dias), 7)
	igual(t, "días de un año", len(conformidad.JSON[dominio.Reporte](c.Pedir("GET", "/reportes?desde=2030-01-01&hasta=2030-12-31", nil).Exigir(200)).Dias), 0)

	c.pagar("pago", "qr", "100", 201)
	c.Pedir("POST", "/gastos", dominio.DatosMovimiento{Tipo: "gasto", Metodo: "qr", Monto: "30", Categoria: "Insumos", Concepto: "Guantes"}).Exigir(201)
	anio, mes := c.hoy[:4], strings.TrimLeft(c.hoy[5:7], "0")
	b := conformidad.JSON[dominio.Balance](c.Pedir("GET", "/reportes/balance?anio="+anio, nil).Exigir(200))
	igual(t, "balance", b, fmt.Sprintf("{0.00 [{%s gasto Insumos 30.00} {%s pago  100.00}]}", mes, mes))
	igual(t, "año siguiente", conformidad.JSON[dominio.Balance](c.Pedir("GET", "/reportes/balance?anio=2199", nil).Exigir(200)).Inicial, "70.00")
	c.Pedir("GET", "/reportes/balance", nil).Exigir(400)
	s := conformidad.JSON[dominio.ResumenMovimientos](c.Pedir("GET", "/movimientos/resumen", nil).Exigir(200))
	igual(t, "resumen", s, "{100.00 30.00 70.00}")
	s = conformidad.JSON[dominio.ResumenMovimientos](c.Pedir("GET", "/movimientos/resumen?categoria=Insumos", nil).Exigir(200))
	igual(t, "resumen de una categoría", s, "{0.00 30.00 -30.00}")
}
