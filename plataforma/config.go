// Package plataforma es la parte común a todos los negocios: identidad,
// sesiones y acceso. Los módulos no la importan ni saben que existe.
package plataforma

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"plataforma/plataforma/correo"
	"plataforma/plataforma/keycloak"
)

// Config sale de las variables de entorno. Están explicadas en .env.example.
type Config struct {
	Entorno               string
	MigradorURL, AppURL   string
	Direccion, Web        string
	URLPublica            string // la que ve el navegador, sin / final
	KeycloakURL           string // la que ve el navegador
	KeycloakURLInterna    string // la que usa el backend
	WebClave              string
	CuentasClave          string
	ClaveSesiones         []byte
	Correo                correo.Servidor
	CorreoKeycloak        string // el mismo servidor, visto desde Keycloak
	GoogleID, GoogleClave string
}

// EsProduccion activa las exigencias de un servidor público.
func (c Config) EsProduccion() bool { return c.Entorno == "produccion" }

// LeerConfig informa juntas todas las variables que faltan o no sirven.
func LeerConfig() (Config, error) {
	var errs []error
	exigir := func(n string) string {
		v := os.Getenv(n)
		if v == "" {
			errs = append(errs, fmt.Errorf("falta la variable %s (mira .env.example)", n))
		}
		return v
	}
	direccion := func(n string) string {
		v := strings.TrimSuffix(exigir(n), "/")
		if u, err := url.Parse(v); v != "" && (err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https")) {
			errs = append(errs, fmt.Errorf("%s debe ser una dirección como https://ejemplo.com", n))
		}
		return v
	}
	c := Config{
		Entorno: exigir("ENTORNO"), MigradorURL: os.Getenv("BD_MIGRADOR_URL"), AppURL: exigir("BD_APP_URL"),
		Direccion: exigir("PLATAFORMA_DIRECCION"), Web: exigir("PLATAFORMA_WEB"), URLPublica: direccion("PLATAFORMA_URL"),
		KeycloakURL: direccion("KEYCLOAK_URL"), KeycloakURLInterna: direccion("KEYCLOAK_URL_INTERNA"),
		WebClave: exigir("KEYCLOAK_WEB_CLAVE"), CuentasClave: exigir("KEYCLOAK_CUENTAS_CLAVE"),
		Correo: correo.Servidor{Direccion: exigir("SMTP_SERVIDOR"), Usuario: os.Getenv("SMTP_USUARIO"),
			Clave: os.Getenv("SMTP_CLAVE"), Remitente: exigir("SMTP_REMITENTE")},
		CorreoKeycloak: exigir("KEYCLOAK_SMTP_SERVIDOR"),
		GoogleID:       os.Getenv("GOOGLE_CLIENTE_ID"), GoogleClave: os.Getenv("GOOGLE_CLIENTE_CLAVE"),
	}
	var err error
	if c.ClaveSesiones, err = base64.StdEncoding.DecodeString(exigir("CLAVE_SESIONES")); err != nil || len(c.ClaveSesiones) != 32 {
		errs = append(errs, errors.New("CLAVE_SESIONES debe tener 32 bytes en base64: openssl rand -base64 32"))
	}
	if (c.GoogleID == "") != (c.GoogleClave == "") {
		errs = append(errs, errors.New("GOOGLE_CLIENTE_ID y GOOGLE_CLIENTE_CLAVE van juntas"))
	}
	switch c.Entorno {
	case "desarrollo", "pruebas", "":
	case "produccion":
		errs = append(errs, c.revisarProduccion()...)
	default:
		errs = append(errs, fmt.Errorf("ENTORNO=%s no existe: usa desarrollo, pruebas o produccion", c.Entorno))
	}
	return c, errors.Join(errs...)
}

func (c Config) revisarProduccion() (errs []error) {
	if !strings.HasPrefix(c.URLPublica, "https://") || !strings.HasPrefix(c.KeycloakURL, "https://") {
		errs = append(errs, errors.New("en producción, PLATAFORMA_URL y KEYCLOAK_URL deben usar https"))
	}
	if c.Correo.Usuario == "" || c.Correo.Clave == "" {
		errs = append(errs, errors.New("en producción, SMTP_USUARIO y SMTP_CLAVE son obligatorias"))
	}
	for _, v := range []string{c.MigradorURL, c.AppURL, c.WebClave, c.CuentasClave, string(c.ClaveSesiones), os.Getenv("KEYCLOAK_ADMIN_CLAVE")} {
		if strings.Contains(v, "solo_desarrollo") || strings.Contains(v, "solo_pruebas") {
			return append(errs, errors.New("en producción no se pueden usar las claves de ejemplo"))
		}
	}
	return errs
}

func (c Config) ajustesKeycloak(adminClave string) keycloak.Ajustes {
	return keycloak.Ajustes{URL: c.KeycloakURLInterna, AdminClave: adminClave, WebClave: c.WebClave, CuentasClave: c.CuentasClave,
		URLPublica: c.URLPublica, GoogleID: c.GoogleID, GoogleClave: c.GoogleClave,
		Correo: keycloak.Correo{Servidor: c.CorreoKeycloak, Usuario: c.Correo.Usuario, Clave: c.Correo.Clave, Remitente: c.Correo.Remitente}}
}
