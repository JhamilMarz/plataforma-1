package plataforma

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"plataforma/plataforma/keycloak"
	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

//go:embed migraciones/*.sql
var migraciones embed.FS

// Migrar deja la base al día.
func Migrar(ctx context.Context, url string, modulos ...sdk.Modulo) error {
	return anfitrion.MigrarCon(ctx, url, []anfitrion.Esquema{{Nombre: "plataforma", Archivos: migraciones}}, modulos...)
}

// Preparar aplica las migraciones y configura Keycloak. Se ejecuta en cada
// despliegue, antes de arrancar. Es lo único que usa las claves de
// administración.
func Preparar(ctx context.Context, c Config, modulos ...sdk.Modulo) error {
	clave := os.Getenv("KEYCLOAK_ADMIN_CLAVE")
	if c.MigradorURL == "" || clave == "" {
		return errors.New("preparar necesita BD_MIGRADOR_URL y KEYCLOAK_ADMIN_CLAVE")
	}
	if err := Migrar(ctx, c.MigradorURL, modulos...); err != nil {
		return err
	}
	return keycloak.Preparar(ctx, c.ajustesKeycloak(clave))
}

// Plataforma atiende todas las peticiones.
type Plataforma struct {
	cfg         Config
	bd          *pgxpool.Pool
	log         *slog.Logger
	fallos      anfitrion.Fallos
	cuentas     *keycloak.Cuentas
	oauth       oauth2.Config
	verificador *oidc.IDTokenVerifier
	emisor      string
	urlCierre   string
	http        *http.Client
	modulos     *anfitrion.Servidor
	manifiestos []sdk.Manifiesto
	instalados  map[string]sdk.Modulo // por id
	// Correos por empresa, para que nadie use la plataforma para hacer spam.
	limiteCorreos *limite
	manejador     http.Handler
}

// Nueva se conecta a Keycloak y arma las rutas.
func Nueva(ctx context.Context, c Config, bd *pgxpool.Pool, log *slog.Logger, modulos ...sdk.Modulo) (*Plataforma, error) {
	p := &Plataforma{cfg: c, bd: bd, log: log, fallos: anfitrion.Fallos{Log: log, Detallado: !c.EsProduccion()},
		cuentas: keycloak.NuevasCuentas(c.KeycloakURLInterna, c.CuentasClave, c.URLPublica),
		emisor:  c.KeycloakURL + "/realms/" + keycloak.Realm, http: &http.Client{Timeout: 10 * time.Second}, limiteCorreos: nuevoLimite(50, time.Hour)}
	var err error
	if p.modulos, err = anfitrion.Nuevo(ctx, bd, p, p.fallos, modulos...); err != nil {
		return nil, err
	}
	p.manifiestos, p.instalados = p.modulos.Manifiestos(), map[string]sdk.Modulo{}
	for _, m := range modulos {
		man, err := sdk.LeerManifiesto(m.Archivos())
		if err != nil {
			return nil, err
		}
		p.instalados[man.ID] = m
	}

	// El backend llega a Keycloak por la red interna, pero los tokens los
	// firma con su dirección pública.
	octx := oidc.InsecureIssuerURLContext(oidc.ClientContext(ctx, p.http), p.emisor)
	prov, err := oidc.NewProvider(octx, c.KeycloakURLInterna+"/realms/"+keycloak.Realm)
	if err != nil {
		return nil, fmt.Errorf("conectar con Keycloak: %w", err)
	}
	var extra struct {
		Cierre string `json:"end_session_endpoint"`
	}
	if err := prov.Claims(&extra); err != nil {
		return nil, err
	}
	p.urlCierre = extra.Cierre
	if resto, ok := strings.CutPrefix(p.urlCierre, c.KeycloakURL+"/"); ok {
		p.urlCierre = c.KeycloakURLInterna + "/" + resto
	}
	p.oauth = oauth2.Config{ClientID: keycloak.ClienteWeb, ClientSecret: c.WebClave, Endpoint: prov.Endpoint(),
		RedirectURL: c.URLPublica + "/auth/retorno", Scopes: []string{oidc.ScopeOpenID}}
	p.verificador = prov.VerifierContext(oidc.ClientContext(context.Background(), p.http), &oidc.Config{ClientID: keycloak.ClienteWeb})
	p.manejador = p.rutas()
	return p, nil
}

func (p *Plataforma) ServeHTTP(w http.ResponseWriter, r *http.Request) { p.manejador.ServeHTTP(w, r) }

func (p *Plataforma) rutas() http.Handler {
	mux := http.NewServeMux()
	poner := func(patron string, f func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(patron, func(w http.ResponseWriter, r *http.Request) {
			ctx, cancelar := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancelar()
			if err := f(w, r.WithContext(ctx)); err != nil {
				p.fallos.Responder(w, r, err)
			}
		})
	}
	// Lo que se puede pedir sin sesión tiene un límite por dirección. Es amplio
	// porque una oficina entera suele compartir una; adivinar contraseñas lo
	// frena Keycloak, por cuenta.
	abierta := nuevoLimite(120, time.Minute)
	limitada := func(f func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			if !abierta.permitir(p.ip(r)) {
				return &sdk.Error{Estado: 429, Codigo: "demasiadas_peticiones", Mensaje: "Hiciste muchos intentos. Espera un minuto y vuelve a probar."}
			}
			return f(w, r)
		}
	}
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		if err := p.bd.Ping(r.Context()); err != nil {
			http.Error(w, "sin base", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("bien"))
	})
	poner("GET /auth/entrar", limitada(p.entrar))
	poner("GET /auth/retorno", limitada(p.retorno))
	poner("POST /auth/salir", p.salir)
	poner("POST /auth/demo", limitada(p.entrarDemo))
	poner("GET /api/opciones", p.opciones)
	poner("GET /api/yo", p.yo)
	poner("POST /api/invitacion/ver", limitada(p.verInvitacion))
	poner("POST /api/invitacion/aceptar", limitada(p.aceptarInvitacion))
	p.rutasEquipo(poner)
	p.rutasAdministracion(poner)
	mux.Handle("/api/t/", p.modulos)
	poner("/api/", func(http.ResponseWriter, *http.Request) error { return sdk.ErrNoEncontrado() })
	mux.HandleFunc("/", anfitrion.Pagina(p.cfg.Web))

	h := anfitrion.Defensas(mux)
	if !strings.HasPrefix(p.cfg.URLPublica, "https://") {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		h.ServeHTTP(w, r)
	})
}

// opciones dice qué formas de entrar hay, para dibujar los botones.
func (p *Plataforma) opciones(w http.ResponseWriter, r *http.Request) error {
	demo, err := p.hayDemo(r.Context())
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, map[string]bool{"google": p.cfg.GoogleID != "", "demo": demo})
}

// consulta es lo común a una conexión y a una transacción.
type consulta interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// auditar registra lo que pasa en la plataforma, sin datos personales.
func auditar(ctx context.Context, q consulta, e evento) error {
	_, err := q.Exec(ctx, `INSERT INTO plataforma.auditoria (usuario_id, tenant_id, accion, objeto) VALUES ($1, $2, $3, $4)`, e.usuario, e.tenant, e.accion, e.objeto)
	return err
}

// evento es algo que pasó en la plataforma. usuario es nil si se hizo desde la
// terminal, y tenant si no corresponde a una empresa.
type evento struct {
	usuario, tenant *string
	accion, objeto  string
}
