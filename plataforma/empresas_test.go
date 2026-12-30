package plataforma

import (
	"slices"
	"strings"
	"testing"

	"plataforma/modulos/productos"
	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// empresa crea una con Productos y devuelve a quien la administra, ya dentro.
func (e *entorno) empresa(slug string) (*navegador, string) {
	e.t.Helper()
	correo := correoNuevo("admin-" + slug)
	if _, err := e.p.CrearEmpresa(e.t.Context(), nil, EmpresaNueva{Slug: slug, Nombre: "Empresa " + slug, Administrador: correo, Modulos: []string{"productos"}}); err != nil {
		e.t.Fatal(err)
	}
	return e.aceptarYEntrar(correo), correo
}

// aceptarYEntrar usa la última invitación de ese correo, de una cuenta nueva.
func (e *entorno) aceptarYEntrar(correo string) *navegador {
	e.t.Helper()
	n := e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(correo), Nombre: "Persona " + correo, Metodo: "clave"}, 200, nil)
	e.crearClave(n, correo, claveBuena)
	n = e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/")
	return n
}

func (n *navegador) equipo(slug string) (r respuestaEquipo) {
	n.t.Helper()
	n.api("GET", "/api/t/"+slug+"/equipo", nil, 200, &r)
	return r
}

func (r respuestaEquipo) rol(t *testing.T, nombre string) string {
	t.Helper()
	i := slices.IndexFunc(r.Roles, func(x rol) bool { return x.Nombre == nombre })
	if i < 0 {
		t.Fatalf("no existe el rol %q: %+v", nombre, r.Roles)
	}
	return r.Roles[i].ID
}

type cuerpoRoles struct {
	Correo string   `json:"correo,omitempty"`
	Roles  []string `json:"roles"`
}

type cuerpoRol struct {
	Nombre   string   `json:"nombre"`
	Permisos []string `json:"permisos"`
}

func TestProductosIntegrado(t *testing.T) {
	e := montar(t, productos.Nuevo())
	admin, _ := e.empresa("andina")
	admin.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "A1", "nombre": "Café", "precio": "10.50"}, 201, nil)

	// Una persona con el rol Consulta ve, pero no cambia.
	eq := admin.equipo("andina")
	correo := correoNuevo("consulta")
	admin.api("POST", "/api/t/andina/equipo/invitaciones", cuerpoRoles{correo, []string{eq.rol(t, "Productos: Consulta")}}, 204, nil)
	n := e.aceptarYEntrar(correo)
	var c anfitrion.Contexto
	n.api("GET", "/api/t/andina/contexto", nil, 200, &c)
	if !slices.Equal(c.Permisos, []string{"productos.ver"}) || len(c.Modulos) != 1 {
		t.Errorf("contexto inesperado: %+v", c)
	}
	if p := n.api("GET", "/api/t/andina/m/productos/", nil, 200, nil); !strings.Contains(p.Cuerpo, "Café") {
		t.Errorf("no ve el producto: %s", p.Cuerpo)
	}
	n.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "B", "nombre": "x", "precio": "1"}, 403, nil)
	n.api("GET", "/api/t/andina/equipo", nil, 403, nil)

	// Cambiar el rol tiene efecto en la siguiente petición.
	id := valor[string](e, `SELECT id::text FROM plataforma.usuario WHERE correo = $1`, correo)
	admin.api("PUT", "/api/t/andina/equipo/miembros/"+id, cuerpoRoles{Roles: []string{eq.rol(t, "Productos: Encargado")}}, 204, nil)
	n.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "B", "nombre": "x", "precio": "1"}, 201, nil)

	// Sin el módulo, ni quien administra entra.
	e.ejecutar(`DELETE FROM plataforma.tenant_modulo`)
	admin.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
	e.ejecutar(`INSERT INTO plataforma.tenant_modulo (tenant_id, modulo) SELECT id, 'productos' FROM plataforma.tenant WHERE NOT demo`)

	admin.api("DELETE", "/api/t/andina/equipo/miembros/"+id, nil, 204, nil)
	n.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
	admin.api("GET", "/api/t/andina/m/productos/", nil, 200, nil)
	e.ejecutar(`UPDATE plataforma.tenant SET activa = false`)
	admin.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
}

