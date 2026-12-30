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
}

const duraIntento = 30 * time.Minute

var contextoIntento = []byte("ingreso")

// entrar envía al proveedor de identidad. ?metodo=google va a Google, y
// ?metodo=codigo pide todo de nuevo, para usar el segundo factor.
func (p *Plataforma) entrar(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	i := intento{Estado: nuevoCodigo(), Nonce: nuevoCodigo(), Verificador: oauth2.GenerateVerifier(),
		Volver: destinoSeguro(q.Get("volver")), Google: q.Get("metodo") == "google" && p.cfg.GoogleID != "", Vence: time.Now().Add(duraIntento)}
	con, err := p.ingresoDe(r.Context(), i)
	if err != nil {
		return err
	}
	b, err := json.Marshal(i)
	if err != nil {
		return err
	}
	p.ponerCookie(w, "ingreso", base64.RawURLEncoding.EncodeToString(p.cifrar(b, contextoIntento)), duraIntento)
	op := []oauth2.AuthCodeOption{oidc.Nonce(i.Nonce), oauth2.S256ChallengeOption(i.Verificador)}
	if q.Get("metodo") == "codigo" {
		op = append(op, oauth2.SetAuthURLParam("prompt", "login"))
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, con.oauth.AuthCodeURL(i.Estado, op...), http.StatusSeeOther)
	return nil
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
	}
	if err := id.Claims(&datos); err != nil {
		return err
	}

	if i.Google && datos.Verificado {
		// Quien ya aceptó una invitación puede entrar con el Google de ese
		// mismo correo. Es seguro porque nadie se registra por su cuenta.
		if _, err := p.bd.Exec(ctx, `INSERT INTO plataforma.identidad (emisor, sujeto, usuario_id)
			SELECT $1, $2, id FROM plataforma.usuario WHERE correo = lower($3) AND activo AND NOT demo ON CONFLICT DO NOTHING`,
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
	http.Redirect(w, r, i.Volver, http.StatusSeeOther)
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
