package crm

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

type (
	mapa    = map[string]any
	cliente = conformidad.Cliente
	fallo   struct {
		Error struct {
			Codigo string
			Campos map[string]string
		}
	}
)

const (
	idAna  = "00000000-0000-7000-9000-000000000001" // el de conformidad.Cliente
	idBeto = "00000000-0000-7000-9000-000000000002"
	idCaro = "00000000-0000-7000-9000-000000000003"
	nadie  = "00000000-0000-7000-8000-000000000000"
)

func dia(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly) }

// equipo prepara a Ana, que dirige, y a Beto y Caro, que venden.
func equipo(t *testing.T) (e *conformidad.Entorno, ana, beto, caro cliente) {
	e = conformidad.Preparar(t, Nuevo())
	ana = e.ClienteTotal(conformidad.EmpresaA)
	vende := e.Cliente(conformidad.EmpresaA, "crm.ver", "crm.editar")
	beto, caro = vende.Como(idBeto), vende.Como(idCaro)
	for _, c := range []cliente{ana, beto, caro} {
		c.Pedir("POST", "/entrada", nil).Exigir(200)
	}
	return e, ana, beto, caro
}

func nuevo(t *testing.T, c cliente, ruta string, d any) string {
	t.Helper()
	return conformidad.JSON[struct{ ID string }](c.Pedir("POST", ruta, d).Exigir(201)).ID
}

func traer[T any](t *testing.T, c cliente, ruta string) T {
	t.Helper()
	return conformidad.JSON[T](c.Pedir("GET", ruta, nil).Exigir(200))
}

func campos(t *testing.T, r conformidad.Respuesta) map[string]string {
	t.Helper()
	return conformidad.JSON[fallo](r.Exigir(422)).Error.Campos
}

func venta(titulo string) mapa {
	return mapa{"titulo": titulo, "monto": "100", "cliente": mapa{"nuevo": mapa{"nombre": "Cliente de " + titulo}}}
}

func verVenta(t *testing.T, c cliente, id string) dominio.FichaOportunidad {
	t.Helper()
	return traer[dominio.FichaOportunidad](t, c, "/oportunidades/"+id)
}

func TestPrimeraEntrada(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	c := e.ClienteTotal(conformidad.EmpresaA)
	// Varias personas a la vez no duplican las etapas.
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			if r := c.Como(fmt.Sprintf("00000000-0000-7000-9000-00000000001%d", i)).Pedir("POST", "/entrada", nil); r.Estado != 200 {
				t.Errorf("entrada: %d %s", r.Estado, r.Cuerpo)
			}
		})
	}
	wg.Wait()
	b := traer[dominio.Base](t, c, "/base") // las 6 y la persona fija de las pruebas
	if len(b.Etapas) != 4 || len(b.Equipo) != 7 || b.Etapas[0].Nombre != "Por contactar" {
		t.Errorf("base inesperada: %+v", b)
	}
	// También funciona si lo primero que llega es una venta, sin haber entrado.
	otra := e.ClienteTotal(conformidad.EmpresaB)
	if o := verVenta(t, otra, nuevo(t, otra, "/oportunidades", venta("X"))).Oportunidad; o.Etapa != "Por contactar" || o.Responsable != idAna {
		t.Errorf("venta inesperada: %+v", o)
	}
}

func TestVentaDePrincipioAFin(t *testing.T) {
	e, ana, _, _ := equipo(t)
	b := traer[dominio.Base](t, ana, "/base")
	id := nuevo(t, ana, "/oportunidades", mapa{"titulo": " Máquina ", "monto": "1500,5", "cierre_previsto": dia(5),
		"cliente": mapa{"nuevo": mapa{"nombre": "Ana Quispe", "telefono": "+591 70000001"}}})
	ruta := "/oportunidades/" + id
	if o := verVenta(t, ana, id).Oportunidad; o.Titulo != "Máquina" || o.Monto != "1500.50" || o.Contacto != "Ana Quispe" || o.Estado != "abierta" || *o.CierrePrevisto != dia(5) {
		t.Fatalf("venta inesperada: %+v", o)
	}

	ana.Pedir("PUT", ruta+"/etapa", mapa{"etapa_id": b.Etapas[2].ID}).Exigir(204)
	ana.Pedir("PUT", ruta+"/etapa", mapa{"etapa_id": b.Etapas[2].ID}).Exigir(204) // repetir no anota otra vez
	ana.Pedir("PUT", ruta+"/etapa", mapa{"etapa_id": nadie}).Exigir(422)
	ana.Pedir("PUT", ruta, mapa{"titulo": "Máquina grande", "monto": "", "etapa_id": b.Etapas[3].ID}).Exigir(204)

	if c := campos(t, ana.Pedir("POST", ruta+"/cierre", mapa{"estado": "perdida", "motivo": "porque sí", "fecha": dia(9)})); c["motivo"] == "" || c["fecha"] == "" {
		t.Errorf("campos: %v", c)
	}
	ana.Pedir("POST", ruta+"/cierre", mapa{"estado": "perdida", "motivo": "Precio", "fecha": dia(0)}).Exigir(204)
	ana.Pedir("POST", ruta+"/cierre", mapa{"estado": "ganada", "fecha": dia(0)}).Exigir(409)
	ana.Pedir("PUT", ruta, mapa{"titulo": "Otra"}).Exigir(409)
	if o := verVenta(t, ana, id).Oportunidad; o.Estado != "perdida" || o.Motivo != "Precio" || *o.CerradaEl != dia(0) || o.Titulo != "Máquina grande" || o.Monto != "0.00" {
		t.Errorf("no se cerró bien: %+v", o)
	}
	ana.Pedir("PUT", ruta+"/etapa", mapa{"etapa_id": b.Etapas[3].ID}).Exigir(204) // reabrir en la misma etapa
	f := verVenta(t, ana, id)
	if f.Oportunidad.Estado != "abierta" || f.Oportunidad.Motivo != "" || f.Oportunidad.CerradaEl != nil {
		t.Errorf("no se reabrió: %+v", f.Oportunidad)
	}
	var historia []string
	for _, s := range slices.Backward(f.Historia) {
		historia = append(historia, s.Texto)
	}
	want := []string{"Pasó de «Por contactar» a «Cotización enviada»", "Pasó de «Cotización enviada» a «En negociación»", "Venta perdida: Precio", "Reabrió la venta en «En negociación»"}
	if !slices.Equal(historia, want) {
		t.Errorf("historia: %q", historia)
	}

	contacto := f.Oportunidad.ContactoID
	ana.Pedir("DELETE", "/contactos/"+contacto, nil).Exigir(409)
	ana.Pedir("DELETE", ruta, nil).Exigir(204)
	ana.Pedir("DELETE", "/contactos/"+contacto, nil).Exigir(204)
	ana.Pedir("GET", ruta, nil).Exigir(404)
	if got := e.Acciones(conformidad.EmpresaA); !slices.Equal(got[len(got)-3:], []string{"venta.movida", "venta.eliminada", "contacto.eliminado"}) || got[0] != "venta.creada" {
		t.Errorf("auditoría: %v", got)
	}
}

