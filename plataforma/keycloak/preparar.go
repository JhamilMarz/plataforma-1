package keycloak

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"

	"golang.org/x/oauth2"
)

//go:embed realm.json
var ajustes []byte

// Ajustes es lo que cambia entre entornos.
type Ajustes struct {
	URL                    string // dirección interna de Keycloak
	AdminClave             string
	WebClave, CuentasClave string
	URLPublica             string // de la plataforma
	Correo                 Correo
	GoogleID, GoogleClave  string         // vacíos si Google no está configurado
	Proveedor              map[string]any // si no es nil, reemplaza a Google. Lo usan las pruebas
}

// Correo es el servidor SMTP que usa Keycloak.
type Correo struct{ Servidor, Usuario, Clave, Remitente string }

// Preparar deja el realm como lo necesita la plataforma. Se ejecuta en cada
// despliegue: repetirlo no cambia nada, y así la configuración vive en el
// repositorio y no en clics de la consola.
func Preparar(ctx context.Context, a Ajustes) error {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, clienteHTTP())
	oc := oauth2.Config{ClientID: "admin-cli", Endpoint: oauth2.Endpoint{TokenURL: a.URL + "/realms/master/protocol/openid-connect/token"}}
	tok, err := oc.PasswordCredentialsToken(ctx, "admin", a.AdminClave)
	if err != nil {
		return fmt.Errorf("entrar a Keycloak como administrador: %w", err)
	}
	k := api{oc.Client(ctx, tok), a.URL + "/admin/realms"}

	if _, err := k.pedir(ctx, "GET", "/"+Realm, nil, &objeto{}); esEstado(err, http.StatusNotFound) {
		// Se crea vacío y el resto lo completan los pasos siguientes.
		if _, err := k.pedir(ctx, "POST", "", objeto{"realm": Realm, "enabled": true}, nil); err != nil {
			return err
		}
		// El token anterior no tiene permisos sobre un realm recién creado.
		if tok, err = oc.PasswordCredentialsToken(ctx, "admin", a.AdminClave); err != nil {
			return err
		}
		k.http = oc.Client(ctx, tok)
	} else if err != nil {
		return err
	}
	k.base += "/" + Realm

	for _, paso := range []struct {
		nombre string
		f      func(context.Context, api) error
	}{
		{"ajustes", a.realm}, {"perfil", perfil}, {"ingreso", ingreso}, {"google", a.google},
		{"clientes", a.clientes}, {"consolas", cerrarConsolas},
	} {
		if err := paso.f(ctx, k); err != nil {
			return fmt.Errorf("preparar Keycloak, %s: %w", paso.nombre, err)
		}
	}
	return nil
}

func (a Ajustes) realm(ctx context.Context, k api) error {
	r := objeto{}
	if err := json.Unmarshal(ajustes, &r); err != nil {
		return err
	}
	host, puerto, err := net.SplitHostPort(a.Correo.Servidor)
	if err != nil {
		return err
	}
	smtp := objeto{"host": host, "port": puerto, "from": a.Correo.Remitente, "fromDisplayName": "Plataforma"}
	if a.Correo.Usuario != "" {
		smtp["auth"], smtp["starttls"] = "true", "true"
		smtp["user"], smtp["password"] = a.Correo.Usuario, a.Correo.Clave
	}
	r["smtpServer"] = smtp
	_, err = k.pedir(ctx, "PUT", "", r, nil)
	return err
}

// perfil pide solo el correo y el nombre. La persona no puede cambiar el
// correo por su cuenta, porque con él se la invitó.
func perfil(ctx context.Context, k api) error {
	campo := func(nombre string, exigido bool, editan []string, valida objeto) objeto {
		c := objeto{"name": nombre, "displayName": "${" + nombre + "}", "validations": valida,
			"permissions": objeto{"view": []string{"admin", "user"}, "edit": editan}, "multivalued": false}
		if exigido {
			c["required"] = objeto{"roles": []string{"user"}}
		}
		return c
	}
	largo := objeto{"max": 254}
	_, err := k.pedir(ctx, "PUT", "/users/profile", objeto{"attributes": []objeto{
		campo("username", false, []string{"admin"}, objeto{"length": largo}),
		campo("email", true, []string{"admin"}, objeto{"email": objeto{}, "length": largo}),
		campo("firstName", false, []string{"admin", "user"}, objeto{"length": objeto{"max": 120}, "person-name-prohibited-characters": objeto{}}),
	}}, nil)
	return err
}

