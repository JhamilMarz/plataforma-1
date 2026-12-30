package plataforma

import (
	"context"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/modulos/productos"
	"plataforma/sdk/anfitrion"
)

// contador cuenta las consultas de identidad que hace la plataforma.
type contador struct{ atomic.Int64 }

func (c *contador) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	if strings.Contains(d.SQL, "plataforma.") && !strings.Contains(d.SQL, "set_config") {
		c.Add(1)
	}
	return ctx
}

func (c *contador) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestMemoriaEvitaConsultas(t *testing.T) {
	e := montar(t, productos.Nuevo())
	n, correo := e.empresa("andina")
	var c contador
	cfg := e.app.Config()
	cfg.ConnConfig.Tracer = &c
	bd, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer bd.Close()
	e.p.bd = bd
	const ruta = "/api/t/andina/m/productos/"
	pedir := func() (consultas int64) {
		antes := c.Load()
		for range 20 {
			n.api("GET", ruta, nil, 200, nil)
		}
		return c.Load() - antes
	}

	e.p.memoria.vaciar()
	if x := pedir(); x != 2 {
		t.Errorf("20 peticiones hicieron %d consultas de identidad, se esperaban 2", x)
	}
	// Renovar con el proveedor suma dos: leer y guardar la credencial.
	e.ejecutar(`UPDATE plataforma.sesion SET renovar_en = now()`)
	if x := pedir(); x != 4 {
		t.Errorf("al renovar hicieron %d consultas de identidad, se esperaban 4", x)
	}
	// Al vencer se vuelve a leer, aunque el cambio se haya hecho a mano.
	if _, err := e.dueno.Exec(t.Context(), `UPDATE plataforma.usuario SET activo = false WHERE correo = $1`, correo); err != nil {
		t.Fatal(err)
	}
	n.api("GET", ruta, nil, 200, nil)
	for k, r := range e.p.memoria.sesiones {
		r.hasta = time.Now()
		e.p.memoria.sesiones[k] = r
	}
	n.api("GET", ruta, nil, 401, nil)
}

// Cada cambio debe notarse en la petición siguiente, aunque el acceso ya esté
// en la memoria.
func TestMemoriaNoDemoraQuitarUnAcceso(t *testing.T) {
	e := montar(t, productos.Nuevo())
	n, correo := e.empresa("andina")
	otro := correoNuevo("ayuda")
	eq := n.equipo("andina")
	consulta := eq.rol(t, "Productos: Consulta")
	n.api("POST", "/api/t/andina/equipo/invitaciones", cuerpoRoles{otro, []string{consulta}}, 204, nil)
	ayuda := e.aceptarYEntrar(otro)
	s := e.superAdmin()
	id := valor[string](e, `SELECT id::text FROM plataforma.usuario WHERE correo = $1`, otro)
	const equipo, lista = "/api/t/andina/equipo", "/api/t/andina/m/productos/"
	empresa := "/api/admin/empresas/" + s.empresaAdmin("andina").ID

	cambio := func(nombre string, quien *navegador, metodo, ruta string, cuerpo any, estado int) {
		t.Helper()
		ayuda.api("GET", lista, nil, 200, nil) // queda en la memoria
		quien.api(metodo, ruta, cuerpo, 204, nil)
		if p := ayuda.abrir(lista); p.Estado != estado {
			t.Errorf("%s: respondió %d, se esperaba %d", nombre, p.Estado, estado)
		}
	}
	cambio("apagar el módulo", s, "PUT", empresa, entradaEmpresa{Nombre: "Andina", Activa: true, Modulos: []string{}, Plan: planMedida}, 403)
	s.api("PUT", empresa, entradaEmpresa{Nombre: "Andina", Activa: true, Modulos: []string{"productos"}, Plan: planMedida}, 204, nil)
	cambio("apagar la empresa", s, "PUT", empresa, entradaEmpresa{Nombre: "Andina", Activa: false, Modulos: []string{"productos"}, Plan: planMedida}, 403)
	s.api("PUT", empresa, entradaEmpresa{Nombre: "Andina", Activa: true, Modulos: []string{"productos"}, Plan: planMedida}, 204, nil)
	cambio("quitar un permiso del rol", n, "PUT", equipo+"/roles/"+consulta, cuerpoRol{"Productos: Consulta", []string{"productos.editar"}}, 403)
	n.api("PUT", equipo+"/roles/"+consulta, cuerpoRol{"Productos: Consulta", []string{"productos.ver"}}, 204, nil)
	cambio("apagar la cuenta", s, "PUT", "/api/admin/personas/"+id, map[string]bool{"activo": false}, 401)
	s.api("PUT", "/api/admin/personas/"+id, map[string]bool{"activo": true}, 204, nil)
	ayuda.llega(ayuda.entrar(otro, claveBuena), "/")
	cambio("quitar del equipo", n, "DELETE", equipo+"/miembros/"+id, nil, 403)

	// Una cookie copiada antes de salir, o de volver a entrar, no sirve más.
	u, _ := url.Parse(e.url)
	for _, cerrar := range []func(){
		func() { n.llega(n.continuar(n.abrir("/auth/entrar")), "/") },
		func() { n.api("POST", "/auth/salir", nil, 204, nil) },
	} {
		n.api("GET", lista, nil, 200, nil)
		copia := e.navegador()
		copia.c.Jar.SetCookies(u, n.c.Jar.Cookies(u))
		copia.api("GET", lista, nil, 200, nil)
		cerrar()
		copia.api("GET", lista, nil, 401, nil)
	}
	n.llega(n.entrar(correo, claveBuena), "/")
}

func TestMemoria(t *testing.T) {
	m := nuevaMemoria(time.Minute)
	h := []byte("a")
	guardar := func(queda time.Duration) {
		_, v := m.leer(h)
		m.guardar(sesion{huella: h, UsuarioID: "u"}, queda, v)
	}
	esta := func() bool { s, _ := m.leer(h); return s != nil }

	guardar(time.Hour)
	if q := time.Until(m.sesiones["a"].hasta); !esta() || q > time.Minute {
		t.Errorf("debía recordarla un minuto como máximo, y quedan %s", q)
	}
	_, _, v := m.acceso(h, "andina")
	m.guardarAcceso(h, "andina", anfitrion.Acceso{}, v)
	if _, ok, _ := m.acceso(h, "andina"); !ok {
		t.Error("no recordó el acceso")
	}
	if _, ok, _ := m.acceso(h, "otra"); ok {
		t.Error("dio acceso a otra empresa")
	}

	// Lo que se leyó antes de un cambio no se guarda después.
	m.vaciar()
	m.guardar(sesion{huella: h}, time.Hour, v)
	if esta() {
		t.Error("guardó una sesión leída antes de vaciar")
	}
	guardar(time.Hour)
	m.guardarAcceso(h, "andina", anfitrion.Acceso{}, v)
	if _, ok, _ := m.acceso(h, "andina"); ok {
		t.Error("guardó un acceso leído antes de vaciar")
	}

	guardar(0) // a la sesión ya no le queda vida
	if esta() {
		t.Error("recordó una sesión vencida")
	}
	if m.limpiar(); len(m.sesiones) != 0 {
		t.Error("no soltó la sesión vencida")
	}
}