func TestVentaRechazaDatosMalos(t *testing.T) {
	_, ana, _, _ := equipo(t)
	c := campos(t, ana.Pedir("POST", "/oportunidades", mapa{"monto": "-1", "cierre_previsto": "2026-02-30", "cliente": mapa{"nuevo": mapa{"telefono": "hola", "correo": "x"}}}))
	for _, k := range []string{"titulo", "monto", "cierre_previsto", "nuevo_nombre", "nuevo_telefono", "nuevo_correo"} {
		if c[k] == "" {
			t.Errorf("falta el error de %s: %v", k, c)
		}
	}
	for _, elegido := range []string{"", "x", nadie} {
		if c := campos(t, ana.Pedir("POST", "/oportunidades", mapa{"titulo": "A", "cliente": mapa{"contacto_id": elegido}})); c["contacto_id"] == "" {
			t.Errorf("cliente %q: %v", elegido, c)
		}
	}
	// Si algo falla después, el cliente nuevo tampoco se guarda.
	d := venta("A")
	d["etapa_id"] = nadie
	ana.Pedir("POST", "/oportunidades", d).Exigir(422)
	if l := traer[sdk.Pagina[dominio.Contacto]](t, ana, "/contactos"); len(l.Items) != 0 {
		t.Errorf("quedaron clientes sueltos: %+v", l.Items)
	}
}

// Cada quien ve lo suyo, y quien dirige ve todo.
func TestQuienVeQue(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	v := nuevo(t, beto, "/oportunidades", venta("De Beto"))
	contacto := verVenta(t, beto, v).Oportunidad.ContactoID
	q := nuevo(t, beto, "/oportunidades/"+v+"/cotizaciones", cotizacion())
	tarea := nuevo(t, beto, "/tareas", mapa{"titulo": "Llamar", "tipo": "llamada", "vence": dia(0), "vinculo": mapa{"oportunidad_id": v}})
	nuevo(t, beto, "/seguimientos", mapa{"tipo": "nota", "texto": "Secreto de la venta", "vinculo": mapa{"oportunidad_id": v}})
	nuevo(t, beto, "/seguimientos", mapa{"tipo": "nota", "texto": "Del cliente", "vinculo": mapa{"contacto_id": contacto}})

	for _, r := range []struct {
		metodo, ruta string
		cuerpo       any
	}{
		{"GET", "/oportunidades/" + v, nil},
		{"PUT", "/oportunidades/" + v, mapa{"titulo": "Robada"}},
		{"PUT", "/oportunidades/" + v + "/etapa", mapa{"etapa_id": traer[dominio.Base](t, caro, "/base").Etapas[1].ID}},
		{"POST", "/oportunidades/" + v + "/cierre", mapa{"estado": "ganada", "fecha": dia(0)}},
		{"POST", "/oportunidades/" + v + "/cotizaciones", cotizacion()},
		{"GET", "/cotizaciones/" + q, nil},
		{"PUT", "/cotizaciones/" + q, cotizacion()},
		{"PUT", "/cotizaciones/" + q + "/estado", mapa{"estado": "aceptada", "fecha": dia(0)}},
		{"PUT", "/tareas/" + tarea + "/hecha", mapa{"hecha": true}},
		{"DELETE", "/tareas/" + tarea, nil},
		{"POST", "/tareas", mapa{"titulo": "X", "tipo": "tarea", "vence": dia(0), "vinculo": mapa{"oportunidad_id": v}}},
		{"POST", "/seguimientos", mapa{"tipo": "nota", "texto": "X", "vinculo": mapa{"oportunidad_id": v}}},
	} {
		caro.Pedir(r.metodo, r.ruta, r.cuerpo).Exigir(404)
	}
	caro.Pedir("DELETE", "/oportunidades/"+v, nil).Exigir(403)
	caro.Pedir("GET", "/equipo", nil).Exigir(403)

	for nombre, x := range map[string]struct {
		c              cliente
		ventas, tareas int
		notas          []string
	}{
		"Ana":  {ana, 1, 1, []string{"Del cliente", "Secreto de la venta"}},
		"Beto": {beto, 1, 1, []string{"Del cliente", "Secreto de la venta"}},
		"Caro": {caro, 0, 0, []string{"Del cliente"}},
	} {
		f := traer[dominio.FichaContacto](t, x.c, "/contactos/"+contacto)
		var notas []string
		for _, s := range f.Historia {
			notas = append(notas, s.Texto)
		}
		if len(f.Oportunidades) != x.ventas || len(f.Tareas) != x.tareas || !slices.Equal(notas, x.notas) {
			t.Errorf("%s ve %d ventas, %d tareas y %q", nombre, len(f.Oportunidades), len(f.Tareas), notas)
		}
		r := traer[dominio.Resumen](t, x.c, "/resumen")
		tb := traer[dominio.Tablero](t, x.c, "/oportunidades/tablero")
		n := traer[map[string]int](t, x.c, "/oportunidades/total")["total"]
		if r.Abiertas != x.ventas || len(r.Tareas) != x.tareas || len(tb.Oportunidades) != x.ventas || len(tb.Columnas) != x.ventas || n != x.ventas {
			t.Errorf("%s: resumen %+v, tablero %+v, total %d", nombre, r, tb, n)
		}
	}
	// Pedir lo de otra persona no lo muestra.
	if n := traer[map[string]int](t, caro, "/oportunidades/total?responsable="+idBeto)["total"]; n != 0 {
		t.Errorf("Caro cuenta %d ventas de Beto", n)
	}

	// La tarea de una venta ajena se ve si es para una, sin el título de la venta.
	suya := nuevo(t, ana, "/tareas", mapa{"titulo": "Apoyar", "tipo": "tarea", "vence": dia(0), "responsable": idCaro, "vinculo": mapa{"oportunidad_id": v}})
	l := traer[sdk.Pagina[dominio.Tarea]](t, caro, "/tareas?ver=hoy").Items
	if len(l) != 1 || l[0].ID != suya || l[0].Oportunidad != nil || l[0].Contacto == nil {
		t.Errorf("tareas de Caro: %+v", l)
	}
}

