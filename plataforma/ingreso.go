package plataforma

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

// intento es un ingreso a medias. Viaja cifrado en una cookie del navegador
// que lo empezó, así que nadie puede terminarlo desde otro.
type intento struct {
	Estado, Nonce, Verificador, Volver string
	Google                             bool
	Vence                              time.Time
	// Alta es la empresa que quiere registrar quien va a Google.
	Alta *altaEmpresa `json:",omitempty"`
}

const duraIntento = 30 * time.Minute

var contextoIntento = []byte("ingreso")

// entrar envía al proveedor de identidad. ?metodo=google va a Google, y
// ?metodo=codigo pide todo de nuevo, para usar el segundo factor.
func (p *Plataforma) entrar(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	i := nuevoIntento(destinoSeguro(q.Get("volver")), q.Get("metodo") == "google" && p.cfg.GoogleID != "")
	destino, err := p.empezarIngreso(r.Context(), w, i, q.Get("metodo") == "codigo")
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, destino, http.StatusSeeOther)
	return nil
}

func nuevoIntento(volver string, google bool) intento {
	return intento{Estado: nuevoCodigo(), Nonce: nuevoCodigo(), Verificador: oauth2.GenerateVerifier(),
		Volver: volver, Google: google, Vence: time.Now().Add(duraIntento)}
}

// empezarIngreso guarda el intento en el navegador y devuelve a dónde ir. Con
// deNuevo, el proveedor pide la contraseña aunque ya haya entrado.
func (p *Plataforma) empezarIngreso(ctx context.Context, w http.ResponseWriter, i intento, deNuevo bool) (string, error) {
	con, err := p.ingresoDe(ctx, i)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(i)
	if err != nil {
		return "", err
	}
	p.ponerCookie(w, "ingreso", base64.RawURLEncoding.EncodeToString(p.cifrar(b, contextoIntento)), duraIntento)
	op := []oauth2.AuthCodeOption{oidc.Nonce(i.Nonce), oauth2.S256ChallengeOption(i.Verificador)}
	if deNuevo {
		op = append(op, oauth2.SetAuthURLParam("prompt", "login"))
	}
	return con.oauth.AuthCodeURL(i.Estado, op...), nil
}

func (p *Plataforma) ingresoDe(ctx context.Context, i intento) (*ingresoOIDC, error) {
	if i.Google {
		return p.conGoogle(ctx)
	}
	return p.ingreso, nil
}

// destinoSeguro acepta solo páginas de esta plataforma.
func destinoSeguro(v string) string {
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") || strings.ContainsAny(v, "\\\r\n\t") {
		return "/"
	}
	return v
}

