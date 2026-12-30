package plataforma

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"plataforma/modulos/musica"
	"plataforma/modulos/productos"
	"plataforma/sdk"
)

// superAdmin crea uno y lo deja dentro, con su segundo factor.
func (e *entorno) superAdmin() *navegador {
	e.t.Helper()
	correo := correoNuevo("super")
	if err := e.p.InvitarSuperAdmin(e.t.Context(), correo); err != nil {
		e.t.Fatal(err)
	}
	n := e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(correo), Nombre: "Rosa", Metodo: "clave"}, 200, nil)
	factor := e.crearSegundoFactor(n, correo)
	n = e.navegador()
	n.llega(factor(n, "/"), "/")
	return n
}

type listaEmpresas struct{ Empresas []empresaAdmin }

func (n *navegador) empresaAdmin(slug string) empresaAdmin {
	n.t.Helper()
	var l listaEmpresas
	n.api("GET", "/api/admin/empresas", nil, 200, &l)
	i := slices.IndexFunc(l.Empresas, func(e empresaAdmin) bool { return e.Slug == slug })
	if i < 0 {
		n.t.Fatalf("no está la empresa %s", slug)
	}
	return l.Empresas[i]
}

// El criterio de la etapa: crear una empresa, activar Productos e invitar sin
// usar la terminal.
func TestSuperAdminGestionaEmpresas(t *testing.T) {
	e := montar(t, productos.Nuevo())
	s := e.superAdmin()
	correo := correoNuevo("dueno")
	s.api("POST", "/api/admin/empresas", EmpresaNueva{Slug: "andina", Nombre: "Andina", Administrador: correo}, 201, nil)
	dueno := e.aceptarYEntrar(correo)
	dueno.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)

	emp := s.empresaAdmin("andina")
	ruta := "/api/admin/empresas/" + emp.ID
	s.api("PUT", ruta, entradaEmpresa{"Andina", true, []string{"productos"}}, 204, nil)
	dueno.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "A", "nombre": "Café", "precio": "1"}, 201, nil)
	s.api("PUT", ruta, entradaEmpresa{"Andina", true, []string{"inventado"}}, 422, nil)
	s.api("PUT", ruta, entradaEmpresa{"Andina", true, nil}, 204, nil)
	dueno.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
	s.api("PUT", ruta, entradaEmpresa{"Andina SRL", true, []string{"productos"}}, 204, nil)
	if p := dueno.api("GET", "/api/t/andina/m/productos/", nil, 200, nil); !strings.Contains(p.Cuerpo, "Café") {
		t.Error("apagar el módulo perdió los datos")
	}
	s.api("PUT", ruta, entradaEmpresa{"Andina SRL", false, []string{"productos"}}, 204, nil)
	dueno.api("GET", "/api/t/andina/contexto", nil, 403, nil)
	s.api("PUT", ruta, entradaEmpresa{"Andina SRL", true, []string{"productos"}}, 204, nil)

	otro := correoNuevo("otra")
	s.api("POST", ruta+"/administrador", map[string]string{"correo": otro}, 204, nil)
	e.aceptarYEntrar(otro).api("GET", "/api/t/andina/equipo", nil, 200, nil)

	// Apagar una cuenta cierra sus sesiones.
	var ps sdk.Pagina[personaAdmin]
	s.api("GET", "/api/admin/personas?q="+correo, nil, 200, &ps)
	if len(ps.Items) != 1 || ps.Items[0].Empresas[0] != "Andina SRL" {
		t.Fatalf("personas: %+v", ps)
	}
	persona := "/api/admin/personas/" + ps.Items[0].ID
	s.api("PUT", persona, map[string]bool{"activo": false}, 204, nil)
	dueno.api("GET", "/api/yo", nil, 401, nil)
	dueno.llega(dueno.entrar(correo, claveBuena), "/entrar?aviso=sin_cuenta")
	s.api("PUT", persona, map[string]bool{"activo": true}, 204, nil)
	dueno.llega(dueno.entrar(correo, claveBuena), "/")
	var yo respuestaYo
	s.api("GET", "/api/yo", nil, 200, &yo)
	s.api("PUT", "/api/admin/personas/"+yo.ID, map[string]bool{"activo": false}, 409, nil)

	var as sdk.Pagina[actividad]
	s.api("GET", "/api/admin/actividad?limite=100", nil, 200, &as)
	hechas := map[string]bool{}
	for _, a := range as.Items {
		hechas[a.Accion] = true
	}
	for _, a := range []string{"empresa.creada", "modulo.activado", "modulo.apagado", "empresa.apagada", "empresa.encendida", "empresa.renombrada", "persona.apagada", "invitacion.creada"} {
		if !hechas[a] {
			t.Errorf("no registró %s", a)
		}
	}
	s.api("GET", "/api/admin/actividad?limite=2&despues="+as.Items[1].ID, nil, 200, &as)
	if len(as.Items) != 2 {
		t.Errorf("la segunda página trajo %d", len(as.Items))
	}
}