func TestSoloQuienDirigeAsigna(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	d := venta("A")
	d["responsable"] = idCaro
	if c := campos(t, beto.Pedir("POST", "/oportunidades", d)); c["responsable"] == "" {
		t.Errorf("campos: %v", c)
	}
	v := nuevo(t, ana, "/oportunidades", d)
	beto.Pedir("GET", "/oportunidades/"+v, nil).Exigir(404)

	ana.Pedir("PUT", "/equipo/"+idCaro, mapa{"meta": "500", "activo": false}).Exigir(204)
	ana.Pedir("POST", "/oportunidades", d).Exigir(422)                                // inactiva
	ana.Pedir("PUT", "/oportunidades/"+v, mapa{"titulo": "Con su dueña"}).Exigir(204) // conserva a quien la tenía
	if o := verVenta(t, ana, v).Oportunidad; o.Responsable != idCaro {
		t.Errorf("cambió de responsable: %+v", o)
	}
	d["responsable"] = nadie
	ana.Pedir("POST", "/oportunidades", d).Exigir(422)
	ana.Pedir("PUT", "/equipo/"+nadie, mapa{"meta": "1", "activo": true}).Exigir(404)
}

func cotizacion() mapa {
	return mapa{"fecha": dia(0), "vence": dia(10), "descuento": "10", "lineas": []mapa{
		{"descripcion": "Café", "cantidad": "3", "precio": "33.33"},
		{"descripcion": "Envío", "cantidad": "0.5", "precio": "0.25"}, // 0.125 se redondea a 0.13
	}}
}

func TestCotizaciones(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	v := nuevo(t, beto, "/oportunidades", venta("A"))
	ruta := "/oportunidades/" + v + "/cotizaciones"
	uno, dos := nuevo(t, beto, ruta, cotizacion()), nuevo(t, beto, ruta, cotizacion())
	q := traer[dominio.Cotizacion](t, beto, "/cotizaciones/"+uno)
	if q.Numero != 1 || q.Subtotal != "100.12" || q.Total != "90.11" || q.Estado != "borrador" || len(q.Lineas) != 2 || q.Lineas[0].Descripcion != "Café" || !q.Abierta {
		t.Fatalf("cotización inesperada: %+v", q)
	}
	for nombre, cambio := range map[string]mapa{
		"lineas":    {"lineas": []mapa{}},
		"descuento": {"descuento": "101"},
		"vence":     {"vence": dia(-3)},
		"fecha":     {"fecha": ""},
	} {
		d := cotizacion()
		for k, x := range cambio {
			d[k] = x
		}
		if c := campos(t, beto.Pedir("POST", ruta, d)); c[nombre] == "" {
			t.Errorf("%s: %v", nombre, c)
		}
	}
	for _, l := range []mapa{
		{"descripcion": "", "cantidad": "1", "precio": "1"},
		{"descripcion": "A", "cantidad": "0", "precio": "1"},
		{"descripcion": "A", "cantidad": "1", "precio": "x"},
		{"descripcion": "A", "cantidad": "999999", "precio": "999999999"},
	} {
		d := cotizacion()
		d["lineas"] = []mapa{l}
		if c := campos(t, beto.Pedir("POST", ruta, d)); c["lineas"] == "" {
			t.Errorf("línea %v: %v", l, c)
		}
	}

	d := cotizacion()
	d["descuento"] = ""
	beto.Pedir("PUT", "/cotizaciones/"+dos, d).Exigir(204)
	estado := func(id, e string, espera int) {
		t.Helper()
		beto.Pedir("PUT", "/cotizaciones/"+id+"/estado", mapa{"estado": e, "fecha": dia(0)}).Exigir(espera)
	}
	estado(uno, "rechazada", 204)
	estado(uno, "aceptada", 409)
	beto.Pedir("PUT", "/cotizaciones/"+uno, cotizacion()).Exigir(409)
	estado(dos, "borrador", 422)
	estado(dos, "enviada", 204)
	estado(dos, "aceptada", 204)
	if o := verVenta(t, beto, v).Oportunidad; o.Estado != "ganada" || o.Monto != "100.12" || *o.CerradaEl != dia(0) {
		t.Errorf("aceptar no ganó la venta: %+v", o)
	}
	beto.Pedir("POST", ruta, cotizacion()).Exigir(409)
	// Reabrir la venta deja cotizar otra vez, sin dos aceptadas.
	beto.Pedir("PUT", "/oportunidades/"+v+"/etapa", mapa{"etapa_id": traer[dominio.Base](t, ana, "/base").Etapas[0].ID}).Exigir(204)
	if q := traer[dominio.Cotizacion](t, beto, "/cotizaciones/"+dos); q.Estado != "enviada" {
		t.Errorf("sigue %s", q.Estado)
	}
	tres := nuevo(t, beto, ruta, cotizacion())
	if q := traer[dominio.Cotizacion](t, beto, "/cotizaciones/"+tres); q.Numero != 3 {
		t.Errorf("número %d: las rechazadas por error no deben gastar números", q.Numero)
	}
	estado(tres, "aceptada", 204)
}

func TestNumerosSeguidosConVariasPersonas(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	var wg sync.WaitGroup
	for i := range 15 {
		c := []cliente{ana, beto, caro}[i%3]
		wg.Go(func() {
			if r := c.Pedir("POST", "/casos", mapa{"asunto": "X", "prioridad": "normal", "cliente": mapa{"nuevo": mapa{"nombre": "N"}}}); r.Estado != 201 {
				t.Errorf("caso: %d %s", r.Estado, r.Cuerpo)
			}
		})
	}
	wg.Wait()
	var numeros []int
	for _, c := range traer[sdk.Pagina[dominio.Caso]](t, ana, "/casos").Items {
		numeros = append(numeros, c.Numero)
	}
	slices.Sort(numeros)
	if len(numeros) != 15 || numeros[0] != 1 || numeros[14] != 15 || len(slices.Compact(numeros)) != 15 {
		t.Errorf("números: %v", numeros)
	}
}

