package plataforma

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

// entorno es la plataforma real, con su base propia. El proveedor de
// identidad y el buzón se comparten entre pruebas, así que cada una usa
// correos distintos. PROBAR_IDENTIDAD=keycloak los prueba con Keycloak.
type entorno struct {
	t       *testing.T
	p       *Plataforma
	url     string
	dueno   *pgxpool.Pool
	google  *googleSimulado
	app     *pgxpool.Pool
	modulos []sdk.Modulo
}

// preparada indica qué proveedores ya se configuraron en esta ejecución.
var preparada = map[string]bool{}

func montar(t *testing.T, modulos ...sdk.Modulo) *entorno {
	t.Helper()
	dueno, app := conformidad.CrearBase(t, func(ctx context.Context, url string) error { return Migrar(ctx, url, modulos...) })
	web := t.TempDir()
	os.WriteFile(filepath.Join(web, "index.html"), []byte("<p>pantalla</p>"), 0o600)
	t.Setenv("PLATAFORMA_WEB", web)
	t.Setenv("ARCHIVOS_CARPETA", t.TempDir())
	t.Setenv("GOOGLE_CLIENTE_ID", "simulado")
	t.Setenv("GOOGLE_CLIENTE_CLAVE", "simulado")
	e := &entorno{t: t, url: os.Getenv("PLATAFORMA_URL"), dueno: dueno, app: app, modulos: modulos}
	e.google = nuevoGoogle(t, e.url+"/auth/retorno")
	// El proveedor solo vuelve a la dirección registrada, así que las pruebas
	// usan siempre el mismo puerto y corren de a una.
	u, _ := url.Parse(e.url)
	l, err := net.Listen("tcp", "127.0.0.1:"+u.Port())
	if err != nil {
		t.Fatal(err)
	}
	proveedor := os.Getenv("PROBAR_IDENTIDAD")
	if proveedor == "" {
		proveedor = os.Getenv("IDENTIDAD")
	}
	e.cambiarA(proveedor)
	srv := &httptest.Server{Listener: l, Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { e.p.ServeHTTP(w, r) })}}
	srv.Start()
	t.Cleanup(srv.Close)
	return e
}

// cambiarA arranca la plataforma con ese proveedor, sobre la misma base.
func (e *entorno) cambiarA(proveedor string) {
	e.t.Helper()
	e.t.Setenv("IDENTIDAD", proveedor)
	e.t.Setenv("IDENTIDAD_URL", "http://localhost:"+os.Getenv(strings.ToUpper(proveedor)+"_PUERTO"))
	e.t.Setenv("IDENTIDAD_URL_INTERNA", os.Getenv("IDENTIDAD_URL"))
	cfg, err := LeerConfig()
	if err != nil {
		e.t.Fatal(err)
	}
	cfg.GoogleEmisor = e.google.URL
	for i := 0; i < 2 && !preparada[proveedor]; i++ { // la segunda vez no debe cambiar ni romper nada
		if err := cfg.prepararIdentidad(context.Background()); err != nil {
			e.t.Fatal(err)
		}
	}
	preparada[proveedor] = true
	if e.p, err = Nueva(e.t.Context(), cfg, e.app, slog.New(slog.NewTextHandler(e.t.Output(), nil)), e.modulos...); err != nil {
		e.t.Fatal(err)
	}
	e.p.pausaRegistro = 0
}

func (e *entorno) navegador() *navegador { return nuevoNavegador(e.t, e.url) }

// ejecutar cambia la base a mano. También vacía la memoria, como si hubieran
// pasado los minutos que dura.
func (e *entorno) ejecutar(sql string, args ...any) {
	defer func() { e.p.memoria.vaciar() }()
	e.t.Helper()
	if _, err := e.dueno.Exec(e.t.Context(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func valor[T any](e *entorno, sql string, args ...any) T {
	e.t.Helper()
	var v T
	if err := e.dueno.QueryRow(e.t.Context(), sql, args...).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

// correoNuevo evita chocar con las cuentas de otras pruebas y ejecuciones.
func correoNuevo(nombre string) string {
	return nombre + "-" + strings.ToLower(nuevoCodigo()[:8]) + "@ejemplo.test"
}

// recibido espera el último mensaje enviado a ese correo y lo saca del buzón.
func (e *entorno) recibido(correo string) string {
	e.t.Helper()
	buzon := "http://127.0.0.1:" + os.Getenv("BUZON_PUERTO") + "/api/v1/"
	traer := func(ruta string, dest any) {
		resp, err := http.Get(buzon + ruta)
		if err != nil {
			e.t.Fatal(err)
		}
		defer resp.Body.Close()
		if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
			e.t.Fatal(err)
		}
	}
	for range 50 {
		var l struct{ Messages []struct{ ID string } }
		traer("search?query="+url.QueryEscape(`to:"`+correo+`"`), &l)
		if len(l.Messages) > 0 {
			var m struct{ Subject, Text string }
			traer("message/"+l.Messages[0].ID, &m)
			r, _ := http.NewRequest("DELETE", buzon+"messages", strings.NewReader(`{"IDs":["`+l.Messages[0].ID+`"]}`))
			r.Header.Set("Content-Type", "application/json")
			if resp, err := http.DefaultClient.Do(r); err == nil {
				resp.Body.Close()
			}
			return m.Subject + "\n" + m.Text
		}
		time.Sleep(100 * time.Millisecond)
	}
	e.t.Fatalf("no llegó ningún mensaje")
	return ""
}

var reEnlace = regexp.MustCompile(`https?://\S+`)

// codigoInvitacion saca del correo el código de la invitación.
func (e *entorno) codigoInvitacion(correo string) string {
	e.t.Helper()
	_, codigo, ok := strings.Cut(reEnlace.FindString(e.recibido(correo)), "/invitacion#")
	if !ok {
		e.t.Fatal("el correo no trae el enlace de la invitación")
	}
	return codigo
}

// crearClave sigue el correo del proveedor hasta dejar la contraseña creada.
func (e *entorno) crearClave(n *navegador, correo, clave string) {
	e.t.Helper()
	enlace := reEnlace.FindString(e.recibido(correo))
	if e.p.cfg.esRauthy() {
		n.claveRauthy(enlace, clave)
		return
	}
	p := n.enlace(n.abrir(enlace), "action-token")
	n.enlace(n.enviar(p, "password-new", clave, "password-confirm", clave).contiene("Ya puedes entrar"), "/auth/entrar")
}

const claveBuena = "una-clave-larga-7"

// alta invita a una persona y la deja con contraseña, sin entrar.
func (e *entorno) alta(correo string) {
	e.t.Helper()
	if err := e.p.invitar(e.t.Context(), invitacion{correo: correo}); err != nil {
		e.t.Fatal(err)
	}
	n := e.navegador()
	n.api("POST", "/api/invitacion/aceptar", entradaAceptar{Codigo: e.codigoInvitacion(correo), Nombre: "Persona de Prueba", Metodo: "clave"}, 200, nil)
	e.crearClave(n, correo, claveBuena)
}

func (n *navegador) entrar(correo, clave string) pagina {
	n.t.Helper()
	return n.identificarse(n.abrir("/auth/entrar"), correo, clave)
}

// identificarse completa la pantalla de ingreso del proveedor.
func (n *navegador) identificarse(p pagina, correo, clave string) pagina {
	n.t.Helper()
	if esPantallaRauthy(p) {
		return n.entrarRauthy(p, correo, clave)
	}
	return n.enviar(p, "username", correo, "password", clave)
}
