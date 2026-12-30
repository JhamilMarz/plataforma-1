package plataforma

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/bits"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Las pantallas de Rauthy usan JavaScript. Aquí se hacen las mismas llamadas
// que ellas.

func esPantallaRauthy(p pagina) bool { return strings.HasPrefix(p.url.Path, "/auth/v1/") }

// sinSecure guarda las cookies de Rauthy, que exige https salvo en localhost.
// Los navegadores conocen esa excepción, pero el cliente de Go no.
type sinSecure struct{ http.CookieJar }

func (j sinSecure) SetCookies(u *url.URL, cs []*http.Cookie) {
	for _, c := range cs {
		c.Secure = false
	}
	j.CookieJar.SetCookies(u, cs)
}

type objeto = map[string]any

var (
	reCSRF      = regexp.MustCompile(`id="tpl_csrf_token">([^<]+)`)
	reRefrescar = regexp.MustCompile(`id="tpl_login_action">\s*Refresh\b`)
	rePwdCSRF   = regexp.MustCompile(`"csrf_token":"([^"]+)"`)
)

// rauthy hace una llamada y devuelve la respuesta, sin seguir a otra página.
func (n *navegador) rauthy(p pagina, metodo, ruta, cabecera, csrf string, cuerpo any) (pagina, string) {
	n.t.Helper()
	u, _ := p.url.Parse("/auth/v1" + ruta)
	b, _ := json.Marshal(cuerpo)
	r, _ := http.NewRequest(metodo, u.String(), bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", p.url.Scheme+"://"+p.url.Host)
	r.Header.Set(cabecera, csrf)
	var destino string
	c := *n.c
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.Transport = espia(func(r *http.Response) { destino = r.Header.Get("Location") })
	return (&navegador{n.t, n.base, &c}).hacer(r), destino
}

type espia func(*http.Response)

func (e espia) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		e(resp)
	}
	return resp, err
}

func (n *navegador) csrf(p pagina, re *regexp.Regexp) string {
	n.t.Helper()
	m := re.FindStringSubmatch(p.Cuerpo)
	if m == nil {
		n.t.Fatalf("%s respondió %d y no es la pantalla esperada: %s", p.url.Path, p.Estado, p.texto())
	}
	return m[1]
}

// prueba de trabajo: lo que Rauthy pide a cada navegador para encarecer los
// intentos automáticos.
func (n *navegador) trabajo(p pagina) string {
	r, _ := n.rauthy(p, "POST", "/pow", "X-Csrf-Token", "", nil)
	s := r.Cuerpo
	if len(s) < 4 {
		n.t.Fatalf("la prueba de trabajo respondió %d: %s", r.Estado, s)
	}
	dificultad, _ := strconv.Atoi(s[2:4])
	for ronda := range 4 {
		if ronda > 0 {
			s += ":"
		}
		for i := 0; ; i++ {
			h := sha256.Sum256([]byte(s + strconv.Itoa(i)))
			if bits.LeadingZeros64(binary.BigEndian.Uint64(h[:])) >= dificultad-2 {
				s += strconv.Itoa(i)
				break
			}
		}
	}
	return s
}

// sigueDentro dice si la persona ya tiene la sesión abierta en Rauthy.
func sigueDentro(p pagina) bool { return esPantallaRauthy(p) && reRefrescar.MatchString(p.Cuerpo) }

// continuar vuelve a la plataforma sin pedir nada, si la sesión sigue abierta.
func (n *navegador) continuar(p pagina) pagina {
	n.t.Helper()
	if !sigueDentro(p) {
		return p
	}
	r, destino := n.rauthy(p, "POST", "/oidc/authorize/refresh", "X-Csrf-Token", n.csrf(p, reCSRF), datosIngreso(p))
	if destino == "" {
		return r
	}
	return n.abrir(destino)
}

func datosIngreso(p pagina) objeto {
	q := p.url.Query()
	datos := objeto{"scopes": strings.Fields(q.Get("scope"))}
	for _, k := range []string{"client_id", "redirect_uri", "state", "nonce", "code_challenge", "code_challenge_method"} {
		datos[k] = q.Get(k)
	}
	return datos
}

// ingresar envía el correo, y la contraseña si la hay.
func (n *navegador) ingresar(p pagina, correo, clave string) (pagina, string) {
	n.t.Helper()
	datos := datosIngreso(p)
	datos["email"], datos["pow"] = correo, n.trabajo(p)
	if clave != "" {
		datos["password"] = clave
	}
	return n.rauthy(p, "POST", "/oidc/authorize", "X-Csrf-Token", n.csrf(p, reCSRF), datos)
}

func (n *navegador) entrarRauthy(p pagina, correo, clave string) pagina {
	n.t.Helper()
	r, destino := n.ingresar(p, correo, clave)
	if destino == "" {
		return r
	}
	return n.abrir(destino)
}

func (n *navegador) claveRauthy(enlace, clave string) {
	n.t.Helper()
	p := n.abrir(enlace)
	ruta := strings.TrimPrefix(path.Dir(p.url.Path), "/auth/v1")
	r, _ := n.rauthy(p, "PUT", ruta, "X-Pwd-Csrf-Token", n.csrf(p, rePwdCSRF), objeto{"magic_link_id": path.Base(p.url.Path), "password": clave})
	if r.Estado/100 != 2 {
		n.t.Fatalf("crear la contraseña respondió %d: %s", r.Estado, r.Cuerpo)
	}
}

var b64 = base64.RawURLEncoding.EncodeToString

