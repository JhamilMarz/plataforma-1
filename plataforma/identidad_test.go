package plataforma

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestInvitadoEntraConClave(t *testing.T) {
	e := montar(t)
	correo := correoNuevo("clave")
	if err := e.p.invitar(t.Context(), invitacion{correo: correo}); err != nil {
		t.Fatal(err)
	}
	codigo := e.codigoInvitacion(correo)
	n := e.navegador()
	n.api("GET", "/api/yo", nil, 401, nil)

	var i respuestaInvitacion
	n.api("POST", "/api/invitacion/ver", map[string]string{"codigo": codigo}, 200, &i)
	if i.Correo != correo || !i.Nueva {
		t.Errorf("invitación inesperada: %+v", i)
	}
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: codigo, Metodo: "clave"}, 422, nil)
	var paso map[string]string
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: codigo, Nombre: "Ana", Metodo: "clave"}, 200, &paso)
	if paso["paso"] != "correo" {
		t.Errorf("paso inesperado: %v", paso)
	}
	// Sirve una sola vez.
	n.api("POST", "/api/invitacion/ver", map[string]string{"codigo": codigo}, 404, nil)
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: codigo, Nombre: "Ana", Metodo: "clave"}, 404, nil)

	e.crearClave(n, correo, claveBuena)

	otro := e.navegador()
	p := otro.identificarse(otro.abrir("/auth/entrar?volver=/t/andina"), correo, claveBuena)
	otro.llega(p, "/t/andina")
	var yo respuestaYo
	otro.api("GET", "/api/yo", nil, 200, &yo)
	if yo.Nombre != "Ana" || yo.Correo != correo || yo.SuperAdmin != "" {
		t.Errorf("persona inesperada: %+v", yo)
	}

	// Salir cierra también la sesión del proveedor: vuelve a pedir la clave.
	otro.api("POST", "/auth/salir", nil, 204, nil)
	otro.api("GET", "/api/yo", nil, 401, nil)
	if p := otro.continuar(otro.abrir("/auth/entrar")); strings.HasPrefix(p.url.String(), e.url) {
		t.Errorf("entró sin pedir la contraseña: %s", p.url)
	}
}

func TestGoogleSoloConInvitacion(t *testing.T) {
	e := montar(t)
	entrarGoogle := func(correo string) (*navegador, pagina) {
		n := e.navegador()
		return n, n.enviar(n.abrir("/auth/entrar?metodo=google"), "correo", correo)
	}
	invitada, conClave := correoNuevo("google"), correoNuevo("clave")
	if err := e.p.invitar(t.Context(), invitacion{correo: invitada}); err != nil {
		t.Fatal(err)
	}
	var paso map[string]string
	e.navegador().api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(invitada), Nombre: "Ana", Metodo: "google"}, 200, &paso)
	if paso["url"] != "/auth/entrar?metodo=google" {
		t.Errorf("paso inesperado: %v", paso)
	}
	// Quien ya tiene contraseña también puede entrar con el Google de su correo.
	e.alta(conClave)
	for _, correo := range []string{invitada, conClave} {
		for range 2 { // la segunda vez ya está enlazada
			n, p := entrarGoogle(correo)
			n.llega(p, "/")
			var yo respuestaYo
			n.api("GET", "/api/yo", nil, 200, &yo)
			if yo.Correo != correo {
				t.Errorf("entró como %s", yo.Correo)
			}
			n.api("POST", "/auth/salir", nil, 204, nil)
			n.api("GET", "/api/yo", nil, 401, nil)
		}
	}

	rechazada := func(caso, correo string) {
		t.Log(caso)
		n, p := entrarGoogle(correo)
		n.llega(p, "/entrar?aviso=sin_cuenta")
		n.api("GET", "/api/yo", nil, 401, nil)
	}
	rechazada("sin invitación", correoNuevo("ajena"))
	sinVerificar, suspendida := correoNuevo("sinverificar"), correoNuevo("suspendida")
	e.alta(sinVerificar)
	e.google.sinVerificar = sinVerificar
	rechazada("correo que Google no verificó", sinVerificar)
	e.alta(suspendida)
	e.ejecutar(`UPDATE plataforma.usuario SET activo = false WHERE correo = $1`, suspendida)
	rechazada("persona suspendida", suspendida)

	// Con Google no se administra la plataforma, aunque la persona pueda.
	e.ejecutar(`UPDATE plataforma.usuario SET super_admin = true WHERE correo = $1`, conClave)
	n, _ := entrarGoogle(conClave)
	var yo respuestaYo
	n.api("GET", "/api/yo", nil, 200, &yo)
	if yo.SuperAdmin == "activo" {
		t.Error("entró como super admin sin segundo factor")
	}
}

