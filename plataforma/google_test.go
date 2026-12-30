package plataforma

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"crypto/rand"
	"crypto/rsa"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// googleSimulado entra como el correo que se escriba en su única pantalla.
type googleSimulado struct {
	*httptest.Server
	sinVerificar string
}

func nuevoGoogle(t *testing.T, retorno string) *googleSimulado {
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	firma, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: clave, KeyID: "1"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := &googleSimulado{}
	emitidos := map[string]url.Values{}
	mux := http.NewServeMux()
	g.Server = httptest.NewServer(mux)
	t.Cleanup(g.Close)
	responder := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		responder(w, map[string]any{"issuer": g.URL, "authorization_endpoint": g.URL + "/entrar", "token_endpoint": g.URL + "/token",
			"jwks_uri": g.URL + "/claves", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("GET /claves", func(w http.ResponseWriter, r *http.Request) {
		responder(w, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: clave.Public(), KeyID: "1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("GET /entrar", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<form action="/entrar?` + html.EscapeString(r.URL.RawQuery) + `"></form>`))
	})
	mux.HandleFunc("POST /entrar", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("redirect_uri") != retorno || q.Get("client_id") != "simulado" || !strings.Contains(q.Get("scope"), "email") {
			http.Error(w, "petición inválida", 400)
			return
		}
		q.Set("correo", r.PostFormValue("correo"))
		codigo := nuevoCodigo()
		emitidos[codigo] = q
		http.Redirect(w, r, retorno+"?"+url.Values{"code": {codigo}, "state": {q.Get("state")}}.Encode(), http.StatusSeeOther)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		q := emitidos[r.PostFormValue("code")]
		if q == nil || r.PostFormValue("code_verifier") == "" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		correo := q.Get("correo")
		id, err := jwt.Signed(firma).Claims(map[string]any{"iss": g.URL, "aud": "simulado", "sub": "g-" + correo, "nonce": q.Get("nonce"),
			"email": correo, "email_verified": correo != g.sinVerificar, "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix()}).Serialize()
		if err != nil {
			t.Error(err)
		}
		responder(w, map[string]any{"access_token": "x", "token_type": "Bearer", "expires_in": 3600, "id_token": id})
	})
	return g
}
