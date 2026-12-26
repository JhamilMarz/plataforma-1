package plataforma

import (
	"bytes"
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
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/plataforma/keycloak"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

// entorno es la plataforma real, con su base propia. Keycloak y el buzón se
// comparten entre pruebas, así que cada una usa correos distintos.
type entorno struct {
	t     *testing.T
	p     *Plataforma
	url   string
	dueno *pgxpool.Pool
}

var prepararKeycloak sync.Once

func montar(t *testing.T, modulos ...sdk.Modulo) *entorno {
	t.Helper()
	dueno, app := conformidad.CrearBase(t, func(ctx context.Context, url string) error { return Migrar(ctx, url, modulos...) })
	web := t.TempDir()
	os.WriteFile(filepath.Join(web, "index.html"), []byte("<p>pantalla</p>"), 0o600)
	t.Setenv("PLATAFORMA_WEB", web)
	t.Setenv("GOOGLE_CLIENTE_ID", "simulado")
	t.Setenv("GOOGLE_CLIENTE_CLAVE", "simulado")
	cfg, err := LeerConfig()
	if err != nil {
		t.Fatal(err)
	}
	// Keycloak solo vuelve a la dirección registrada, así que las pruebas
	// usan siempre el mismo puerto y corren de a una.
	u, _ := url.Parse(cfg.URLPublica)
	l, err := net.Listen("tcp", "127.0.0.1:"+u.Port())
	if err != nil {
		t.Fatal(err)
	}
	prepararKeycloak.Do(func() {
		for range 2 { // la segunda vez no debe cambiar ni romper nada
			a := cfg.ajustesKeycloak(os.Getenv("KEYCLOAK_ADMIN_CLAVE"))
			a.Proveedor = googleSimulado(t, a.URL, a.AdminClave)
			if err := keycloak.Preparar(context.Background(), a); err != nil {
				t.Fatal(err)
			}
		}
	})
	p, err := Nueva(t.Context(), cfg, app, slog.New(slog.NewTextHandler(t.Output(), nil)), modulos...)
	if err != nil {
		t.Fatal(err)
	}
	srv := &httptest.Server{Listener: l, Config: &http.Server{Handler: p}}
	srv.Start()
	t.Cleanup(srv.Close)
	return &entorno{t, p, cfg.URLPublica, dueno}
}

const realmGoogle = "google-simulado"

// googleSimulado crea otro realm que hace de Google.
func googleSimulado(t *testing.T, url, clave string) map[string]any {
	adminKeycloak(t, url, clave, "POST", "", map[string]any{"realm": realmGoogle, "enabled": true, "clients": []any{map[string]any{
		"clientId": "simulado", "secret": "simulado", "standardFlowEnabled": true, "redirectUris": []string{url + "/realms/" + keycloak.Realm + "/broker/google/endpoint"}}}})
	oidc := url + "/realms/" + realmGoogle + "/protocol/openid-connect/"
	return map[string]any{"providerId": "oidc", "config": map[string]any{"clientId": "simulado", "clientSecret": "simulado",
		"clientAuthMethod": "client_secret_post", "authorizationUrl": oidc + "auth", "tokenUrl": oidc + "token", "jwksUrl": oidc + "certs",
		"useJwksUrl": "true", "validateSignature": "true", "issuer": url + "/realms/" + realmGoogle, "defaultScope": "openid email profile"}}
}

func adminKeycloak(t *testing.T, base, clave, metodo, camino string, cuerpo any) {
	t.Helper()
	resp, err := http.PostForm(base+"/realms/master/protocol/openid-connect/token",
		url.Values{"grant_type": {"password"}, "client_id": {"admin-cli"}, "username": {"admin"}, "password": {clave}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var tok struct {
		Valor string `json:"access_token"`
	}
	json.NewDecoder(resp.Body).Decode(&tok)
	b, _ := json.Marshal(cuerpo)
	r, _ := http.NewRequest(metodo, base+"/admin/realms"+camino, bytes.NewReader(b))
	r.Header.Set("Authorization", "Bearer "+tok.Valor)
	r.Header.Set("Content-Type", "application/json")
	if resp, err = http.DefaultClient.Do(r); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusConflict {
		t.Fatalf("keycloak %s %s: %d", metodo, camino, resp.StatusCode)
	}
}

// cuentaGoogle crea una persona en el Google simulado.
func (e *entorno) cuentaGoogle(correo string) {
	adminKeycloak(e.t, e.p.cfg.KeycloakURLInterna, os.Getenv("KEYCLOAK_ADMIN_CLAVE"), "POST", "/"+realmGoogle+"/users", map[string]any{
		"username": correo, "email": correo, "emailVerified": true, "enabled": true, "firstName": "Ana", "lastName": "Prueba",
		"credentials": []any{map[string]any{"type": "password", "value": claveBuena, "temporary": false}}})
}

func (e *entorno) navegador() *navegador { return nuevoNavegador(e.t, e.url) }

func (e *entorno) ejecutar(sql string, args ...any) {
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

// crearClave sigue el correo de Keycloak hasta dejar la contraseña creada.
func (e *entorno) crearClave(n *navegador, correo, clave string) pagina {
	e.t.Helper()
	p := n.abrir(reEnlace.FindString(e.recibido(correo)))
	p = n.enlace(p, "action-token")
	return n.enviar(p, "password-new", clave, "password-confirm", clave)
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
	return n.enviar(n.abrir("/auth/entrar"), "username", correo, "password", clave)
}
