package plataforma

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"plataforma/plataforma/keycloak"
	"plataforma/plataforma/rauthy"
)

// El proveedor de identidad guarda las contraseñas y confirma quién entra.
// IDENTIDAD elige cuál: Rauthy cabe en un servidor pequeño y Keycloak tiene
// más funciones. Todo lo que los distingue está en este archivo y en sus dos
// paquetes.

const clienteWeb = keycloak.ClienteWeb // se llama igual en los dos

// cuentas crea la cuenta de quien acepta una invitación, envía el enlace para
// elegir cómo entrar y devuelve su id.
type cuentas interface {
	Invitar(ctx context.Context, correo, nombre string, superAdmin bool) (string, error)
}

func (c Config) esRauthy() bool { return c.Identidad == "rauthy" }

func (c Config) emisor() string {
	if c.esRauthy() {
		return c.IdentidadURL + "/auth/v1/"
	}
	return c.IdentidadURL + "/realms/" + keycloak.Realm
}

func (c Config) cuentas() cuentas {
	if c.esRauthy() {
		return rauthy.NuevasCuentas(c.IdentidadURLInterna, c.CuentasClave)
	}
	return keycloak.NuevasCuentas(c.IdentidadURLInterna, c.CuentasClave, c.URLPublica)
}

// segundoFactor es cómo dice el token (amr) que la persona lo usó.
func (c Config) segundoFactor() string {
	if c.esRauthy() {
		return "mfa" // passkey
	}
	return "otp" // código de verificación
}

// prepararIdentidad es lo único que usa la clave de administración.
func (c Config) prepararIdentidad(ctx context.Context) error {
	clave := os.Getenv("IDENTIDAD_ADMIN_CLAVE")
	if clave == "" {
		return errors.New("preparar necesita IDENTIDAD_ADMIN_CLAVE")
	}
	if c.esRauthy() {
		return rauthy.Preparar(ctx, c.IdentidadURLInterna, clave)
	}
	return keycloak.Preparar(ctx, keycloak.Ajustes{URL: c.IdentidadURLInterna, AdminClave: clave, WebClave: c.WebClave, CuentasClave: c.CuentasClave,
		URLPublica: c.URLPublica, Correo: keycloak.Correo{Servidor: c.IdentidadSMTP, Usuario: c.Correo.Usuario, Clave: c.Correo.Clave, Remitente: c.Correo.Remitente}})
}

// ingresoOIDC es una forma de entrar.
type ingresoOIDC struct {
	emisor      string
	oauth       oauth2.Config
	verificador *oidc.IDTokenVerifier
	cierre      string // vacío en Google
}

// conectar lee la configuración pública del proveedor.
func (p *Plataforma) conectar(ctx context.Context) (*ingresoOIDC, error) {
	emisor := p.cfg.emisor()
	ctx = oidc.ClientContext(ctx, p.http)
	// El backend llega al proveedor por la red interna, pero los tokens los
	// firma con su dirección pública.
	interna := func(u string) string {
		if resto, ok := strings.CutPrefix(u, p.cfg.IdentidadURL+"/"); ok {
			return p.cfg.IdentidadURLInterna + "/" + resto
		}
		return u
	}
	prov, err := oidc.NewProvider(oidc.InsecureIssuerURLContext(ctx, emisor), interna(emisor))
	if err != nil {
		return nil, fmt.Errorf("conectar con el proveedor de identidad: %w", err)
	}
	var d struct {
		Entrar string   `json:"authorization_endpoint"`
		Token  string   `json:"token_endpoint"`
		Claves string   `json:"jwks_uri"`
		Cierre string   `json:"end_session_endpoint"`
		Firmas []string `json:"id_token_signing_alg_values_supported"`
	}
	if err := prov.Claims(&d); err != nil {
		return nil, err
	}
	c := oidc.ProviderConfig{IssuerURL: emisor, AuthURL: d.Entrar, TokenURL: interna(d.Token), JWKSURL: interna(d.Claves), Algorithms: []string{oidc.RS256}}
	i := p.nuevoIngreso(c.NewProvider(oidc.ClientContext(context.Background(), p.http)), emisor, clienteWeb, p.cfg.WebClave, oidc.ScopeOpenID)
	i.cierre = interna(d.Cierre)
	return i, nil
}

func (p *Plataforma) nuevoIngreso(prov *oidc.Provider, emisor, cliente, clave string, alcances ...string) *ingresoOIDC {
	punto := prov.Endpoint()
	punto.AuthStyle = oauth2.AuthStyleInHeader // los tres lo aceptan; adivinar repite peticiones
	return &ingresoOIDC{emisor: emisor,
		oauth:       oauth2.Config{ClientID: cliente, ClientSecret: clave, Endpoint: punto, RedirectURL: p.cfg.URLPublica + "/auth/retorno", Scopes: alcances},
		verificador: prov.VerifierContext(oidc.ClientContext(context.Background(), p.http), &oidc.Config{ClientID: cliente})}
}

// google se conecta la primera vez que alguien lo usa, para que la plataforma
// arranque aunque Google no responda. No pasa por el proveedor de identidad:
// así, cambiar de proveedor no afecta a quien entra con Google.
type google struct {
	mu      sync.Mutex
	ingreso *ingresoOIDC
}

func (p *Plataforma) conGoogle(ctx context.Context) (*ingresoOIDC, error) {
	p.google.mu.Lock()
	defer p.google.mu.Unlock()
	if p.google.ingreso == nil {
		prov, err := oidc.NewProvider(oidc.ClientContext(ctx, p.http), p.cfg.GoogleEmisor)
		if err != nil {
			return nil, fmt.Errorf("conectar con Google: %w", err)
		}
		p.google.ingreso = p.nuevoIngreso(prov, p.cfg.GoogleEmisor, p.cfg.GoogleID, p.cfg.GoogleClave, oidc.ScopeOpenID, "email", "profile")
	}
	return p.google.ingreso, nil
}

func clienteHTTP() *http.Client { return &http.Client{Timeout: 10 * time.Second} }
