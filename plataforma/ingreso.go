package plataforma

import (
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
	Vence                              time.Time
}

const duraIntento = 30 * time.Minute

var contextoIntento = []byte("ingreso")

// entrar envía a Keycloak. ?metodo=google va directo a Google, y
// ?metodo=codigo pide todo de nuevo, para usar el código de verificación.
func (p *Plataforma) entrar(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	i := intento{Estado: nuevoCodigo(), Nonce: nuevoCodigo(), Verificador: oauth2.GenerateVerifier(),
		Volver: destinoSeguro(q.Get("volver")), Vence: time.Now().Add(duraIntento)}
	b, err := json.Marshal(i)
	if err != nil {
		return err
	}
	p.ponerCookie(w, "ingreso", base64.RawURLEncoding.EncodeToString(p.cifrar(b, contextoIntento)), duraIntento)
	op := []oauth2.AuthCodeOption{oidc.Nonce(i.Nonce), oauth2.S256ChallengeOption(i.Verificador)}
	switch q.Get("metodo") {
	case "google":
		op = append(op, oauth2.SetAuthURLParam("kc_idp_hint", "google"))
	case "codigo":
		op = append(op, oauth2.SetAuthURLParam("prompt", "login"))
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, p.oauth.AuthCodeURL(i.Estado, op...), http.StatusSeeOther)
	return nil
}

// destinoSeguro acepta solo páginas de esta plataforma.
func destinoSeguro(v string) string {
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") || strings.ContainsAny(v, "\\\r\n\t") {
		return "/"
	}
	return v
}

// retorno recibe a la persona desde Keycloak y abre su sesión. Los fallos se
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
	octx := oidc.ClientContext(ctx, p.http)
	tok, err := p.oauth.Exchange(octx, q.Get("code"), oauth2.VerifierOption(i.Verificador))
	if err != nil {
		p.log.Warn("Keycloak rechazó un código de ingreso")
		return avisar("reintentar")
	}
	crudo, _ := tok.Extra("id_token").(string)
	id, err := p.verificador.Verify(octx, crudo)
	if err != nil || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(i.Nonce)) != 1 {
		p.log.Warn("token de identidad inválido")
		return avisar("reintentar")
	}
	var datos struct{ AMR []string }
	if err := id.Claims(&datos); err != nil {
		return err
	}

	var usuario string
	var superAdmin, activo bool
	err = p.bd.QueryRow(ctx, `
		SELECT u.id::text, u.super_admin, u.activo FROM plataforma.identidad i JOIN plataforma.usuario u ON u.id = i.usuario_id
		WHERE i.emisor = $1 AND i.sujeto = $2`, p.emisor, id.Subject).Scan(&usuario, &superAdmin, &activo)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if !activo { // tampoco existe
		p.cerrarEnKeycloak(ctx, tok.RefreshToken)
		return avisar("sin_cuenta")
	}
	// Al volver a entrar, la sesión anterior de este navegador ya no sirve.
	if anterior := p.cookie(r, "sesion"); anterior != "" {
		if _, err := p.bd.Exec(ctx, `DELETE FROM plataforma.sesion WHERE huella = $1`, huella(anterior)); err != nil {
			return err
		}
	}
	dura := duracionUsuario
	if superAdmin {
		dura = duracionSuperAdmin
	}
	if err := p.abrirSesion(ctx, w, sesionNueva{usuario, slices.Contains(datos.AMR, "otp"), dura, tok}); err != nil {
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