func TestNoRevelaQueCorreosExisten(t *testing.T) {
	e := montar(t)
	correo := correoNuevo("existe")
	e.alta(correo)
	n := e.navegador()
	existe, falta := n.entrar(correo, "incorrecta-123"), n.entrar(correoNuevo("falta"), "incorrecta-123")
	if strings.HasPrefix(existe.url.String(), e.url) || existe.Estado != falta.Estado {
		t.Errorf("estados %d y %d", existe.Estado, falta.Estado)
	}
	if !e.p.cfg.esRauthy() {
		existe.contiene("Correo o contraseña incorrectos")
	}
	limpiar := regexp.MustCompile(`\S+@\S+|"timestamp":\d+`).ReplaceAllString
	if limpiar(existe.texto(), "") != limpiar(falta.texto(), "") {
		t.Error("la respuesta cambia si el correo existe")
	}
	// No hay registro público.
	if p := n.abrir("/auth/entrar"); strings.Contains(p.Cuerpo, "/registration") {
		t.Error("el proveedor ofrece registrarse")
	}
}

func TestCuentaSinAccesoALaPlataforma(t *testing.T) {
	e := montar(t)
	correo := correoNuevo("suelta")
	e.alta(correo)
	e.ejecutar(`UPDATE plataforma.usuario SET activo = false WHERE correo = $1`, correo)
	n := e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/entrar?aviso=sin_cuenta")
	n.api("GET", "/api/yo", nil, 401, nil)
}

func TestVidaDeLaSesion(t *testing.T) {
	e := montar(t)
	correo := correoNuevo("sesion")
	e.alta(correo)
	n := e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/")

	if m := valor[float64](e, `SELECT extract(epoch FROM renovar_en - now())::float8 / 60 FROM plataforma.sesion`); m < 13.5 || m > 14 {
		t.Errorf("renueva a los %.1f minutos, se esperaban 14", m)
	}

	// Renueva el token con el proveedor, también con peticiones simultáneas.
	refresh := func() []byte { return valor[[]byte](e, `SELECT refresh FROM plataforma.sesion`) }
	for range 2 {
		antes := refresh()
		e.ejecutar(`UPDATE plataforma.sesion SET renovar_en = now()`)
		listo := make(chan int)
		for range 8 {
			go func() {
				r, _ := http.NewRequest("GET", e.url+"/api/yo", nil)
				resp, err := n.c.Do(r)
				if err != nil {
					listo <- 0
					return
				}
				resp.Body.Close()
				listo <- resp.StatusCode
			}()
		}
		for range 8 {
			if c := <-listo; c != 200 {
				t.Errorf("una petición simultánea respondió %d", c)
			}
		}
		if string(antes) == string(refresh()) {
			t.Error("no renovó el token")
		}
	}

	// Quitar el acceso en la base tiene efecto en la siguiente petición.
	e.ejecutar(`UPDATE plataforma.usuario SET activo = false WHERE correo = $1`, correo)
	n.api("GET", "/api/yo", nil, 401, nil)
	e.ejecutar(`UPDATE plataforma.usuario SET activo = true WHERE correo = $1`, correo)

	for nombre, sql := range map[string]string{
		"inactividad":     `UPDATE plataforma.sesion SET vista_en = now() - interval '13 hours'`,
		"duración máxima": `UPDATE plataforma.sesion SET vence_en = now()`,
		"clave cambiada":  `UPDATE plataforma.sesion SET refresh = '\x00', renovar_en = now()`,
	} {
		n := e.navegador()
		n.llega(n.entrar(correo, claveBuena), "/")
		e.ejecutar(sql)
		n.api("GET", "/api/yo", nil, 401, nil)
		if valor[int](e, `SELECT count(*) FROM plataforma.sesion`) != 0 {
			t.Errorf("%s: la sesión sigue guardada", nombre)
		}
	}

	// Una sesión cerrada en el proveedor se cierra aquí al renovar.
	n = e.navegador()
	n.llega(n.entrar(correo, claveBuena), "/")
	h := valor[[]byte](e, `SELECT huella FROM plataforma.sesion`)
	claro, err := e.p.descifrarCredencial(refresh(), h)
	if err != nil {
		t.Fatal(err)
	}
	e.p.cerrarEnProveedor(t.Context(), &claro)
	n.api("GET", "/api/yo", nil, 200, nil)
	e.ejecutar(`UPDATE plataforma.sesion SET renovar_en = now()`)
	n.api("GET", "/api/yo", nil, 401, nil)

	// La limpieza borra las vencidas aunque nadie vuelva.
	n.llega(n.entrar(correo, claveBuena), "/")
	e.ejecutar(`UPDATE plataforma.sesion SET vence_en = now()`)
	if err := e.p.limpiarUna(t.Context()); err != nil || valor[int](e, `SELECT count(*) FROM plataforma.sesion`) != 0 {
		t.Errorf("no limpió: %v", err)
	}
}