// retorno recibe a la persona de vuelta y abre su sesión. Los fallos se
// muestran en la página de entrada con un aviso.
func (p *Plataforma) retorno(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	avisar := func(aviso string) error {
		http.Redirect(w, r, "/entrar?aviso="+aviso, http.StatusSeeOther)
		return nil
	}
	i, ok := p.intentoDe(r)
	p.ponerCookie(w, "ingreso", "", -1)
	q := r.URL.Query()
	if !ok || subtle.ConstantTimeCompare([]byte(i.Estado), []byte(q.Get("state"))) != 1 {
		return avisar("reintentar")
	}
	if q.Get("error") != "" {
		return avisar("cancelado")
	}
	con, err := p.ingresoDe(ctx, i)
	if err != nil {
		return err
	}
	octx := oidc.ClientContext(ctx, p.http)
	tok, err := con.oauth.Exchange(octx, q.Get("code"), oauth2.VerifierOption(i.Verificador))
	if err != nil {
		p.log.Warn("el proveedor rechazó un código de ingreso")
		return avisar("reintentar")
	}
	crudo, _ := tok.Extra("id_token").(string)
	id, err := con.verificador.Verify(octx, crudo)
	if err != nil || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(i.Nonce)) != 1 {
		p.log.Warn("token de identidad inválido")
		return avisar("reintentar")
	}
	var datos struct {
		AMR        []string
		Correo     string `json:"email"`
		Verificado bool   `json:"email_verified"`
		Nombre     string `json:"name"`
	}
	if err := id.Claims(&datos); err != nil {
		return err
	}

	if i.Google && datos.Verificado {
		// Quien ya aceptó una invitación puede entrar con el Google de ese
		// mismo correo. Es seguro porque toda persona ya demostró que el suyo
		// lo es: abrió un enlace que le llegó, o entró con su Google.
		if _, err := p.bd.Exec(ctx, `INSERT INTO plataforma.identidad (emisor, sujeto, usuario_id)
			SELECT $1, $2, id FROM plataforma.usuario WHERE correo = lower($3) AND activo ON CONFLICT DO NOTHING`,
			con.emisor, id.Subject, datos.Correo); err != nil {
			return err
		}
	}
	var usuario string
	var superAdmin, activo bool
	err = p.bd.QueryRow(ctx, `
		SELECT u.id::text, u.super_admin, u.activo FROM plataforma.identidad i JOIN plataforma.usuario u ON u.id = i.usuario_id
		WHERE i.emisor = $1 AND i.sujeto = $2`, con.emisor, id.Subject).Scan(&usuario, &superAdmin, &activo)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	var cred *credencial
	if !i.Google {
		cred = &credencial{Refresh: tok.RefreshToken, ID: crudo, vence: tok.Expiry}
	}
	volver := i.Volver
	if i.Google && datos.Verificado && i.Alta != nil {
		// Registró su empresa antes de ir a Google. Puede que ya tuviera cuenta.
		correo, ok := normalizarCorreo(datos.Correo)
		if !ok {
			return avisar("sin_cuenta")
		}
		nombre, ok := nombrePersona(datos.Nombre)
		if !ok {
			nombre, _, _ = strings.Cut(correo, "@")
		}
		var slug string
		err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) (err error) {
			usuario, slug, err = p.registrarPersona(ctx, tx, con.emisor, id.Subject, correo, nombre, *i.Alta)
			return err
		})
		if errors.Is(err, errDemos) {
			return avisar("limite_demos")
		}
		if err != nil {
			return err
		}
		activo, volver = slug != "", "/t/"+slug
	} else if !activo && usuario == "" && !i.Google {
		slug := ""
		if usuario, slug, err = p.completarRegistro(ctx, con.emisor, id.Subject); err != nil {
			return err
		}
		activo, volver = slug != "", "/t/"+slug
	}
	if !activo { // tampoco existe
		p.cerrarEnProveedor(ctx, cred)
		return avisar("sin_cuenta")
	}
	// Al volver a entrar, la sesión anterior de este navegador ya no sirve.
	if anterior := p.cookie(r, "sesion"); anterior != "" {
		if _, err := p.bd.Exec(ctx, `DELETE FROM plataforma.sesion WHERE huella = $1`, huella(anterior)); err != nil {
			return err
		}
		p.memoria.vaciar()
	}
	dura := duracionUsuario
	if superAdmin {
		dura = duracionSuperAdmin
	}
	if err := p.abrirSesion(ctx, w, sesionNueva{usuario, !i.Google && slices.Contains(datos.AMR, p.cfg.segundoFactor()), dura, cred}); err != nil {
		return err
	}
	http.Redirect(w, r, volver, http.StatusSeeOther)
	return nil
}

func (p *Plataforma) intentoDe(r *http.Request) (i intento, ok bool) {
	b, err := base64.RawURLEncoding.DecodeString(p.cookie(r, "ingreso"))
	if err != nil {
		return i, false
	}
	if b, err = p.descifrar(b, contextoIntento); err != nil {
		return i, false
	}
	return i, json.Unmarshal(b, &i) == nil && time.Now().Before(i.Vence)
}