func TestCasos(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	id := nuevo(t, caro, "/casos", mapa{"asunto": "No enciende", "prioridad": "alta", "cliente": mapa{"nuevo": mapa{"nombre": "Luis"}}})
	ruta := "/casos/" + id
	ver := func(c cliente) dominio.Caso { return traer[dominio.FichaCaso](t, c, ruta).Caso }
	if c := ver(beto); c.Numero != 1 || c.Estado != "nuevo" || c.Responsable != nil {
		t.Errorf("la cola no muestra bien el caso: %+v", c)
	}
	if n := traer[dominio.Resumen](t, beto, "/resumen?responsable="+idBeto); n.CasosEnCola != 1 || n.CasosAbiertos != 0 {
		t.Errorf("resumen: %+v", n)
	}
	beto.Pedir("PUT", ruta+"/estado", mapa{"estado": "en_curso"}).Exigir(204)
	if c := ver(beto); c.Responsable == nil || *c.Responsable != idBeto {
		t.Errorf("no quedó a cargo de Beto: %+v", c)
	}
	caro.Pedir("PUT", ruta+"/estado", mapa{"estado": "en_curso"}).Exigir(409) // llegó tarde
	caro.Pedir("GET", ruta, nil).Exigir(404)
	beto.Pedir("PUT", ruta, mapa{"asunto": "No enciende", "prioridad": "alta", "responsable": idCaro}).Exigir(422)
	beto.Pedir("PUT", ruta+"/estado", mapa{"estado": "resuelto"}).Exigir(204)
	if c := ver(ana); c.Estado != "resuelto" || c.ResueltoEn == nil {
		t.Errorf("no se resolvió: %+v", c)
	}
	beto.Pedir("PUT", ruta+"/estado", mapa{"estado": "esperando"}).Exigir(204)
	if c := ver(beto); c.ResueltoEn != nil {
		t.Errorf("reabierto pero con fecha de resuelto: %+v", c)
	}
	beto.Pedir("PUT", ruta, mapa{"asunto": "No enciende", "prioridad": "baja", "responsable": ""}).Exigir(204) // de vuelta a la cola
	for q, n := range map[string]int{"": 1, "?ver=cola": 1, "?ver=abiertos": 1, "?ver=resueltos": 0, "?q=luis": 1, "?q=%231": 1, "?q=nada": 0, "?ver=cola&responsable=" + idCaro: 1} {
		if l := traer[sdk.Pagina[dominio.Caso]](t, caro, "/casos"+q); len(l.Items) != n {
			t.Errorf("%q: %d casos, se esperaban %d", q, len(l.Items), n)
		}
	}
	caro.Pedir("GET", "/casos?ver=otra", nil).Exigir(400)
	ana.Pedir("DELETE", ruta, nil).Exigir(204)
}

func TestTareas(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	v := nuevo(t, beto, "/oportunidades", venta("A"))
	crear := func(titulo, vence, hora string, vinculo mapa) string {
		return nuevo(t, beto, "/tareas", mapa{"titulo": titulo, "tipo": "llamada", "vence": vence, "hora": hora, "vinculo": vinculo})
	}
	crear("tarde", dia(0), "16:00", mapa{})
	crear("temprano", dia(0), "09:30", mapa{})
	crear("mañana", dia(1), "", mapa{})
	x := crear("atrasada", dia(-3), "", mapa{"oportunidad_id": v})
	if o := verVenta(t, beto, v).Oportunidad; o.Proxima == nil || *o.Proxima != dia(-3) {
		t.Errorf("próxima tarea: %v", o.Proxima)
	}
	titulos := func(ver string) (r []string) {
		url := "/tareas?limite=1&hoy=" + dia(0) + "&ver=" + ver
		for sigue := ""; ; {
			l := traer[sdk.Pagina[dominio.Tarea]](t, beto, url+sigue)
			for _, x := range l.Items {
				r = append(r, x.Titulo)
			}
			if l.Siguiente == nil || len(r) > 9 {
				break
			}
			sigue = "&despues=" + *l.Siguiente
		}
		if n := traer[map[string]int](t, beto, "/tareas/total?hoy="+dia(0)+"&ver="+ver)["total"]; n != len(r) {
			t.Errorf("total de %q: %d, pero hay %d", ver, n, len(r))
		}
		return r
	}
	for ver, want := range map[string][]string{"hoy": {"atrasada", "temprano", "tarde"}, "proximas": {"mañana"}, "": {"atrasada", "temprano", "tarde", "mañana"}, "hechas": nil} {
		if got := titulos(ver); !slices.Equal(got, want) {
			t.Errorf("%q: %v, se esperaba %v", ver, got, want)
		}
	}
	if r := traer[dominio.Resumen](t, beto, "/resumen?hoy="+dia(0)); r.TareasHoy != 2 || r.Atrasadas != 1 || len(r.SinPaso) != 0 {
		t.Errorf("resumen: %+v", r)
	}

	beto.Pedir("PUT", "/tareas/"+x+"/hecha", mapa{"hecha": true, "resultado": "Quiere dos"}).Exigir(204)
	beto.Pedir("PUT", "/tareas/"+x+"/hecha", mapa{"hecha": true}).Exigir(204) // dos clics no la anotan dos veces
	if f := verVenta(t, beto, v); len(f.Tareas) != 0 || len(f.Historia) != 1 || f.Historia[0].Texto != "atrasada\nQuiere dos" || f.Historia[0].Tipo != "llamada" || f.Historia[0].Propia {
		t.Errorf("ficha: %+v", f)
	}
	beto.Pedir("DELETE", "/seguimientos/"+verVenta(t, beto, v).Historia[0].ID, nil).Exigir(404)
	beto.Pedir("PUT", "/tareas/"+x, mapa{"titulo": "B", "tipo": "tarea", "vence": dia(0)}).Exigir(409)
	if got := titulos("hechas"); !slices.Equal(got, []string{"atrasada"}) {
		t.Errorf("hechas: %v", got)
	}
	if r := traer[dominio.Resumen](t, beto, "/resumen"); len(r.SinPaso) != 1 {
		t.Errorf("la venta quedó sin próximo paso y no se avisa: %+v", r.SinPaso)
	}
	beto.Pedir("PUT", "/tareas/"+x+"/hecha", mapa{"hecha": false}).Exigir(204)
	if f := verVenta(t, beto, v); len(f.Tareas) != 1 || len(f.Historia) != 0 {
		t.Errorf("no se deshizo: %+v", f)
	}
	beto.Pedir("PUT", "/tareas/"+x, mapa{"titulo": "B", "tipo": "tarea", "vence": dia(2), "hora": "25:00"}).Exigir(422)
	beto.Pedir("PUT", "/tareas/"+x, mapa{"titulo": "B", "tipo": "tarea", "vence": dia(2), "hora": "08:00"}).Exigir(204)
	beto.Pedir("POST", "/tareas", mapa{"titulo": "B", "tipo": "tarea", "vence": dia(2), "vinculo": mapa{"oportunidad_id": v, "caso_id": v}}).Exigir(400)
	beto.Pedir("DELETE", "/tareas/"+x, nil).Exigir(204)

	if l := traer[[]dominio.Tarea](t, ana, "/tareas/agenda?desde="+dia(0)+"&hasta="+dia(1)); len(l) != 3 {
		t.Errorf("agenda: %+v", l)
	}
	if l := traer[[]dominio.Tarea](t, caro, "/tareas/agenda?desde="+dia(0)+"&hasta="+dia(1)); len(l) != 0 {
		t.Errorf("agenda ajena: %+v", l)
	}
	ana.Pedir("GET", "/tareas/agenda?desde="+dia(0)+"&hasta="+dia(100), nil).Exigir(400)
}