// llave es una passkey, como la del teléfono.
type llave struct {
	id    []byte
	clave *ecdsa.PrivateKey
}

func datosCliente(tipo, reto string, p pagina) []byte {
	b, _ := json.Marshal(objeto{"type": tipo, "challenge": reto, "origin": p.url.Scheme + "://" + p.url.Host, "crossOrigin": false})
	return b
}

// Señales: presente y verificada (huella, rostro o PIN).
const presenteYVerificada = 0x05

func autenticador(p pagina, senales byte) []byte {
	h := sha256.Sum256([]byte(p.url.Hostname()))
	return append(h[:], senales, 0, 0, 0, 0)
}

// crearLlave sigue el enlace del correo y registra una passkey.
func (n *navegador) crearLlave(enlace string) *llave {
	n.t.Helper()
	p := n.abrir(enlace)
	csrf, magico := n.csrf(p, rePwdCSRF), path.Base(p.url.Path)
	usuario := strings.TrimSuffix(strings.TrimPrefix(path.Dir(p.url.Path), "/auth/v1"), "/reset")
	r, _ := n.rauthy(p, "POST", usuario+"/webauthn/register/start", "X-Pwd-Csrf-Token", csrf, objeto{"passkey_name": "telefono", "magic_link_id": magico})
	var inicio struct{ PublicKey struct{ Challenge string } }
	if err := json.Unmarshal([]byte(r.Cuerpo), &inicio); err != nil || inicio.PublicKey.Challenge == "" {
		n.t.Fatalf("empezar la passkey respondió %d: %s", r.Estado, r.Cuerpo)
	}

	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		n.t.Fatal(err)
	}
	l := &llave{id: []byte(nuevoCodigo()), clave: clave}
	punto, _ := clave.PublicKey.Bytes() // 4, x, y
	// Lo que sigue es CBOR escrito a mano, según la norma WebAuthn.
	aut := autenticador(p, presenteYVerificada|0x40) // trae una llave nueva
	aut = append(aut, make([]byte, 16)...)
	aut = binary.BigEndian.AppendUint16(aut, uint16(len(l.id)))
	aut = append(aut, l.id...)
	aut = append(aut, 0xa5, 0x01, 0x02, 0x03, 0x26, 0x20, 0x01, 0x21, 0x58, 32)
	aut = append(aut, punto[1:33]...)
	aut = append(aut, 0x22, 0x58, 32)
	aut = append(aut, punto[33:]...)
	objetoCBOR := append([]byte("\xa3\x63fmt\x64none\x67attStmt\xa0\x68authData\x58"), byte(len(aut)))
	objetoCBOR = append(objetoCBOR, aut...)

	r, _ = n.rauthy(p, "POST", usuario+"/webauthn/register/finish", "X-Pwd-Csrf-Token", csrf, objeto{"passkey_name": "telefono", "magic_link_id": magico,
		"data": l.credencial(objeto{"attestationObject": b64(objetoCBOR), "clientDataJSON": b64(datosCliente("webauthn.create", inicio.PublicKey.Challenge, p))})})
	if r.Estado/100 != 2 {
		n.t.Fatalf("crear la passkey respondió %d: %s", r.Estado, r.Cuerpo)
	}
	return l
}

func (l *llave) credencial(respuesta objeto) objeto {
	return objeto{"id": b64(l.id), "rawId": b64(l.id), "type": "public-key", "extensions": objeto{}, "response": respuesta}
}

// entrarConLlave entra solo con el correo y la passkey.
func (n *navegador) entrarConLlave(p pagina, correo string, l *llave) pagina {
	n.t.Helper()
	csrf := n.csrf(p, reCSRF)
	r, _ := n.ingresar(p, correo, "")
	m := regexp.MustCompile(`"code":"([^"]+)"`).FindStringSubmatch(r.Cuerpo)
	if m == nil {
		n.t.Fatalf("no pidió la passkey: %d %s", r.Estado, r.Cuerpo)
	}
	r, _ = n.rauthy(p, "POST", "/users/webauthn_start", "X-Csrf-Token", csrf, objeto{"purpose": objeto{"Login": m[1]}})
	var inicio struct {
		Code string
		RCR  struct{ PublicKey struct{ Challenge string } }
	}
	if err := json.Unmarshal([]byte(r.Cuerpo), &inicio); err != nil || inicio.Code == "" {
		n.t.Fatalf("usar la passkey respondió %d: %s", r.Estado, r.Cuerpo)
	}
	cliente, aut := datosCliente("webauthn.get", inicio.RCR.PublicKey.Challenge, p), autenticador(p, presenteYVerificada)
	huella := sha256.Sum256(cliente)
	resumen := sha256.Sum256(append(bytes.Clone(aut), huella[:]...))
	firma, err := ecdsa.SignASN1(rand.Reader, l.clave, resumen[:])
	if err != nil {
		n.t.Fatal(err)
	}
	respuesta := objeto{"authenticatorData": b64(aut), "clientDataJSON": b64(cliente), "signature": b64(firma)}
	r, destino := n.rauthy(p, "POST", "/users/webauthn_finish", "X-Csrf-Token", csrf, objeto{"code": inicio.Code, "data": l.credencial(respuesta)})
	if destino == "" {
		var fin struct{ Loc string }
		json.Unmarshal([]byte(r.Cuerpo), &fin)
		if destino = fin.Loc; destino == "" {
			n.t.Fatalf("la passkey no abrió la sesión: %d %s", r.Estado, r.Cuerpo)
		}
	}
	return n.abrir(destino)
}