type ejecucion struct {
	ID, Requirement, ProviderID, DisplayName, AuthenticationConfig string
}

// ingreso ajusta los flujos que trae Keycloak.
func ingreso(ctx context.Context, k api) error {
	leer := func(flujo string) (es []ejecucion, err error) {
		_, err = k.pedir(ctx, "GET", "/authentication/flows/"+flujo+"/executions", nil, &es)
		return es, err
	}
	// El token dice cómo entró la persona (amr), para exigir el segundo
	// factor al super admin.
	es, err := leer("browser")
	if err != nil {
		return err
	}
	for proveedor, valor := range map[string]string{"auth-username-password-form": "pwd", "auth-otp-form": "otp"} {
		i := slices.IndexFunc(es, func(e ejecucion) bool { return e.ProviderID == proveedor })
		if i < 0 {
			return fmt.Errorf("el flujo browser no tiene %s", proveedor)
		}
		if es[i].AuthenticationConfig != "" {
			continue
		}
		if _, err := k.pedir(ctx, "POST", "/authentication/executions/"+es[i].ID+"/config", objeto{"alias": "amr-" + valor,
			"config": objeto{"default.reference.value": valor, "default.reference.maxAge": "28800"}}, nil); err != nil {
			return err
		}
	}
	// Recuperar la contraseña por correo no debe quitar el segundo factor.
	if es, err = leer("reset%20credentials"); err != nil {
		return err
	}
	for _, e := range es {
		if e.DisplayName == "Reset - Conditional OTP" && e.Requirement != "DISABLED" {
			if _, err := k.pedir(ctx, "PUT", "/authentication/flows/reset%20credentials/executions",
				objeto{"id": e.ID, "requirement": "DISABLED"}, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

const flujoGoogle = "google-existente"

// google permite entrar con Google solo a quien ya tiene cuenta. Enlazar por
// correo es seguro porque nadie puede registrarse por su cuenta y Google
// entrega el correo verificado.
func (a Ajustes) google(ctx context.Context, k api) error {
	var flujos []struct{ Alias string }
	if _, err := k.pedir(ctx, "GET", "/authentication/flows", nil, &flujos); err != nil {
		return err
	}
	if !slices.ContainsFunc(flujos, func(f struct{ Alias string }) bool { return f.Alias == flujoGoogle }) {
		if _, err := k.pedir(ctx, "POST", "/authentication/flows", objeto{"alias": flujoGoogle, "providerId": "basic-flow",
			"topLevel": true, "builtIn": false, "description": "Enlaza una cuenta existente"}, nil); err != nil {
			return err
		}
	}
	var es []ejecucion
	camino := "/authentication/flows/" + flujoGoogle + "/executions"
	if _, err := k.pedir(ctx, "GET", camino, nil, &es); err != nil {
		return err
	}
	for _, p := range []string{"idp-detect-existing-broker-user", "idp-auto-link"} {
		if slices.ContainsFunc(es, func(e ejecucion) bool { return e.ProviderID == p && e.Requirement == "REQUIRED" }) {
			continue
		}
		id, err := k.pedir(ctx, "POST", camino+"/execution", objeto{"provider": p}, nil)
		if err != nil {
			return err
		}
		if _, err := k.pedir(ctx, "PUT", camino, objeto{"id": id, "requirement": "REQUIRED"}, nil); err != nil {
			return err
		}
	}

	idp := a.Proveedor
	if idp == nil {
		if a.GoogleID == "" {
			_, err := k.pedir(ctx, "DELETE", "/identity-provider/instances/google", nil, nil)
			if esEstado(err, http.StatusNotFound) {
				return nil
			}
			return err
		}
		idp = objeto{"providerId": "google", "config": objeto{"clientId": a.GoogleID, "clientSecret": a.GoogleClave,
			"defaultScope": "openid email profile", "syncMode": "IMPORT"}}
	}
	idp["alias"], idp["displayName"], idp["enabled"] = "google", "Google", true
	idp["trustEmail"], idp["storeToken"] = true, false
	idp["firstBrokerLoginFlowAlias"] = flujoGoogle
	_, err := k.pedir(ctx, "PUT", "/identity-provider/instances/google", idp, nil)
	if esEstado(err, http.StatusNotFound) {
		_, err = k.pedir(ctx, "POST", "/identity-provider/instances", idp, nil)
	}
	return err
}

func (a Ajustes) clientes(ctx context.Context, k api) error {
	_, err := guardarCliente(ctx, k, objeto{
		"clientId": ClienteWeb, "name": "Plataforma", "secret": a.WebClave, "publicClient": false,
		"standardFlowEnabled": true, "directAccessGrantsEnabled": false, "implicitFlowEnabled": false,
		"fullScopeAllowed": false, "baseUrl": a.URLPublica + "/auth/entrar",
		"redirectUris": []string{a.URLPublica + "/auth/retorno", a.URLPublica + "/auth/entrar"},
		"webOrigins":   []string{},
		"attributes":   objeto{"pkce.code.challenge.method": "S256"},
		"protocolMappers": []objeto{{"name": "amr", "protocol": "openid-connect", "protocolMapper": "oidc-amr-mapper",
			"config": objeto{"id.token.claim": "true", "access.token.claim": "false"}}},
	})
	if err != nil {
		return err
	}
	id, err := guardarCliente(ctx, k, objeto{
		"clientId": ClienteCuentas, "secret": a.CuentasClave, "publicClient": false,
		"standardFlowEnabled": false, "directAccessGrantsEnabled": false, "serviceAccountsEnabled": true, "fullScopeAllowed": false,
	})
	if err != nil {
		return err
	}
	var cuenta struct{ ID string }
	if _, err := k.pedir(ctx, "GET", "/clients/"+id+"/service-account-user", nil, &cuenta); err != nil {
		return err
	}
	var gestion []struct{ ID string }
	if _, err := k.pedir(ctx, "GET", "/clients?clientId=realm-management", nil, &gestion); err != nil || len(gestion) != 1 {
		return fmt.Errorf("buscar realm-management: %w", err)
	}
	rol := objeto{}
	if _, err := k.pedir(ctx, "GET", "/clients/"+gestion[0].ID+"/roles/manage-users", nil, &rol); err != nil {
		return err
	}
	// El permiso se da a la cuenta y también al cliente que la usa.
	for _, camino := range []string{"/users/" + cuenta.ID + "/role-mappings", "/clients/" + id + "/scope-mappings"} {
		if _, err := k.pedir(ctx, "POST", camino+"/clients/"+gestion[0].ID, []objeto{rol}, nil); err != nil {
			return err
		}
	}
	// Desde la versión 26.8.2, Keycloak exige este alcance para usar su API.
	var alcances []struct{ ID, Name string }
	if _, err := k.pedir(ctx, "GET", "/client-scopes", nil, &alcances); err != nil {
		return err
	}
	for _, x := range alcances {
		if x.Name == "kc-admin-api" {
			_, err := k.pedir(ctx, "PUT", "/clients/"+id+"/default-client-scopes/"+x.ID, nil, nil)
			return err
		}
	}
	return errors.New("Keycloak no tiene el alcance kc-admin-api")
}

func guardarCliente(ctx context.Context, k api, c objeto) (string, error) {
	var hay []struct{ ID string }
	if _, err := k.pedir(ctx, "GET", "/clients?clientId="+c["clientId"].(string), nil, &hay); err != nil {
		return "", err
	}
	if len(hay) == 0 {
		return k.pedir(ctx, "POST", "/clients", c, nil)
	}
	delete(c, "protocolMappers") // se crean con el cliente
	_, err := k.pedir(ctx, "PUT", "/clients/"+hay[0].ID, c, nil)
	return hay[0].ID, err
}

// cerrarConsolas quita del realm las pantallas de cuenta y administración de
// Keycloak, que nadie debe usar.
func cerrarConsolas(ctx context.Context, k api) error {
	for _, c := range []string{"account-console", "security-admin-console", "admin-cli"} {
		if _, err := guardarCliente(ctx, k, objeto{"clientId": c, "enabled": false}); err != nil {
			return err
		}
	}
	return nil
}