func TestNotas(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	c := conformidad.JSON[dominio.Contacto](beto.Pedir("POST", "/contactos", mapa{"nombre": "Luis"}).Exigir(201)).ID
	n := nuevo(t, beto, "/seguimientos", mapa{"tipo": "nota", "texto": "Hola", "vinculo": mapa{"contacto_id": c}})
	if h := traer[dominio.FichaContacto](t, beto, "/contactos/"+c).Historia; len(h) != 1 || !h[0].Propia || h[0].Autor != "Otra persona" {
		t.Errorf("historia: %+v", h)
	}
	ana.Pedir("DELETE", "/seguimientos/"+n, nil).Exigir(404) // no es suya
	beto.Pedir("DELETE", "/seguimientos/"+n, nil).Exigir(204)
	beto.Pedir("POST", "/seguimientos", mapa{"tipo": "nota", "texto": "Hola"}).Exigir(400)
	beto.Pedir("POST", "/seguimientos", mapa{"tipo": "cambio", "texto": "Venta ganada", "vinculo": mapa{"contacto_id": c}}).Exigir(422)
}

func TestTraspaso(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	v, cerrada := nuevo(t, beto, "/oportunidades", venta("A")), nuevo(t, beto, "/oportunidades", venta("B"))
	beto.Pedir("POST", "/oportunidades/"+cerrada+"/cierre", mapa{"estado": "ganada", "fecha": dia(0)}).Exigir(204)
	nuevo(t, beto, "/tareas", mapa{"titulo": "Llamar", "tipo": "llamada", "vence": dia(-1), "vinculo": mapa{"oportunidad_id": v}})
	nuevo(t, beto, "/casos", mapa{"asunto": "X", "prioridad": "normal", "responsable": idBeto, "cliente": mapa{"nuevo": mapa{"nombre": "N"}}})

	carga := func(id string) dominio.Carga {
		l := traer[[]dominio.Carga](t, ana, "/equipo?hoy="+dia(0))
		return l[slices.IndexFunc(l, func(x dominio.Carga) bool { return x.ID == id })]
	}
	if b := carga(idBeto); b.Abiertas != 1 || b.MontoAbierto != "100.00" || b.GanadoMes != "100.00" || b.Tareas != 1 || b.Atrasadas != 1 || b.Casos != 1 {
		t.Errorf("carga: %+v", b)
	}
	beto.Pedir("POST", "/equipo/"+idBeto+"/traspaso", mapa{"a": idCaro}).Exigir(403)
	for _, a := range []string{"", idBeto, nadie} {
		ana.Pedir("POST", "/equipo/"+idBeto+"/traspaso", mapa{"a": a}).Exigir(422)
	}
	ana.Pedir("POST", "/equipo/"+nadie+"/traspaso", mapa{"a": idCaro}).Exigir(404)
	if n := conformidad.JSON[map[string]int](ana.Pedir("POST", "/equipo/"+idBeto+"/traspaso", mapa{"a": idCaro}).Exigir(200))["movidos"]; n != 3 {
		t.Errorf("se movieron %d cosas, se esperaban 3", n)
	}
	verVenta(t, caro, v)
	verVenta(t, beto, cerrada) // lo ganado sigue siendo suyo
	if b, c := carga(idBeto), carga(idCaro); b.Abiertas+b.Tareas+b.Casos != 0 || b.GanadoMes != "100.00" || c.Abiertas+c.Tareas+c.Casos != 3 {
		t.Errorf("después: %+v y %+v", b, c)
	}
}

// Se puede asignar a alguien de la empresa que todavía no abrió el CRM.
func TestElEquipoEsElDeLaEmpresa(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	beto := e.ClienteTotal(conformidad.EmpresaA).Como(idBeto)
	b := conformidad.JSON[dominio.Base](beto.Pedir("POST", "/entrada", nil).Exigir(200))
	if len(b.Equipo) != 2 { // él y la persona fija de las pruebas
		t.Fatalf("equipo: %+v", b.Equipo)
	}
	d := venta("Para Ana")
	d["responsable"] = idAna
	nuevo(t, beto, "/oportunidades", d)
}

func TestAjustes(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	e := traer[dominio.Base](t, ana, "/base").Etapas
	nuevo(t, beto, "/oportunidades", venta("A")) // en la primera etapa
	beto.Pedir("PUT", "/ajustes", mapa{}).Exigir(403)
	guardar := func(etapas ...mapa) conformidad.Respuesta {
		return ana.Pedir("PUT", "/ajustes", mapa{"etapas": etapas})
	}
	etapa := func(id, nombre string) mapa { return mapa{"id": id, "nombre": nombre, "probabilidad": 50} }
	for caso, r := range map[string]conformidad.Respuesta{
		"sin etapas": guardar(), "repetidas": guardar(etapa("", "Uno"), etapa("", "uno")),
		"sin nombre": guardar(etapa("", " ")), "quita una con ventas": guardar(etapa(e[1].ID, "Uno")),
	} {
		if c := campos(t, r); c["etapas"] == "" {
			t.Errorf("%s: %v", caso, c)
		}
	}
	guardar(etapa(nadie, "Uno")).Exigir(404)
	b := conformidad.JSON[dominio.Base](guardar(etapa("", "Nueva"), etapa(e[2].ID, "Dos"), etapa(e[0].ID, "Tres")).Exigir(200))
	if len(b.Etapas) != 3 || b.Etapas[0].Nombre != "Nueva" || b.Etapas[2].ID != e[0].ID || b.Etapas[2].Nombre != "Tres" {
		t.Errorf("ajustes: %+v", b)
	}
}