func TestUnaCuentaEnDosEmpresas(t *testing.T) {
	e := montar(t, productos.Nuevo())
	a, _ := e.empresa("andina")
	b, correoB := e.empresa("del-sur")
	a.api("POST", "/api/t/andina/m/productos/", map[string]string{"sku": "A", "nombre": "De Andina", "precio": "1"}, 201, nil)
	b.api("POST", "/api/t/del-sur/m/productos/", map[string]string{"sku": "A", "nombre": "Del Sur", "precio": "1"}, 201, nil)
	b.api("GET", "/api/t/andina/m/productos/", nil, 403, nil)
	b.api("GET", "/api/t/andina/equipo", nil, 403, nil)
	b.api("GET", "/api/t/inexistente/m/productos/", nil, 403, nil)

	// La administradora de una empresa trabaja en la otra con menos permisos.
	eqA := a.equipo("andina")
	a.api("POST", "/api/t/andina/equipo/invitaciones", cuerpoRoles{correoB, []string{eqA.rol(t, "Productos: Consulta")}}, 204, nil)
	var i respuestaInvitacion
	codigo := e.codigoInvitacion(correoB)
	b.api("POST", "/api/invitacion/ver", map[string]string{"codigo": codigo}, 200, &i)
	if i.Nueva || i.Empresa != "Empresa andina" {
		t.Errorf("invitación inesperada: %+v", i)
	}
	var paso map[string]string
	b.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: codigo}, 200, &paso)
	b.llega(b.continuar(b.abrir(paso["url"])), "/t/andina")
	var yo respuestaYo
	b.api("GET", "/api/yo", nil, 200, &yo)
	if len(yo.Empresas) != 2 {
		t.Errorf("empresas: %+v", yo.Empresas)
	}
	p := b.api("GET", "/api/t/andina/m/productos/", nil, 200, nil)
	if !strings.Contains(p.Cuerpo, "De Andina") || strings.Contains(p.Cuerpo, "Del Sur") {
		t.Errorf("mezcló los datos: %s", p.Cuerpo)
	}
	b.api("DELETE", "/api/t/andina/m/productos/"+valor[string](e, `SELECT id::text FROM productos.producto WHERE nombre = 'De Andina'`), nil, 403, nil)
	b.api("GET", "/api/t/andina/equipo", nil, 403, nil)

	// Nada de una empresa se puede tocar desde la otra.
	eqB := b.equipo("del-sur")
	idA := valor[string](e, `SELECT usuario_id::text FROM plataforma.membresia m JOIN plataforma.tenant t ON t.id = m.tenant_id WHERE slug = 'andina' ORDER BY desde LIMIT 1`)
	a.api("POST", "/api/t/andina/equipo/invitaciones", cuerpoRoles{correoNuevo("x"), []string{eqA.rol(t, "Productos: Consulta")}}, 204, nil)
	inv := a.equipo("andina").Invitaciones[0].ID
	const sur = "/api/t/del-sur/equipo"
	b.api("POST", sur+"/invitaciones", cuerpoRoles{correoNuevo("y"), []string{eqA.rol(t, rolAdministrador)}}, 422, nil)
	b.api("DELETE", sur+"/invitaciones/"+inv, nil, 404, nil)
	b.api("PUT", sur+"/miembros/"+idA, cuerpoRoles{Roles: []string{eqB.rol(t, "Productos: Consulta")}}, 404, nil)
	b.api("DELETE", sur+"/miembros/"+idA, nil, 404, nil)
	b.api("PUT", sur+"/roles/"+eqA.rol(t, "Productos: Consulta"), cuerpoRol{"x", []string{"productos.ver"}}, 404, nil)
	b.api("DELETE", sur+"/roles/"+eqA.rol(t, "Productos: Consulta"), nil, 404, nil)
	b.api("PUT", sur+"/miembros/"+eqB.Miembros[0].ID, cuerpoRoles{Roles: []string{eqB.rol(t, rolAdministrador), eqA.rol(t, rolAdministrador)}}, 422, nil)
}

