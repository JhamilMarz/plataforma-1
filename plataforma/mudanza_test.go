package plataforma

import (
	"os"
	"strings"
	"testing"
)

// Pasar de Rauthy a Keycloak conserva la persona y su contraseña.
func TestTraerCuentas(t *testing.T) {
	e := montar(t)
	if !e.p.cfg.esRauthy() {
		t.Skip("parte desde Rauthy")
	}
	conClave, super, conGoogle := correoNuevo("mudanza"), correoNuevo("super"), correoNuevo("google")
	e.alta(conClave)
	if err := e.p.invitar(t.Context(), invitacion{correo: conGoogle}); err != nil {
		t.Fatal(err)
	}
	e.navegador().api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(conGoogle), Nombre: "Ana", Metodo: "google"}, 200, nil)
	if err := e.p.InvitarSuperAdmin(t.Context(), super); err != nil {
		t.Fatal(err)
	}
	n := e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(super), Nombre: "Ana", Metodo: "clave"}, 200, nil)
	e.crearSegundoFactor(n, super)
	entrarGoogle := func() {
		n := e.navegador()
		n.llega(n.enviar(n.abrir("/auth/entrar?metodo=google"), "correo", conGoogle), "/")
	}
	entrarGoogle()
	id := valor[string](e, `SELECT id::text FROM plataforma.usuario WHERE correo = $1`, conClave)
	base := "postgres://rauthy:" + os.Getenv("BD_IDENTIDAD_CLAVE") + "@127.0.0.1:" + os.Getenv("BD_PUERTO") + "/rauthy"
	if _, _, err := e.p.TraerCuentas(t.Context(), base); err == nil {
		t.Error("aceptó copiar sin haber cambiado a Keycloak")
	}

	e.cambiarA("keycloak")
	for i, espera := range []int{1, 0} { // repetirlo no trae nada más
		traidas, sinClave, err := e.p.TraerCuentas(t.Context(), base)
		if err != nil || traidas != espera || sinClave != 1 {
			t.Fatalf("vez %d: %d copiadas, %d sin clave, %v", i+1, traidas, sinClave, err)
		}
	}
	n = e.navegador()
	if p := n.entrar(conClave, "incorrecta-123"); strings.HasPrefix(p.url.String(), e.url) {
		t.Error("entró con otra contraseña")
	}
	for range 2 { // la primera vez Keycloak guarda la contraseña a su manera
		n = e.navegador()
		n.llega(n.entrar(conClave, claveBuena), "/")
	}
	var yo respuestaYo
	n.api("GET", "/api/yo", nil, 200, &yo)
	if yo.ID != id {
		t.Errorf("cambió la persona: %s en vez de %s", yo.ID, id)
	}
	entrarGoogle()

	// El super admin recupera el acceso con otra invitación.
	if err := e.p.InvitarSuperAdmin(t.Context(), super); err != nil {
		t.Fatal(err)
	}
	n = e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(super), Metodo: "clave"}, 200, nil)
	factor := e.crearSegundoFactor(n, super)
	n = e.navegador()
	n.llega(factor(n, "/"), "/")
}