func TestReporteYPronostico(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	etapas := traer[dominio.Base](t, ana, "/base").Etapas
	vender := func(c cliente, monto, estado, motivo, fecha string) {
		d := venta("V")
		d["monto"], d["etapa_id"] = monto, etapas[1].ID // 30 %
		id := nuevo(t, c, "/oportunidades", d)
		if estado != "" {
			c.Pedir("POST", "/oportunidades/"+id+"/cierre", mapa{"estado": estado, "motivo": motivo, "fecha": fecha}).Exigir(204)
		}
	}
	// Un mes fijo, para que la prueba no dependa del día en que corre.
	vender(ana, "200", "ganada", "", "2026-03-01")
	vender(ana, "50", "perdida", "Precio", "2026-03-10")
	vender(beto, "300.50", "ganada", "", "2026-03-31")
	vender(beto, "999", "ganada", "", "2026-04-01")
	vender(beto, "1000", "", "", "")
	ana.Pedir("PUT", "/equipo/"+idBeto, mapa{"meta": "600", "activo": true}).Exigir(204)

	r := traer[dominio.Reporte](t, ana, "/reporte?desde=2026-02-01&hasta=2026-03-31")
	if r.Ganadas != 2 || r.Perdidas != 1 || r.Monto != "500.50" || r.MontoPerdido != "50.00" {
		t.Errorf("reporte: %+v", r)
	}
	if len(r.Meses) != 2 || r.Meses[0].Monto != "0" || r.Meses[1].Mes != "2026-03" || r.Meses[1].Monto != "500.50" || r.Meses[1].Cantidad != 2 {
		t.Errorf("meses: %+v", r.Meses)
	}
	if len(r.Personas) != 2 || r.Personas[0].Monto != "300.50" || len(r.Motivos) != 1 || r.Motivos[0].Nombre != "Precio" || r.Origenes[0].Nombre != "Sin dato" {
		t.Errorf("grupos: %+v %+v %+v", r.Personas, r.Motivos, r.Origenes)
	}
	if r := traer[dominio.Reporte](t, beto, "/reporte?desde=2026-02-01&hasta=2026-03-31"); r.Ganadas != 1 || len(r.Personas) != 1 {
		t.Errorf("Beto ve de más: %+v", r)
	}
	s := traer[dominio.Resumen](t, ana, "/resumen?hoy=2026-04-15")
	if len(s.Meses) != 6 || s.Meses[5].Mes != "2026-04" || s.Meses[5].Monto != "999.00" || s.Pronostico != "300.00" || s.MontoAbierto != "1000.00" || s.Meta != "600.00" {
		t.Errorf("resumen: %+v", s)
	}
	if s := traer[dominio.Resumen](t, ana, "/resumen?hoy=2026-04-15&responsable="+idAna); s.Meta != "0.00" || s.Abiertas != 0 {
		t.Errorf("solo Ana: %+v", s)
	}
	ana.Pedir("GET", "/reporte?desde=2020-01-01&hasta=2026-01-01", nil).Exigir(400)
	ana.Pedir("GET", "/reporte?desde=2026-02-01&hasta=2026-01-01", nil).Exigir(400)
	ana.Pedir("GET", "/resumen?hoy=ayer", nil).Exigir(400)
}

func TestBuscarContactos(t *testing.T) {
	_, ana, _, _ := equipo(t)
	for _, d := range []mapa{{"nombre": "Ana Quispe", "empresa": "Café Altura", "telefono": "+591 700-00 001"}, {"nombre": "Bruno 100%", "correo": "Bruno@Sol.example"}, {"nombre": "Carla"}} {
		ana.Pedir("POST", "/contactos", d).Exigir(201)
	}
	for q, n := range map[string]int{"": 3, "quispe": 1, "ALTURA": 1, "70000001": 1, "%2B591+70000": 1, "bruno%40sol": 1, "%25": 1, "_": 0, "999": 0} {
		if l := traer[sdk.Pagina[dominio.Contacto]](t, ana, "/contactos?q="+q); len(l.Items) != n {
			t.Errorf("%q: %d, se esperaban %d", q, len(l.Items), n)
		}
		if got := traer[map[string]int](t, ana, "/contactos/total?q="+q)["total"]; got != n {
			t.Errorf("total %q: %d, se esperaba %d", q, got, n)
		}
	}
	id := traer[sdk.Pagina[dominio.Contacto]](t, ana, "/contactos?q=carla").Items[0].ID
	ana.Pedir("PUT", "/contactos/"+id, mapa{"nombre": "Carla", "origen": "Marte"}).Exigir(422)
	ana.Pedir("PUT", "/contactos/"+id, mapa{"nombre": "Carla Paz", "origen": "WhatsApp"}).Exigir(204)
	ana.Pedir("DELETE", "/contactos/"+id, nil).Exigir(204)
}

func TestConsultaNoCambiaNada(t *testing.T) {
	e, ana, _, _ := equipo(t)
	v := nuevo(t, ana, "/oportunidades", venta("A"))
	mira := e.Cliente(conformidad.EmpresaA, "crm.ver", "crm.equipo").Como(idCaro)
	verVenta(t, mira, v)
	for _, r := range [][2]string{{"PUT", "/oportunidades/" + v}, {"POST", "/oportunidades"}, {"POST", "/contactos"}, {"POST", "/casos"}, {"POST", "/tareas"}, {"DELETE", "/oportunidades/" + v}, {"PUT", "/ajustes"}} {
		mira.Pedir(r[0], r[1], mapa{}).Exigir(403)
	}
	// Los textos largos se rechazan antes de llegar a la base.
	d := venta(strings.Repeat("a", 161))
	ana.Pedir("POST", "/oportunidades", d).Exigir(422)
}