func TestEquipo(t *testing.T) {
	e := montar(t, productos.Nuevo())
	n, correo := e.empresa("andina")
	const base = "/api/t/andina/equipo"
	eq := n.equipo("andina")
	yo, admin := eq.Miembros[0].ID, eq.rol(t, rolAdministrador)

	// Siempre queda alguien que administre.
	n.api("DELETE", base+"/miembros/"+yo, nil, 409, nil)
	n.api("PUT", base+"/miembros/"+yo, cuerpoRoles{Roles: []string{eq.rol(t, "Productos: Consulta")}}, 409, nil)
	n.api("PUT", base+"/miembros/"+yo, cuerpoRoles{}, 422, nil)
	n.api("PUT", base+"/roles/"+admin, cuerpoRol{"x", []string{"productos.ver"}}, 404, nil)
	n.api("DELETE", base+"/roles/"+admin, nil, 404, nil)

	n.api("POST", base+"/roles", cuerpoRol{"Vendedor", []string{"productos.ver", "productos.editar"}}, 204, nil)
	n.api("POST", base+"/roles", cuerpoRol{"Vendedor", []string{"productos.ver"}}, 422, nil)
	for _, malo := range [][]string{nil, {permisoEquipo}, {"dental.ver"}} {
		n.api("POST", base+"/roles", cuerpoRol{"Otro", malo}, 422, nil)
	}
	vendedor := n.equipo("andina").rol(t, "Vendedor")
	n.api("PUT", base+"/miembros/"+yo, cuerpoRoles{Roles: []string{admin, vendedor}}, 204, nil)
	n.api("DELETE", base+"/roles/"+vendedor, nil, 409, nil)
	n.api("PUT", base+"/miembros/"+yo, cuerpoRoles{Roles: []string{admin}}, 204, nil)
	n.api("DELETE", base+"/roles/"+vendedor, nil, 204, nil)

	n.api("POST", base+"/invitaciones", cuerpoRoles{correo, []string{admin}}, 422, nil) // ya está
	n.api("POST", base+"/invitaciones", cuerpoRoles{"no-es-correo", []string{admin}}, 422, nil)
	nuevo := correoNuevo("nuevo")
	n.api("POST", base+"/invitaciones", cuerpoRoles{nuevo, []string{admin}}, 204, nil)
	viejo := e.codigoInvitacion(nuevo)
	n.api("POST", base+"/invitaciones", cuerpoRoles{nuevo, []string{admin}}, 204, nil) // reemplaza la anterior
	codigo := e.codigoInvitacion(nuevo)
	n.api("POST", "/api/invitacion/ver", map[string]string{"codigo": viejo}, 404, nil)
	n.api("POST", "/api/invitacion/ver", map[string]string{"codigo": codigo}, 200, nil)
	is := n.equipo("andina").Invitaciones
	if len(is) != 1 {
		t.Fatalf("invitaciones: %+v", is)
	}
	n.api("DELETE", base+"/invitaciones/"+is[0].ID, nil, 204, nil)
	n.api("POST", "/api/invitacion/ver", map[string]string{"codigo": codigo}, 404, nil)

	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: codigo, Nombre: "x", Metodo: "clave"}, 404, nil)

	if v := valor[int](e, `SELECT count(*) FROM plataforma.auditoria WHERE tenant_id IS NOT NULL AND accion IN ('rol.creado', 'rol.eliminado', 'invitacion.anulada', 'modulo.activado')`); v != 4 {
		t.Errorf("auditó %d de 4 acciones", v)
	}
}

func TestCrearEmpresaTodoONada(t *testing.T) {
	e := montar(t, productos.Nuevo())
	buena := EmpresaNueva{Slug: "andina", Nombre: "Andina", Administrador: correoNuevo("a"), Modulos: []string{"productos"}}
	for _, cambiar := range []func(*EmpresaNueva){
		func(x *EmpresaNueva) { x.Slug = "Con Espacios" },
		func(x *EmpresaNueva) { x.Nombre = "Dos\r\nlíneas" },
		func(x *EmpresaNueva) { x.Administrador = "nadie" },
		func(x *EmpresaNueva) { x.Modulos = []string{"inventado"} },
	} {
		x := buena
		cambiar(&x)
		if _, err := e.p.CrearEmpresa(t.Context(), nil, x); err == nil {
			t.Errorf("aceptó %+v", x)
		}
	}
	bueno := e.p.cfg.Correo.Direccion
	e.p.cfg.Correo.Direccion = "127.0.0.1:1"
	if _, err := e.p.CrearEmpresa(t.Context(), nil, buena); err == nil {
		t.Error("creó la empresa sin poder enviar la invitación")
	}
	e.p.cfg.Correo.Direccion = bueno
	if valor[int](e, `SELECT count(*) FROM plataforma.tenant WHERE NOT demo`) != 0 {
		t.Error("quedaron empresas a medias")
	}
	if _, err := e.p.CrearEmpresa(t.Context(), nil, buena); err != nil {
		t.Fatal(err)
	}
	if _, err := e.p.CrearEmpresa(t.Context(), nil, buena); err == nil {
		t.Error("repitió la dirección")
	}
}

// Los módulos no pueden leer las tablas de la plataforma.
func TestModuloNoLeeLaPlataforma(t *testing.T) {
	e := montar(t, productos.Nuevo())
	for _, tabla := range []string{"usuario", "sesion", "tenant", "membresia", "invitacion"} {
		err := sdk.EnTx(t.Context(), e.p.bd, "productos", sdk.Empresa{ID: "00000000-0000-7000-8000-0000000000aa"}, sdk.Usuario{}, func(tx sdk.Tx) error {
			_, err := tx.Ejecutar("SELECT 1 FROM plataforma." + tabla)
			return err
		})
		if err == nil {
			t.Errorf("un módulo pudo leer plataforma.%s", tabla)
		}
	}
}