var reSecreto = regexp.MustCompile(`name="totpSecret"[^>]*value="([^"]+)"`)

// totp calcula el código de verificación, como una aplicación del teléfono.
func totp(secreto string, cuando time.Time) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(cuando.Unix()/30))
	m := hmac.New(sha1.New, []byte(secreto))
	m.Write(b[:])
	h := m.Sum(nil)
	o := h[len(h)-1] & 15
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(h[o:])&0x7fffffff%1000000)
}

// crearSegundoFactor sigue el correo que recibe un super admin y devuelve cómo
// entra desde entonces: con una passkey en Rauthy, y con contraseña y código en
// Keycloak.
func (e *entorno) crearSegundoFactor(n *navegador, correo string) func(n *navegador, volver string) pagina {
	e.t.Helper()
	enlace := reEnlace.FindString(e.recibido(correo))
	if e.p.cfg.esRauthy() {
		l := n.crearLlave(enlace)
		return func(n *navegador, volver string) pagina {
			return n.entrarConLlave(n.abrir("/auth/entrar?metodo=codigo&volver="+volver), correo, l)
		}
	}
	p := n.enlace(n.abrir(enlace), "action-token")
	m := reSecreto.FindStringSubmatch(p.Cuerpo)
	if m == nil {
		e.t.Fatalf("no pidió configurar el código: %s", p.texto())
	}
	p = n.enviar(p, "totp", totp(m[1], time.Now()), "userLabel", "teléfono")
	n.enviar(p, "password-new", claveBuena, "password-confirm", claveBuena).contiene("Ya puedes entrar")
	return func(n *navegador, volver string) pagina {
		p := n.identificarse(n.abrir("/auth/entrar?volver="+volver), correo, claveBuena)
		return n.enviar(p, "otp", totp(m[1], time.Now().Add(30*time.Second)))
	}
}

func TestSuperAdminNecesitaSegundoFactor(t *testing.T) {
	e := montar(t)
	correo := correoNuevo("super")
	if err := e.p.InvitarSuperAdmin(t.Context(), " "+strings.ToUpper(correo)); err != nil {
		t.Fatal(err)
	}
	n := e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(correo), Nombre: "Ana", Metodo: "google"}, 200, nil)
	factor := e.crearSegundoFactor(n, correo)

	// Desde entonces lo pide siempre, y con él se activa.
	estado := func(n *navegador) string {
		var yo respuestaYo
		n.api("GET", "/api/yo", nil, 200, &yo)
		return yo.SuperAdmin
	}
	n = e.navegador()
	n.llega(factor(n, "/"), "/")
	if s := estado(n); s != "activo" {
		t.Errorf("super admin con segundo factor: %q", s)
	}
	if h := valor[float64](e, `SELECT max(extract(epoch FROM inactividad))::float8 FROM plataforma.sesion`); h != 1800 {
		t.Errorf("la sesión del super admin dura %v s sin uso", h)
	}
	if e.p.cfg.esRauthy() {
		// La cuenta no tiene contraseña que se pueda adivinar o recuperar.
		n = e.navegador()
		if p := n.entrar(correo, claveBuena); strings.HasPrefix(p.url.String(), e.url) {
			t.Error("entró con una contraseña")
		}
		return
	}
	// Recuperar la contraseña por correo no evita el código.
	n = e.navegador()
	p := n.enlace(n.abrir("/auth/entrar"), "reset-credentials")
	n.enviar(p, "username", correo)
	n = e.navegador()
	p = n.abrir(reEnlace.FindString(e.recibido(correo)))
	p = n.enviar(p, "password-new", claveBuena+"x", "password-confirm", claveBuena+"x")
	if strings.HasPrefix(p.url.String(), e.url) && estado(n) == "activo" {
		t.Error("recuperar la contraseña activó al super admin sin código")
	}
	t.Log("tras recuperar:", p.url.Path, p.texto())
	n = e.navegador()
	if p = n.entrar(correo, claveBuena+"x"); !strings.Contains(p.Cuerpo, `name="otp"`) {
		t.Errorf("ya no pide el código: %s", p.texto())
	}
}