func TestPanelSoloParaSuperAdmin(t *testing.T) {
	e := montar(t, productos.Nuevo())
	n, correo := e.empresa("andina")
	id := valor[string](e, `SELECT id::text FROM plataforma.tenant WHERE slug = 'andina'`)
	rutas := map[string][]string{
		"GET":    {"empresas", "personas", "actividad"},
		"POST":   {"empresas", "empresas/" + id + "/administrador", "empresas/" + id + "/soporte"},
		"PUT":    {"empresas/" + id, "personas/" + id},
		"DELETE": {"empresas/" + id + "/soporte"},
	}
	probar := func(n *navegador, estado int) {
		t.Helper()
		for metodo, rs := range rutas {
			for _, r := range rs {
				n.api(metodo, "/api/admin/"+r, map[string]string{}, estado, nil)
			}
		}
	}
	probar(e.navegador(), 401)
	probar(n, 403)
	// Ser super admin no alcanza si entró sin el código.
	e.ejecutar(`UPDATE plataforma.usuario SET super_admin = true WHERE correo = $1`, correo)
	probar(n, 403)
}

func TestSoporteTemporal(t *testing.T) {
	e := montar(t, productos.Nuevo())
	dueno, _ := e.empresa("andina")
	otra, _ := e.empresa("del-sur")
	dueno.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "A", "nombre": "Café", "precio": "1"}, 201, nil)
	s := e.superAdmin()
	const lista = "/api/t/andina/m/productos/"
	s.api("GET", lista, nil, 403, nil)

	ruta := "/api/admin/empresas/" + s.empresaAdmin("andina").ID + "/soporte"
	s.api("POST", ruta, map[string]string{"motivo": " "}, 422, nil)
	s.api("POST", ruta, map[string]string{"motivo": "No ven sus productos"}, 204, nil)
	if p := s.api("GET", lista, nil, 200, nil); !strings.Contains(p.Cuerpo, "Café") {
		t.Errorf("no ve los datos: %s", p.Cuerpo)
	}
	s.api("GET", "/api/t/del-sur/m/productos/", nil, 403, nil) // solo esa empresa
	id := valor[string](e, `SELECT id::text FROM productos.producto`)
	s.api("POST", lista, map[string]string{"sku": "B", "nombre": "x", "precio": "1"}, 403, nil)
	s.api("PUT", lista+id, map[string]string{"sku": "B", "nombre": "x", "precio": "1"}, 403, nil)
	s.api("DELETE", lista+id, nil, 403, nil)
	s.api("GET", "/api/t/andina/equipo", nil, 403, nil)

	// La empresa ve quién entró y por qué; las demás no.
	if so := dueno.equipo("andina").Soporte; len(so) != 1 || so[0].Motivo != "No ven sus productos" || so[0].Persona != "Rosa" {
		t.Errorf("soporte visible para la empresa: %+v", so)
	}
	if so := otra.equipo("del-sur").Soporte; len(so) != 0 {
		t.Errorf("otra empresa ve el soporte: %+v", so)
	}
	s.api("DELETE", ruta, nil, 204, nil)
	s.api("GET", lista, nil, 403, nil)
	s.api("DELETE", ruta, nil, 404, nil)

	s.api("POST", ruta, map[string]string{"motivo": "Otra revisión"}, 204, nil)
	if m := valor[float64](e, `SELECT extract(epoch FROM max(hasta) - now())::float8 FROM plataforma.soporte`); m > 3600 || m < 3500 {
		t.Errorf("el soporte dura %v segundos", m)
	}
	e.ejecutar(`UPDATE plataforma.soporte SET hasta = now()`)
	s.api("GET", lista, nil, 403, nil)
}