// La empresa B no puede colgar nada de los datos de la A.
func TestEntreEmpresas(t *testing.T) {
	e, ana, _, _ := equipo(t)
	b := e.ClienteTotal(conformidad.EmpresaB)
	b.Pedir("POST", "/entrada", nil).Exigir(200)
	v := nuevo(t, ana, "/oportunidades", venta("A"))
	contacto := verVenta(t, ana, v).Oportunidad.ContactoID
	etapa := traer[dominio.Base](t, ana, "/base").Etapas[0].ID
	b.Pedir("POST", "/oportunidades", mapa{"titulo": "X", "cliente": mapa{"contacto_id": contacto}}).Exigir(422)
	d := venta("X")
	d["etapa_id"] = etapa
	b.Pedir("POST", "/oportunidades", d).Exigir(422)
	d = venta("X")
	d["responsable"] = idBeto
	b.Pedir("POST", "/oportunidades", d).Exigir(422)
	b.Pedir("POST", "/tareas", mapa{"titulo": "X", "tipo": "tarea", "vence": dia(0), "vinculo": mapa{"contacto_id": contacto}}).Exigir(404)
	b.Pedir("POST", "/seguimientos", mapa{"tipo": "nota", "texto": "X", "vinculo": mapa{"oportunidad_id": v}}).Exigir(404)
	b.Pedir("PUT", "/oportunidades/"+v+"/etapa", mapa{"etapa_id": etapa}).Exigir(404)
	b.Pedir("PUT", "/ajustes", mapa{"etapas": []mapa{{"id": etapa, "nombre": "X", "probabilidad": 1}}}).Exigir(404)
}

func TestPorResponder(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	crear := func(titulo string, cliente mapa) string {
		return nuevo(t, beto, "/oportunidades", mapa{"titulo": titulo, "espera": true, "cliente": cliente})
	}
	uno := crear("A", mapa{"nuevo": mapa{"nombre": "Eva"}})
	eva := verVenta(t, beto, uno).Oportunidad.ContactoID
	esperan := func(c cliente) int {
		t.Helper()
		n := traer[dominio.Resumen](t, c, "/resumen").Esperan
		if l := traer[sdk.Pagina[dominio.Oportunidad]](t, c, "/oportunidades?estado=espera"); len(l.Items) != n {
			t.Errorf("la lista tiene %d y el resumen %d", len(l.Items), n)
		}
		return n
	}
	exigir := func(caso string, n int) {
		t.Helper()
		if got := esperan(beto); got != n {
			t.Errorf("%s: esperan %d, se esperaban %d", caso, got, n)
		}
	}
	nota := func(tipo string, vinculo mapa) {
		t.Helper()
		nuevo(t, beto, "/seguimientos", mapa{"tipo": tipo, "texto": "Hola", "vinculo": vinculo})
	}
	otraVez := func(id string) {
		t.Helper()
		beto.Pedir("PUT", "/oportunidades/"+id+"/espera", mapa{"espera": true}).Exigir(204)
	}
	if exigir("al crearla", 1); esperan(ana) != 1 || esperan(caro) != 0 {
		t.Error("lo ven quien dirige y su responsable, nadie más")
	}
	nota("nota", mapa{"oportunidad_id": uno})
	exigir("una nota no responde", 1)
	nota("mensaje", mapa{"oportunidad_id": uno})
	exigir("un mensaje sí", 0)

	otraVez(uno)
	otraVez(uno)
	caso := nuevo(t, beto, "/casos", mapa{"asunto": "X", "prioridad": "normal", "cliente": mapa{"contacto_id": eva}})
	nota("mensaje", mapa{"caso_id": caso})
	exigir("hablar de un caso no responde a la venta", 1)
	nota("llamada", mapa{"contacto_id": eva})
	exigir("hablar con el cliente sí", 0)

	otraVez(uno)
	tarea := nuevo(t, beto, "/tareas", mapa{"titulo": "Llamar", "tipo": "llamada", "vence": dia(0), "vinculo": mapa{"oportunidad_id": uno}})
	beto.Pedir("PUT", "/tareas/"+tarea+"/hecha", mapa{"hecha": true}).Exigir(204)
	exigir("terminar una llamada", 0)
	otraVez(uno)
	beto.Pedir("PUT", "/oportunidades/"+uno+"/espera", mapa{"espera": false}).Exigir(204)
	exigir("a mano", 0)
	otraVez(uno)
	caro.Pedir("PUT", "/oportunidades/"+uno+"/espera", mapa{"espera": false}).Exigir(404)
	beto.Pedir("POST", "/oportunidades/"+uno+"/cierre", mapa{"estado": "ganada", "fecha": dia(0)}).Exigir(204)
	exigir("cerrar", 0)
	beto.Pedir("PUT", "/oportunidades/"+uno+"/espera", mapa{"espera": true}).Exigir(409)

	hoy := "?desde=" + dia(-1) + "&hasta=" + dia(1)
	if r := traer[dominio.Reporte](t, ana, "/reporte"+hoy); r.Respondidas != 1 || r.MinutosRespuesta != 0 {
		t.Errorf("respuestas: %d en %d minutos", r.Respondidas, r.MinutosRespuesta)
	}
}

func TestRecordatorioDeCotizacion(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	enviar := func(id, estado string) {
		t.Helper()
		beto.Pedir("PUT", "/cotizaciones/"+id+"/estado", mapa{"estado": estado, "fecha": dia(0)}).Exigir(204)
	}
	v := nuevo(t, beto, "/oportunidades", venta("A"))
	cotizar := "/oportunidades/" + v + "/cotizaciones"
	uno, dos := nuevo(t, beto, cotizar, cotizacion()), nuevo(t, beto, cotizar, cotizacion())
	enviar(uno, "enviada")
	enviar(uno, "enviada") // repetir no agenda dos veces
	if l := verVenta(t, beto, v).Tareas; len(l) != 1 || l[0].Vence != dia(3) || l[0].Titulo != "Preguntar por la cotización 0001" || l[0].Responsable != idBeto {
		t.Fatalf("recordatorio: %+v", l)
	}
	enviar(dos, "enviada")
	if l := verVenta(t, beto, v).Tareas; len(l) != 1 {
		t.Errorf("ya había algo que hacer antes: %+v", l)
	}
	enviar(uno, "rechazada")
	if l := verVenta(t, beto, v).Tareas; len(l) != 0 {
		t.Errorf("queda el de la rechazada: %+v", l)
	}
	tres := nuevo(t, beto, cotizar, cotizacion())
	enviar(tres, "enviada")
	nuevo(t, beto, "/tareas", mapa{"titulo": "Mía", "tipo": "tarea", "vence": dia(1), "vinculo": mapa{"oportunidad_id": v}})
	enviar(tres, "aceptada")
	if l := verVenta(t, beto, v).Tareas; len(l) != 1 || l[0].Titulo != "Mía" {
		t.Errorf("al ganar solo se quita el recordatorio del sistema: %+v", l)
	}
	// Se puede apagar.
	b := traer[dominio.Base](t, ana, "/base")
	ana.Pedir("PUT", "/ajustes", mapa{"dias_cotizacion": 0, "etapas": b.Etapas}).Exigir(200)
	v = nuevo(t, beto, "/oportunidades", venta("B"))
	enviar(nuevo(t, beto, "/oportunidades/"+v+"/cotizaciones", cotizacion()), "enviada")
	if l := verVenta(t, beto, v).Tareas; len(l) != 0 {
		t.Errorf("apagado, pero agendó: %+v", l)
	}
}