func TestDefensas(t *testing.T) {
	e := montar(t)
	n := e.navegador()
	pedir := func(metodo, ruta string, cabeceras ...string) *http.Response {
		r, _ := http.NewRequest(metodo, e.url+ruta, strings.NewReader("{}"))
		for i := 0; i < len(cabeceras); i += 2 {
			r.Header.Set(cabeceras[i], cabeceras[i+1])
		}
		c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	if r := pedir("POST", "/auth/salir", "Sec-Fetch-Site", "cross-site"); r.StatusCode != 403 {
		t.Errorf("aceptó un cambio pedido por otro sitio: %d", r.StatusCode)
	}
	if r := pedir("GET", "/entrar"); r.StatusCode != 200 || r.Header.Get("Content-Security-Policy") == "" {
		t.Errorf("la pantalla no trae las protecciones: %d", r.StatusCode)
	}
	if r := pedir("GET", "/api/inventada"); r.StatusCode != 404 || !strings.Contains(r.Header.Get("Content-Type"), "json") {
		t.Errorf("una API que no existe respondió %d", r.StatusCode)
	}
	// Un retorno que este navegador no pidió no abre sesión.
	n.llega(n.abrir("/auth/retorno?code=x&state=y"), "/entrar?aviso=reintentar")

	r := pedir("GET", "/auth/entrar")
	c := r.Header.Get("Set-Cookie")
	if !strings.Contains(c, "HttpOnly") || !strings.Contains(c, "SameSite=Lax") || !strings.Contains(r.Header.Get("Location"), "code_challenge_method=S256") {
		t.Errorf("ingreso mal protegido: %s", c)
	}
	for range 120 {
		r = pedir("GET", "/auth/entrar", "X-Forwarded-For", "10.9.9.9, 203.0.113.7")
	}
	if r.StatusCode != 200 && r.StatusCode != 303 {
		t.Errorf("limitó antes de tiempo: %d", r.StatusCode)
	}
	if r = pedir("GET", "/auth/entrar", "X-Forwarded-For", "10.8.8.8, 203.0.113.7"); r.StatusCode != 429 {
		t.Errorf("no limitó los intentos: %d", r.StatusCode)
	}
	if r = pedir("GET", "/auth/entrar", "X-Forwarded-For", "203.0.113.8"); r.StatusCode != 303 {
		t.Errorf("limitó a otra persona: %d", r.StatusCode)
	}
}

func TestDestinoSeguro(t *testing.T) {
	for v, espera := range map[string]string{"/t/a?x=1": "/t/a?x=1", "": "/", "//mal.test": "/", "https://mal.test": "/",
		`/\mal.test`: "/", "/\tx": "/", "javascript:alert(1)": "/"} {
		if got := destinoSeguro(v); got != espera {
			t.Errorf("destinoSeguro(%q) = %q", v, got)
		}
	}
}

func TestConfig(t *testing.T) {
	montar(t) // carga .env.test
	if _, err := LeerConfig(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENTORNO", "produccion")
	_, err := LeerConfig()
	for _, falta := range []string{"https", "SMTP_USUARIO", "claves de ejemplo"} {
		if err == nil || !strings.Contains(err.Error(), falta) {
			t.Errorf("producción aceptó la configuración de pruebas sin avisar de %s: %v", falta, err)
		}
	}
}
