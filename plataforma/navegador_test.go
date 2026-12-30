package plataforma

import (
	"bytes"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// navegador recorre las páginas como una persona: guarda cookies, sigue
// enlaces y envía formularios.
type navegador struct {
	t    *testing.T
	base string
	c    *http.Client
}

type pagina struct {
	t      *testing.T
	url    *url.URL
	Estado int
	Cuerpo string
}

func nuevoNavegador(t *testing.T, base string) *navegador {
	jar, _ := cookiejar.New(nil)
	return &navegador{t, base, &http.Client{Jar: sinSecure{jar}}}
}

func (n *navegador) hacer(r *http.Request) pagina {
	n.t.Helper()
	resp, err := n.c.Do(r)
	if err != nil {
		n.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		n.t.Fatal(err)
	}
	return pagina{n.t, resp.Request.URL, resp.StatusCode, string(b)}
}

func (n *navegador) abrir(u string) pagina {
	n.t.Helper()
	if strings.HasPrefix(u, "/") {
		u = n.base + u
	}
	r, err := http.NewRequest("GET", u, nil)
	if err != nil {
		n.t.Fatal(err)
	}
	return n.hacer(r)
}

// api llama a la API y exige el estado. dest puede ser nil.
func (n *navegador) api(metodo, ruta string, cuerpo any, estado int, dest any) pagina {
	n.t.Helper()
	b, _ := json.Marshal(cuerpo)
	r, _ := http.NewRequest(metodo, n.base+ruta, bytes.NewReader(b))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	p := n.hacer(r)
	if p.Estado != estado {
		n.t.Fatalf("%s %s: estado %d, se esperaba %d: %s", metodo, ruta, p.Estado, estado, p.Cuerpo)
	}
	if dest != nil {
		if err := json.Unmarshal([]byte(p.Cuerpo), dest); err != nil {
			n.t.Fatal(err)
		}
	}
	return p
}

var (
	reForm   = regexp.MustCompile(`(?s)<form[^>]*\baction="([^"]+)"`)
	reOculto = regexp.MustCompile(`<input type="hidden"[^>]*>`)
	reNombre = regexp.MustCompile(`\bname="([^"]*)"`)
	reValor  = regexp.MustCompile(`\bvalue="([^"]*)"`)
)

// enviar completa el primer formulario de la página.
func (n *navegador) enviar(p pagina, campos ...string) pagina {
	n.t.Helper()
	m := reForm.FindStringSubmatch(p.Cuerpo)
	if m == nil {
		n.t.Fatalf("no hay formulario en %s: %s", p.url.Path, p.texto())
	}
	v := url.Values{}
	for _, o := range reOculto.FindAllString(p.Cuerpo, -1) {
		if nombre, valor := reNombre.FindStringSubmatch(o), reValor.FindStringSubmatch(o); nombre != nil && valor != nil {
			v.Set(nombre[1], html.UnescapeString(valor[1]))
		}
	}
	for i := 0; i < len(campos); i += 2 {
		v.Set(campos[i], campos[i+1])
	}
	destino, err := p.url.Parse(html.UnescapeString(m[1]))
	if err != nil {
		n.t.Fatal(err)
	}
	r, _ := http.NewRequest("POST", destino.String(), strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return n.hacer(r)
}

// enlace abre el primer enlace cuya dirección contiene parte.
func (n *navegador) enlace(p pagina, parte string) pagina {
	n.t.Helper()
	m := regexp.MustCompile(`href="([^"]*` + regexp.QuoteMeta(parte) + `[^"]*)"`).FindStringSubmatch(p.Cuerpo)
	if m == nil {
		n.t.Fatalf("no hay un enlace con %q en %s: %s", parte, p.url.Path, p.texto())
	}
	u, err := p.url.Parse(html.UnescapeString(m[1]))
	if err != nil {
		n.t.Fatal(err)
	}
	return n.abrir(u.String())
}

// texto es lo visible de la página, para los mensajes de error.
func (p pagina) texto() string {
	s := regexp.MustCompile(`(?is)<script\b.*?</script>|<style\b.*?</style>|<title>.*?</title>|<[^>]+>`).ReplaceAllString(p.Cuerpo, " ")
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	return s[:min(len(s), 600)]
}

func (p pagina) contiene(texto string) pagina {
	p.t.Helper()
	if !strings.Contains(p.texto(), texto) {
		p.t.Fatalf("%s no muestra %q: %s", p.url.Path, texto, p.texto())
	}
	return p
}

// llega exige que la página sea de la plataforma y tenga esa ruta.
func (n *navegador) llega(p pagina, ruta string) pagina {
	n.t.Helper()
	if got := p.url.Scheme + "://" + p.url.Host + p.url.RequestURI(); got != n.base+ruta {
		n.t.Fatalf("llegó a %s y se esperaba %s: %s", got, ruta, p.texto())
	}
	return p
}