func TestDemo(t *testing.T) {
	e := montar(t, productos.Nuevo(), musica.Nuevo())
	n := e.navegador()
	hay := func() bool {
		var o map[string]bool
		n.api("GET", "/api/opciones", nil, 200, &o)
		return o["demo"]
	}
	if hay() {
		t.Error("la demo nace encendida")
	}
	n.api("POST", "/auth/demo", nil, 404, nil)

	s := e.superAdmin()
	ruta := "/api/admin/empresas/" + s.empresaAdmin("demo").ID
	s.api("PUT", ruta, entradaEmpresa{"Demo", true, []string{"musica", "productos"}}, 204, nil)
	if !hay() {
		t.Error("la demo no se encendió")
	}
	n.api("POST", "/auth/demo", nil, 200, nil)
	var yo respuestaYo
	n.api("GET", "/api/yo", nil, 200, &yo)
	if !yo.Demo || yo.SuperAdmin != "" || len(yo.Empresas) != 1 {
		t.Errorf("sesión de demo: %+v", yo)
	}
	const lista = "/api/t/demo/m/productos/"
	total := func() int {
		var p struct{ Items []json.RawMessage }
		n.api("GET", lista, nil, 200, &p)
		return len(p.Items)
	}
	ejemplos := total()
	if ejemplos == 0 {
		t.Error("la demo no tiene ejemplos")
	}
	n.api("POST", lista, map[string]string{"sku": "VISITA", "nombre": "De una visita", "precio": "1"}, 201, nil)

	// Escucha la música de ejemplo, pero cualquiera entra a la demo: no sube nada.
	var canciones struct{ Canciones []struct{ ID string } }
	n.api("GET", "/api/t/demo/m/musica/", nil, 200, &canciones)
	if len(canciones.Canciones) == 0 {
		t.Fatal("la demo no tiene música")
	}
	n.api("GET", "/api/t/demo/m/musica/canciones/"+canciones.Canciones[0].ID+"/audio", nil, 200, nil)
	n.api("POST", "/api/t/demo/m/musica/canciones", "archivo", 403, nil)

	// No administra, no invita y no ve otras empresas.
	otra, _ := e.empresa("andina")
	otra.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "A", "nombre": "Café", "precio": "1"}, 201, nil)
	n.api("GET", "/api/t/demo/equipo", nil, 403, nil)
	n.api("POST", "/api/t/demo/equipo/invitaciones", cuerpoRoles{"x@ejemplo.test", []string{yo.ID}}, 403, nil)
	n.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
	n.api("GET", "/api/admin/empresas", nil, 403, nil)

	// El reinicio diario borra solo lo de la demo, y una sola vez por día.
	if err := e.p.reiniciarDemoSiToca(t.Context()); err != nil || total() != ejemplos+1 {
		t.Errorf("reinició antes de tiempo: %v", err)
	}
	e.ejecutar(`UPDATE plataforma.tenant SET reiniciada_en = now() - interval '25 hours' WHERE demo`)
	if err := e.p.reiniciarDemoSiToca(t.Context()); err != nil || total() != ejemplos {
		t.Errorf("no reinició: %v, quedan %d", err, total())
	}
	if p := otra.api("GET", "/api/t/andina/m/productos/", nil, 200, nil); !strings.Contains(p.Cuerpo, "Café") {
		t.Error("el reinicio borró datos de otra empresa")
	}

	e.ejecutar(`UPDATE plataforma.sesion SET vista_en = now() - interval '31 minutes' WHERE refresh IS NULL`)
	n.api("GET", "/api/yo", nil, 401, nil)
	n.api("POST", "/auth/demo", nil, 200, nil)
	s.api("PUT", ruta, entradaEmpresa{"Demo", false, []string{"productos"}}, 204, nil)
	n.api("GET", lista, nil, 403, nil)
	n.api("POST", "/auth/salir", nil, 204, nil)
}
