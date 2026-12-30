package plataforma

import (
	"slices"
	"strings"
	"testing"

	"plataforma/modulos/musica"
	"plataforma/modulos/productos"
	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

func alta(empresa, correo, metodo string) entradaRegistro {
	return entradaRegistro{altaEmpresa: altaEmpresa{Empresa: empresa, Modulos: []string{"productos"}, region: region{"PEN", "America/Lima"}},
		Correo: correo, Nombre: "Ana Quispe", Metodo: metodo}
}

func (n *navegador) contexto(slug string) (c anfitrion.Contexto) {
	n.t.Helper()
	n.api("GET", "/api/t/"+slug+"/contexto", nil, 200, &c)
	return c
}

func TestRegistroConCorreo(t *testing.T) {
	e := montar(t, productos.Nuevo(), musica.Nuevo())
	n, correo := e.navegador(), correoNuevo("registro")
	n.api("POST", "/api/registro", alta("Clínica", correo, "clave"), 403, nil) // cerrado mientras no haya oferta
	e.ejecutar(`INSERT INTO plataforma.oferta VALUES ('productos')`)
	var publicos struct {
		Registro bool
		Sistemas []moduloAdmin
		Planes   []plan
	}
	n.api("GET", "/api/planes", nil, 200, &publicos)
	if !publicos.Registro || len(publicos.Sistemas) != 1 || len(publicos.Planes) != 4 || *publicos.Planes[0].Dias != 14 {
		t.Errorf("planes públicos: %+v", publicos)
	}

	for _, cambiar := range []func(*entradaRegistro){
		func(d *entradaRegistro) { d.Empresa = " " },
		func(d *entradaRegistro) { d.Correo = "nadie" },
		func(d *entradaRegistro) { d.Nombre = "" },
		func(d *entradaRegistro) { d.Modulos = nil },
		func(d *entradaRegistro) { d.Modulos = []string{"productos", "musica"} }, // no se ofrece
		func(d *entradaRegistro) { d.Moneda = "soles" },
		func(d *entradaRegistro) { d.Zona = "Marte/Norte" },
	} {
		d := alta("Clínica", correo, "clave")
		cambiar(&d)
		n.api("POST", "/api/registro", d, 422, nil)
	}

	var paso map[string]string
	n.api("POST", "/api/registro", alta("Clínica Ñandú", correo, "clave"), 200, &paso)
	if paso["paso"] != "correo" || valor[int](e, `SELECT count(*) FROM plataforma.tenant`)+valor[int](e, `SELECT count(*) FROM plataforma.usuario`) != 0 {
		t.Fatalf("creó algo antes de comprobar el correo: %v", paso)
	}
	e.crearClave(n, correo, claveBuena)
	n = e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/t/clinica-nandu")

	c := n.contexto("clinica-nandu")
	if c.Empresa.Nombre != "Clínica Ñandú" || c.Empresa.Moneda != "PEN" || c.Empresa.Zona != "America/Lima" || c.Usuario.Nombre != "Ana Quispe" ||
		!slices.Contains(c.Permisos, permisoEmpresa) || !slices.Equal(c.Avisos, []string{"Demo: quedan 14 días"}) {
		t.Errorf("contexto: %+v", c)
	}
	n.api("POST", "/api/t/clinica-nandu/m/productos/", map[string]string{"sku": "A", "nombre": "Café", "precio": "1"}, 201, nil)
	// Volver a entrar no crea otra.
	n = e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/")

	// Quien ya entró registra otra al instante, con el mismo nombre y otra dirección.
	n.api("POST", "/api/registro", alta("Clínica Ñandú", "", ""), 200, &paso)
	if paso["paso"] != "listo" || !strings.HasPrefix(paso["url"], "/t/clinica-nandu-") {
		t.Errorf("segunda empresa: %v", paso)
	}
	n.api("POST", "/api/registro", alta("Tercera", "", ""), 409, nil)

	// Sin sesión, la respuesta no revela que el correo ya tiene cuenta, y la
	// cuenta no se toca.
	e.navegador().api("POST", "/api/registro", alta("Otra", correo, "clave"), 200, &paso)
	if paso["paso"] != "correo" || !strings.Contains(e.recibido(correo), "Ya tienes una cuenta") {
		t.Errorf("paso: %v", paso)
	}
	n = e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/")
	if v := valor[int](e, `SELECT count(*) FROM plataforma.tenant`); v != 2 {
		t.Errorf("hay %d empresas", v)
	}
}

func TestRegistroConGoogle(t *testing.T) {
	e := montar(t, productos.Nuevo())
	e.ejecutar(`INSERT INTO plataforma.oferta VALUES ('productos')`)
	registrar := func(empresa, correo, llega string) *navegador {
		t.Helper()
		n := e.navegador()
		var paso map[string]string
		n.api("POST", "/api/registro", alta(empresa, "", "google"), 200, &paso)
		n.llega(n.enviar(n.abrir(paso["url"]), "correo", correo), llega)
		return n
	}
	correo := correoNuevo("google")
	n := registrar("Uno", correo, "/t/uno")
	n.api("GET", "/api/t/uno/empresa", nil, 200, nil)
	registrar("Dos", correo, "/t/dos") // misma persona
	registrar("Tres", correo, "/entrar?aviso=limite_demos")
	if v := valor[int](e, `SELECT count(*) FROM plataforma.usuario`); v != 1 {
		t.Errorf("hay %d personas", v)
	}
	// Ni un correo sin verificar ni una cuenta apagada registran nada.
	e.google.sinVerificar = correoNuevo("sinverificar")
	registrar("Cuatro", e.google.sinVerificar, "/entrar?aviso=sin_cuenta")
	e.ejecutar(`UPDATE plataforma.usuario SET activo = false`)
	registrar("Cinco", correo, "/entrar?aviso=sin_cuenta")
	if v := valor[int](e, `SELECT count(*) FROM plataforma.tenant`); v != 2 {
		t.Errorf("hay %d empresas", v)
	}
}

// Registrarse no estorba a quien fue invitado, ni al revés.
func TestRegistroEInvitacionDelMismoCorreo(t *testing.T) {
	e := montar(t, productos.Nuevo())
	e.ejecutar(`INSERT INTO plataforma.oferta VALUES ('productos')`)
	correo := correoNuevo("ambos")
	e.navegador().api("POST", "/api/registro", alta("Propia", correo, "clave"), 200, nil)
	e.recibido(correo)
	if _, err := e.p.CrearEmpresa(t.Context(), nil, EmpresaNueva{Slug: "ajena", Nombre: "Ajena", Administrador: correo, Modulos: []string{"productos"}}); err != nil {
		t.Fatal(err)
	}
	n := e.aceptarYEntrar(correo)
	var yo respuestaYo
	n.api("GET", "/api/yo", nil, 200, &yo)
	if len(yo.Empresas) != 1 || yo.Empresas[0].Slug != "ajena" {
		t.Errorf("empresas: %+v", yo.Empresas)
	}
}

func TestLimitesDelRegistro(t *testing.T) {
	e := montar(t, productos.Nuevo())
	e.ejecutar(`INSERT INTO plataforma.oferta VALUES ('productos')`)
	n, correo := e.navegador(), correoNuevo("insiste")
	for range 3 {
		n.api("POST", "/api/registro", alta("X", correo, "clave"), 200, nil)
	}
	n.api("POST", "/api/registro", alta("X", correo, "clave"), 429, nil)
	e.p.registrosTotal.maximo = 3
	n.api("POST", "/api/registro", alta("X", correoNuevo("otro"), "clave"), 429, nil)
	e.p.registrosIP.maximo = 5
	n.api("POST", "/api/registro", alta("X", "", "google"), 429, nil)
}

func TestSlug(t *testing.T) {
	for nombre, espera := range map[string]string{"Clínica Ñandú S.R.L.": "clinica-nandu-s-r-l", "  --A1-- ": "a1", "牙科": "empresa", "X": "empresa",
		"São João": "sao-joao", "Una empresa con un nombre larguísimo de verdad": "una-empresa-con-un-nombre-larg"} {
		if s := slugDe(nombre); s != espera || !reSlug.MatchString(s) {
			t.Errorf("%q dio %q", nombre, s)
		}
	}
}

func producto(sku string) map[string]string {
	return map[string]string{"sku": sku, "nombre": "Café", "precio": "1"}
}

func TestPlanes(t *testing.T) {
	e := montar(t, productos.Nuevo(), musica.Nuevo())
	n, _ := e.empresa("andina")
	s := e.superAdmin()
	emp := s.empresaAdmin("andina")
	ruta := "/api/admin/empresas/" + emp.ID
	const lista = "/api/t/andina/m/productos/"
	if emp.Plan != planMedida || emp.Uso.porcentaje() != 0 || n.contexto("andina").Avisos == nil {
		t.Errorf("empresa sin límites: %+v", emp)
	}

	diez, uno, demasiado := int64(10), int64(1), int64(0)
	cambio := entradaEmpresa{Nombre: "Andina", Activa: true, Modulos: []string{"productos"}, Plan: "basico", Acordado: limites{Registros: &diez, Personas: &uno}}
	malo := cambio
	malo.Plan = "gratis"
	s.api("PUT", ruta, malo, 422, nil)
	malo = cambio
	malo.Acordado.Registros = &demasiado
	s.api("PUT", ruta, malo, 422, nil)
	malo = cambio
	malo.Vence = "mañana"
	s.api("PUT", ruta, malo, 422, nil)
	s.api("PUT", ruta, cambio, 204, nil)

	// Registros: avisa desde el 80 % y al llegar deja corregir y borrar, no agregar.
	for i := range 11 {
		n.api("POST", lista, producto(string(rune('A'+i))), 201, nil)
	}
	if p := n.api("POST", lista, producto("Z"), 409, nil); !strings.Contains(p.Cuerpo, "limite_plan") {
		t.Errorf("respuesta: %s", p.Cuerpo)
	}
	e.p.memoria.vaciar()
	if a := n.contexto("andina").Avisos; !slices.Equal(a, []string{"Plan al 110 %"}) {
		t.Errorf("avisos: %v", a)
	}
	id := valor[string](e, `SELECT id::text FROM productos.producto LIMIT 1`)
	n.api("PUT", lista+id, producto("AA"), 200, nil)
	n.api("DELETE", lista+id, nil, 204, nil)

	// Personas: la única que cabe ya está.
	eq := n.equipo("andina")
	invitar := cuerpoRoles{correoNuevo("nueva"), []string{eq.rol(t, "Productos: Consulta")}}
	n.api("POST", "/api/t/andina/equipo/invitaciones", invitar, 409, nil)
	dos := int64(2)
	cambio.Acordado.Personas = &dos
	s.api("PUT", ruta, cambio, 204, nil)
	n.api("POST", "/api/t/andina/equipo/invitaciones", invitar, 204, nil)
	n.api("POST", "/api/t/andina/equipo/invitaciones", invitar, 204, nil) // enviarla de nuevo no ocupa otro lugar
	otra := invitar
	otra.Correo = correoNuevo("otra")
	n.api("POST", "/api/t/andina/equipo/invitaciones", otra, 409, nil)

	// La empresa ve su consumo y pide otro plan.
	var m respuestaEmpresa
	n.api("GET", "/api/t/andina/empresa", nil, 200, &m)
	if m.Plan != "basico" || m.Uso[0].Usado != 2 || *m.Uso[0].Limite != 2 || m.Uso[1].Usado != 10 || m.Uso[2].Usado != 13 || *m.Uso[2].Limite != 3000 || m.Uso.porcentaje() != 100 {
		t.Errorf("consumo: %+v", m)
	}
	for _, x := range []string{"demo", "basico", "inventado"} {
		n.api("POST", "/api/t/andina/empresa/plan", map[string]string{"plan": x}, 404, nil)
	}
	n.api("POST", "/api/t/andina/empresa/plan", map[string]string{"plan": "pro"}, 204, nil)
	if x := s.empresaAdmin("andina"); x.PlanPedido == nil || *x.PlanPedido != "pro" || *x.Acordado.Registros != 10 {
		t.Errorf("no llegó el pedido: %+v", x)
	}
	cambio.Plan, cambio.Acordado, cambio.Vence = "pro", limites{}, "2020-01-31"
	s.api("PUT", ruta, cambio, 204, nil)
	if x := s.empresaAdmin("andina"); x.PlanPedido != nil || *x.Vence != "2020-01-31" || !x.Vencida {
		t.Errorf("empresa: %+v", x)
	}

	// Vencida: se ve todo, no se cambia nada y quitar un acceso sigue siendo posible.
	n.api("GET", lista, nil, 200, nil)
	n.api("POST", lista, producto("Y"), 403, nil)
	n.api("POST", "/api/t/andina/equipo/invitaciones", invitar, 403, nil)
	n.api("DELETE", "/api/t/andina/equipo/invitaciones/"+n.equipo("andina").Invitaciones[0].ID, nil, 204, nil)
	cambio.Vence = ""
	s.api("PUT", ruta, cambio, 204, nil)
	n.api("POST", lista, producto("Y"), 201, nil)
	// La demo siempre vence.
	cambio.Plan = planDemo
	s.api("PUT", ruta, cambio, 204, nil)
	if x := s.empresaAdmin("andina"); x.Vence == nil || x.Vencida {
		t.Errorf("la demo no vence: %+v", x)
	}

	// Cambiar un plan vale para quienes ya lo tienen.
	catorce := 14
	s.api("PUT", "/api/admin/planes/demo", entradaPlan{Nombre: "Demo", Dias: nil}, 422, nil)
	s.api("PUT", "/api/admin/planes/demo", entradaPlan{Nombre: "Demo", Dias: &catorce, limites: limites{Registros: &uno}}, 204, nil)
	s.api("PUT", "/api/admin/planes/inventado", entradaPlan{Nombre: "X"}, 404, nil)
	n.api("POST", lista, producto("W"), 409, nil)

	// Sistemas: solo elige entre los ofrecidos.
	n.api("PUT", "/api/t/andina/empresa/sistemas", map[string][]string{"modulos": {"productos", "musica"}}, 204, nil)
	if c := n.contexto("andina"); len(c.Modulos) != 1 {
		t.Errorf("encendió un módulo que no se ofrece: %+v", c.Modulos)
	}
	s.api("PUT", "/api/admin/oferta", map[string][]string{"modulos": {"inventado"}}, 422, nil)
	s.api("PUT", "/api/admin/oferta", map[string][]string{"modulos": {"musica"}}, 204, nil)
	n.api("PUT", "/api/t/andina/empresa/sistemas", map[string][]string{"modulos": {"musica"}}, 204, nil)
	if c := n.contexto("andina"); len(c.Modulos) != 2 {
		t.Errorf("sistemas: %+v", c.Modulos)
	}
	n.api("PUT", "/api/t/andina/empresa/sistemas", map[string][]string{"modulos": nil}, 204, nil)
	if c := n.contexto("andina"); len(c.Modulos) != 1 || c.Modulos[0].ID != "productos" {
		t.Errorf("apagó lo que puso el super admin: %+v", c.Modulos)
	}

	n.api("PUT", "/api/t/andina/empresa", map[string]string{"nombre": "Andina SA", "moneda": "ARS", "zona": "America/Argentina/Buenos_Aires"}, 204, nil)
	if c := n.contexto("andina"); c.Empresa.Moneda != "ARS" || c.Empresa.Nombre != "Andina SA" {
		t.Errorf("empresa: %+v", c.Empresa)
	}
	n.api("PUT", "/api/t/andina/empresa", map[string]string{"nombre": "", "moneda": "ARS", "zona": "x"}, 422, nil)
	n.api("PUT", "/api/admin/planes/pro", entradaPlan{Nombre: "X"}, 403, nil)
	n.api("PUT", "/api/admin/oferta", map[string][]string{}, 403, nil)
}

// Quien gestiona el equipo sin administrar no puede darse más acceso ni tocar a
// quien está por encima.
func TestJerarquia(t *testing.T) {
	e := montar(t, productos.Nuevo())
	admin, _ := e.empresa("andina")
	const base = "/api/t/andina/equipo"
	admin.api("POST", base+"/roles", cuerpoRol{"Gerente", []string{permisoEquipo, "productos.ver", "productos.editar"}}, 204, nil)
	admin.api("POST", base+"/roles", cuerpoRol{"Vendedor", []string{"productos.ver", "productos.editar"}}, 204, nil)
	eq := admin.equipo("andina")
	jefe, gerente, vendedor, total, consulta := eq.rol(t, rolAdministrador), eq.rol(t, "Gerente"), eq.rol(t, "Vendedor"), eq.rol(t, "Productos: Encargado"), eq.rol(t, "Productos: Consulta")
	idAdmin := eq.Miembros[0].ID

	entra := func(nombre string, quien *navegador, rol string) (*navegador, string) {
		t.Helper()
		correo := correoNuevo(nombre)
		quien.api("POST", base+"/invitaciones", cuerpoRoles{correo, []string{rol}}, 204, nil)
		return e.aceptarYEntrar(correo), valor[string](e, `SELECT id::text FROM plataforma.usuario WHERE correo = $1`, correo)
	}
	g, idG := entra("gerente", admin, gerente)
	_, idG2 := entra("gerente2", admin, gerente)
	v, idV := entra("vendedor", g, vendedor)

	// Hacia arriba, hacia sus pares o con un permiso que no tiene (eliminar), no.
	for _, r := range []string{jefe, gerente, total} {
		g.api("POST", base+"/invitaciones", cuerpoRoles{correoNuevo("x"), []string{r}}, 403, nil)
		g.api("PUT", base+"/miembros/"+idV, cuerpoRoles{Roles: []string{vendedor, r}}, 403, nil)
		g.api("PUT", base+"/miembros/"+idG, cuerpoRoles{Roles: []string{r}}, 403, nil)
	}
	for _, id := range []string{idAdmin, idG, idG2} {
		g.api("PUT", base+"/miembros/"+id, cuerpoRoles{Roles: []string{consulta}}, 403, nil)
		g.api("DELETE", base+"/miembros/"+id, nil, 403, nil)
	}
	g.api("POST", base+"/roles", cuerpoRol{"Todo", []string{"productos.ver"}}, 403, nil)
	g.api("PUT", base+"/roles/"+gerente, cuerpoRol{"Gerente", []string{"productos.eliminar"}}, 403, nil)
	g.api("DELETE", base+"/roles/"+vendedor, nil, 403, nil)
	g.api("GET", "/api/t/andina/empresa", nil, 403, nil)
	g.api("POST", "/api/t/andina/empresa/plan", map[string]string{"plan": "pro"}, 403, nil)

	// Tampoco anula ni reemplaza una invitación por encima de su alcance.
	socio := correoNuevo("socio")
	admin.api("POST", base+"/invitaciones", cuerpoRoles{socio, []string{jefe}}, 204, nil)
	g.api("DELETE", base+"/invitaciones/"+admin.equipo("andina").Invitaciones[0].ID, nil, 403, nil)
	g.api("POST", base+"/invitaciones", cuerpoRoles{socio, []string{consulta}}, 403, nil)

	// Lo que ve la pantalla coincide con lo que puede.
	for _, r := range g.equipo("andina").Roles {
		if espera := r.ID == vendedor || r.ID == consulta; r.Maneja != espera {
			t.Errorf("rol %s: maneja %v", r.Nombre, r.Maneja)
		}
	}
	for _, m := range g.equipo("andina").Miembros {
		if m.Maneja != (m.ID == idV) {
			t.Errorf("%s: maneja %v", m.Nombre, m.Maneja)
		}
	}

	// Hacia abajo, sí.
	g.api("PUT", base+"/miembros/"+idV, cuerpoRoles{Roles: []string{consulta}}, 204, nil)
	v.api("POST", "/api/t/andina/m/productos/", producto("A"), 403, nil)
	v.api("GET", base, nil, 403, nil)
	us, err := e.p.Equipo(t.Context(), sdk.Empresa{ID: valor[string](e, `SELECT id::text FROM plataforma.tenant`)}, "productos.editar")
	if err != nil || len(us) != 3 || slices.ContainsFunc(us, func(u sdk.Usuario) bool { return u.ID == idV }) {
		t.Errorf("pueden editar: %+v, %v", us, err)
	}
	g.api("DELETE", base+"/miembros/"+idV, nil, 204, nil)
	v.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
}
