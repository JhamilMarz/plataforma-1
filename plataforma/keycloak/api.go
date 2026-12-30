// Package keycloak habla con la API de administración de Keycloak: prepara el
// realm al desplegar y crea cuentas cuando se acepta una invitación.
package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// Realm es el espacio de Keycloak donde viven todas las cuentas.
const Realm = "plataforma"

// Clientes registrados en Keycloak.
const (
	ClienteWeb     = "plataforma-web"     // inicia sesiones
	ClienteCuentas = "plataforma-cuentas" // solo administra cuentas
)

type objeto = map[string]any

// errHTTP es una respuesta de Keycloak distinta de 2xx.
type errHTTP struct {
	estado         int
	metodo, camino string
	cuerpo         string
}

func (e *errHTTP) Error() string {
	return fmt.Sprintf("keycloak: %s %s respondió %d: %s", e.metodo, e.camino, e.estado, e.cuerpo)
}

func esEstado(err error, estado int) bool {
	var e *errHTTP
	return errors.As(err, &e) && e.estado == estado
}

type api struct {
	http *http.Client
	base string // .../admin/realms
}

// pedir llama a la API y devuelve el id de lo creado, si lo hay.
func (a api) pedir(ctx context.Context, metodo, camino string, cuerpo, dest any) (string, error) {
	var lector io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return "", err
		}
		lector = bytes.NewReader(b)
	}
	r, err := http.NewRequestWithContext(ctx, metodo, a.base+camino, lector)
	if err != nil {
		return "", err
	}
	r.Header.Set("Content-Type", "application/json")
	resp, err := a.http.Do(r)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		sinConsulta, _, _ := strings.Cut(camino, "?") // puede llevar un correo
		return "", &errHTTP{resp.StatusCode, metodo, sinConsulta, string(b)}
	}
	if dest != nil {
		return "", json.NewDecoder(resp.Body).Decode(dest)
	}
	if l := resp.Header.Get("Location"); l != "" {
		return path.Base(l), nil
	}
	return "", nil
}

func clienteHTTP() *http.Client { return &http.Client{Timeout: 10 * time.Second} }

// Cuentas administra las cuentas de las personas.
type Cuentas struct {
	api        api
	urlPublica string
}

// NuevasCuentas usa la dirección interna de Keycloak. urlPublica es la de la
// plataforma, a donde vuelve la persona.
func NuevasCuentas(urlKeycloak, clave, urlPublica string) *Cuentas {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, clienteHTTP())
	c := clientcredentials.Config{ClientID: ClienteCuentas, ClientSecret: clave,
		TokenURL: urlKeycloak + "/realms/" + Realm + "/protocol/openid-connect/token"}
	h := c.Client(ctx)
	h.Timeout = 10 * time.Second
	return &Cuentas{api{h, urlKeycloak + "/admin/realms/" + Realm}, urlPublica}
}

// Invitar asegura la cuenta, exige el código de verificación al super admin y
// envía el enlace para crear la contraseña. Devuelve el id de la cuenta.
func (c *Cuentas) Invitar(ctx context.Context, correo, nombre string, superAdmin bool) (string, error) {
	id, err := c.asegurar(ctx, correo, nombre)
	if err != nil {
		return "", err
	}
	if superAdmin {
		if err := c.exigirDobleFactor(ctx, id); err != nil {
			return "", err
		}
	}
	return id, c.enviarCreacionDeClave(ctx, id, 30*time.Minute)
}

// asegurar devuelve el id de la cuenta con ese correo, y la crea si no
// existe. El correo se da por verificado porque la persona abrió el enlace que
// le llegó ahí.
func (c *Cuentas) asegurar(ctx context.Context, correo, nombre string) (string, error) {
	id, err := c.buscar(ctx, correo)
	if err != nil || id != "" {
		return id, err
	}
	id, err = c.api.pedir(ctx, "POST", "/users", objeto{"username": correo, "email": correo,
		"emailVerified": true, "enabled": true, "firstName": nombre}, nil)
	if esEstado(err, http.StatusConflict) { // la creó otra petición al mismo tiempo
		return c.buscar(ctx, correo)
	}
	return id, err
}

func (c *Cuentas) buscar(ctx context.Context, correo string) (string, error) {
	var us []struct{ ID string }
	_, err := c.api.pedir(ctx, "GET", "/users?exact=true&email="+url.QueryEscape(correo), nil, &us)
	if err != nil || len(us) == 0 {
		return "", err
	}
	return us[0].ID, nil
}

// exigirDobleFactor borra el código temporal anterior y obliga a configurar
// uno nuevo en el próximo ingreso.
func (c *Cuentas) exigirDobleFactor(ctx context.Context, id string) error {
	var creds []struct{ ID, Type string }
	if _, err := c.api.pedir(ctx, "GET", "/users/"+id+"/credentials", nil, &creds); err != nil {
		return err
	}
	for _, x := range creds {
		if x.Type != "otp" {
			continue
		}
		if _, err := c.api.pedir(ctx, "DELETE", "/users/"+id+"/credentials/"+x.ID, nil, nil); err != nil {
			return err
		}
	}
	return c.cambiar(ctx, id, objeto{"requiredActions": []string{"CONFIGURE_TOTP"}})
}

// cambiar actualiza campos. Keycloak valida el usuario completo, así que
// primero se lee.
func (c *Cuentas) cambiar(ctx context.Context, id string, campos objeto) error {
	u := objeto{}
	if _, err := c.api.pedir(ctx, "GET", "/users/"+id, nil, &u); err != nil {
		return err
	}
	for k, v := range campos {
		u[k] = v
	}
	_, err := c.api.pedir(ctx, "PUT", "/users/"+id, u, nil)
	return err
}

// enviarCreacionDeClave pide a Keycloak que envíe el enlace para crear la
// contraseña, que así nunca pasa por la plataforma.
func (c *Cuentas) enviarCreacionDeClave(ctx context.Context, id string, vence time.Duration) error {
	q := url.Values{"client_id": {ClienteWeb}, "redirect_uri": {c.urlPublica + "/auth/entrar"},
		"lifespan": {fmt.Sprint(int(vence.Seconds()))}}
	_, err := c.api.pedir(ctx, "PUT", "/users/"+id+"/execute-actions-email?"+q.Encode(), []string{"UPDATE_PASSWORD"}, nil)
	return err
}