func TestClientesQueDejaronDeComprar(t *testing.T) {
	_, ana, beto, caro := equipo(t)
	vender := func(c cliente, contacto mapa, hace int, monto string) string {
		id := nuevo(t, c, "/oportunidades", mapa{"titulo": "V", "monto": monto, "cliente": contacto})
		c.Pedir("POST", "/oportunidades/"+id+"/cierre", mapa{"estado": "ganada", "fecha": dia(-hace)}).Exigir(204)
		return verVenta(t, c, id).Oportunidad.ContactoID
	}
	nombre := func(n string) mapa { return mapa{"nuevo": mapa{"nombre": n}} }
	eva := vender(beto, nombre("Eva"), 200, "10")
	vender(beto, mapa{"contacto_id": eva}, 91, "5.50")
	vender(beto, nombre("Reciente"), 89, "99")
	vuelto := vender(beto, nombre("Compró con Caro"), 300, "99")
	vender(caro, mapa{"contacto_id": vuelto}, 2, "1")
	abierto := vender(beto, nombre("Con venta abierta"), 300, "99")
	nuevo(t, caro, "/oportunidades", mapa{"titulo": "W", "cliente": mapa{"contacto_id": abierto}})

	l := traer[[]dominio.Inactivo](t, beto, "/contactos/inactivos")
	if len(l) != 1 || l[0].Nombre != "Eva" || l[0].Compras != 2 || l[0].Comprado != "15.50" || l[0].UltimaCompra != dia(-91) {
		t.Fatalf("inactivos: %+v", l)
	}
	if len(traer[[]dominio.Inactivo](t, caro, "/contactos/inactivos")) != 0 || len(traer[dominio.Resumen](t, ana, "/resumen").Inactivos) != 1 {
		t.Error("cada quien ve los de sus ventas, y quien dirige, todos")
	}
	nuevo(t, beto, "/seguimientos", mapa{"tipo": "mensaje", "texto": "Hola", "vinculo": mapa{"contacto_id": eva}})
	if l := traer[[]dominio.Inactivo](t, beto, "/contactos/inactivos"); len(l) != 0 {
		t.Errorf("ya le escribieron: %+v", l)
	}
}

func TestImportarClientes(t *testing.T) {
	e, ana, beto, _ := equipo(t)
	ana.Pedir("POST", "/contactos", mapa{"nombre": "Eva", "telefono": "+591 700-00 001"}).Exigir(201)
	ana.Pedir("POST", "/contactos", mapa{"nombre": "Sin datos", "empresa": "Sol"}).Exigir(201)
	filas := mapa{"contactos": []mapa{
		{"nombre": "Eva otra vez", "telefono": "70000001"},
		{"nombre": "Luis", "telefono": "70000002", "correo": "Luis@sol.example"},
		{"nombre": "Luis repetido", "correo": "luis@sol.example"},
		{"nombre": "", "telefono": "70000003"},
		{"nombre": "Mal teléfono", "telefono": "no tiene"},
		{"nombre": "sin datos", "empresa": "sol"},
		{"nombre": "Marta"},
	}}
	r := conformidad.JSON[dominio.Importado](beto.Pedir("POST", "/contactos/importar", filas).Exigir(200))
	if r.Creados != 2 || r.Repetidos != 3 || len(r.Errores) != 2 || r.Errores[0].Fila != 3 || r.Errores[1].Fila != 4 {
		t.Errorf("importado: %+v", r)
	}
	r = conformidad.JSON[dominio.Importado](beto.Pedir("POST", "/contactos/importar", filas).Exigir(200))
	if n := traer[map[string]int](t, ana, "/contactos/total")["total"]; r.Creados != 0 || n != 4 {
		t.Errorf("importar dos veces duplicó: %+v, hay %d", r, n)
	}
	beto.Pedir("POST", "/contactos/importar", mapa{"contactos": make([]mapa, 201)}).Exigir(400)
	beto.Pedir("POST", "/contactos/importar", mapa{}).Exigir(400)
	e.Cliente(conformidad.EmpresaA, "crm.ver").Pedir("POST", "/contactos/importar", filas).Exigir(403)
	// Otra empresa no se entera de lo que ya tiene esta.
	otra := e.ClienteTotal(conformidad.EmpresaB)
	if r := conformidad.JSON[dominio.Importado](otra.Pedir("POST", "/contactos/importar", filas).Exigir(200)); r.Creados != 4 {
		t.Errorf("en otra empresa: %+v", r)
	}
}

func TestMensajesListos(t *testing.T) {
	_, ana, beto, _ := equipo(t)
	b := traer[dominio.Base](t, beto, "/base")
	if len(b.Plantillas) != 4 || b.DiasCotizacion != 3 || b.DiasInactivo != 90 || b.CodigoPais != "" {
		t.Errorf("ajustes iniciales: %+v", b)
	}
	guardar := func(codigo string, dias int, plantillas ...mapa) conformidad.Respuesta {
		return ana.Pedir("PUT", "/ajustes", mapa{"codigo_pais": codigo, "dias_cotizacion": dias, "dias_inactivo": dias, "plantillas": plantillas, "etapas": b.Etapas})
	}
	c := campos(t, guardar("591", 9999, mapa{"nombre": "Sin texto", "texto": " "}))
	for _, k := range []string{"codigo_pais", "dias_cotizacion", "dias_inactivo", "plantillas"} {
		if c[k] == "" {
			t.Errorf("falta el error de %s: %v", k, c)
		}
	}
	guardar("+591", 5, mapa{"nombre": "Hola", "texto": "Hola, {cliente}"}).Exigir(200)
	if b := traer[dominio.Base](t, beto, "/base"); b.CodigoPais != "+591" || b.DiasInactivo != 5 || len(b.Plantillas) != 1 || b.Plantillas[0].Texto != "Hola, {cliente}" {
		t.Errorf("no se guardó: %+v", b)
	}
}
