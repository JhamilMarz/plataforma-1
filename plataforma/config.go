// Package plataforma es la parte común a todos los negocios: identidad,
// sesiones y acceso. Los módulos no la importan ni saben que existe.
package plataforma

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"plataforma/plataforma/correo"
	"plataforma/sdk/anfitrion"
)

// Config sale de las variables de entorno. Están explicadas en .env.example.
type Config struct {
	Entorno               string
	MigradorURL, AppURL   string
	Direccion, Web        string
	Archivos              string                 // carpeta de lo que suben los módulos
	ArchivosMaximo        int64                  // en bytes, entre todas las empresas
	Nube                  anfitrion.OpcionesNube // vacía: los archivos quedan en la carpeta
	URLPublica            string                 // la que ve el navegador, sin / final
	Identidad             string                 // rauthy o keycloak
	IdentidadURL          string                 // la que ve el navegador
	IdentidadURLInterna   string                 // la que usa el backend
	WebClave              string
	CuentasClave          string
	ClaveSesiones         []byte
	Correo                correo.Servidor
	IdentidadSMTP         string // el mismo servidor de correo, visto desde Keycloak
	GoogleID, GoogleClave string
	GoogleEmisor          string // solo lo cambian las pruebas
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
		Direccion: exigir("PLATAFORMA_DIRECCION"), Web: exigir("PLATAFORMA_WEB"), Archivos: exigir("ARCHIVOS_CARPETA"), URLPublica: direccion("PLATAFORMA_URL"),
		Identidad: exigir("IDENTIDAD"), IdentidadURL: direccion("IDENTIDAD_URL"), IdentidadURLInterna: direccion("IDENTIDAD_URL_INTERNA"),
		WebClave: exigir("IDENTIDAD_WEB_CLAVE"), CuentasClave: exigir("IDENTIDAD_CUENTAS_CLAVE"),
		Correo: correo.Servidor{Direccion: exigir("SMTP_SERVIDOR"), Usuario: os.Getenv("SMTP_USUARIO"),
			Clave: os.Getenv("SMTP_CLAVE"), Remitente: exigir("SMTP_REMITENTE")},
		GoogleEmisor: "https://accounts.google.com",
		GoogleID:     os.Getenv("GOOGLE_CLIENTE_ID"), GoogleClave: os.Getenv("GOOGLE_CLIENTE_CLAVE"),
	}
	switch c.Identidad {
	case "rauthy", "":
	case "keycloak":
		c.IdentidadSMTP = exigir("KEYCLOAK_SMTP_SERVIDOR")
	default:
		errs = append(errs, fmt.Errorf("IDENTIDAD=%s no existe: usa rauthy o keycloak", c.Identidad))
	}
	gb, err := strconv.Atoi(exigir("ARCHIVOS_MAXIMO_GB"))
	if err != nil || gb < 1 {
		errs = append(errs, errors.New("ARCHIVOS_MAXIMO_GB debe ser un número entero, desde 1"))
	}
	c.ArchivosMaximo = int64(gb) << 30
	c.Nube = anfitrion.OpcionesNube{URL: os.Getenv("ARCHIVOS_S3_URL"), Region: os.Getenv("ARCHIVOS_S3_REGION"),
		ID: os.Getenv("ARCHIVOS_S3_ACCESS_KEY_ID"), Clave: os.Getenv("ARCHIVOS_S3_SECRET_ACCESS_KEY"), Carpeta: c.Archivos, Maximo: c.ArchivosMaximo}
	if err := c.Nube.Revisar(); err != nil {
		errs = append(errs, err)
	}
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
	if !strings.HasPrefix(c.URLPublica, "https://") || !strings.HasPrefix(c.IdentidadURL, "https://") {
		errs = append(errs, errors.New("en producción, PLATAFORMA_URL e IDENTIDAD_URL deben usar https"))
	}
	if c.Nube.Activa() && !strings.HasPrefix(c.Nube.URL, "https://") {
		errs = append(errs, errors.New("en producción, ARCHIVOS_S3_URL debe usar https"))
	}
	if c.Correo.Usuario == "" || c.Correo.Clave == "" {
		errs = append(errs, errors.New("en producción, SMTP_USUARIO y SMTP_CLAVE son obligatorias"))
	}
	for _, v := range []string{c.MigradorURL, c.AppURL, c.WebClave, c.CuentasClave, string(c.ClaveSesiones), os.Getenv("IDENTIDAD_ADMIN_CLAVE")} {
		if strings.Contains(v, "solo_desarrollo") || strings.Contains(v, "solo_pruebas") {
			return append(errs, errors.New("en producción no se pueden usar las claves de ejemplo"))
		}
	}
	return errs
}
