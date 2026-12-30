package plataforma

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func portadaDePrueba(t *testing.T) http.Handler {
	t.Helper()
	web := t.TempDir()
	os.Mkdir(filepath.Join(web, "portada"), 0o700)
	os.WriteFile(filepath.Join(web, "index.html"), []byte("pantallas"), 0o600)
	for _, i := range idiomasPortada {
		os.WriteFile(filepath.Join(web, "portada", i+".html"), []byte("portada "+i+" __SITIO__/"+i), 0o600)
	}
	p := &Plataforma{cfg: Config{Web: web, URLPublica: "https://ejemplo.test"}}
	mux := http.NewServeMux()
	p.rutasPortada(mux, func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, filepath.Join(web, "index.html")) })
	return mux
}

func pedir(h http.Handler, camino string, cabeceras ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "https://ejemplo.test"+camino, nil)
	for i := 0; i < len(cabeceras); i += 2 {
		r.Header.Add(cabeceras[i], cabeceras[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPortadaEligeIdioma(t *testing.T) {
	h := portadaDePrueba(t)
	for acepta, idioma := range map[string]string{
		"": "es", "es-BO,es;q=0.9,en;q=0.8": "es", "es-419": "es", "pt-BR,pt;q=0.9,en;q=0.8": "pt", "pt-PT": "pt",
		"en-US,en;q=0.9": "en", "fr-CA,fr;q=0.9": "en", "fr-CA,es;q=0.5": "es", "en;q=0.3,pt;q=0.9": "pt", "%%%": "es",
	} {
		w := pedir(h, "/", "Accept-Language", acepta)
		if quiere := "portada " + idioma + " https://ejemplo.test/" + idioma; w.Code != 200 || w.Body.String() != quiere {
			t.Errorf("%q: %d %q, se esperaba %q", acepta, w.Code, w.Body, quiere)
		}
	}
}

func TestPortadaRecuerdaLoElegido(t *testing.T) {
	h := portadaDePrueba(t)
	if c := pedir(h, "/pt", "Sec-Fetch-Site", "cross-site").Result().Cookies(); len(c) != 0 {
		t.Error("un enlace de otro sitio no debe cambiar el idioma elegido")
	}
	c := pedir(h, "/pt", "Sec-Fetch-Site", "same-origin").Result().Cookies()
	if len(c) != 1 {
		t.Fatalf("cookies: %v", c)
	}
	if w := pedir(h, "/", "Accept-Language", "en", "Cookie", c[0].Name+"="+c[0].Value); !strings.HasPrefix(w.Body.String(), "portada pt") {
		t.Errorf("no recordó el idioma: %q", w.Body)
	}
	if w := pedir(h, "/", "Cookie", c[0].Name+"=../../secreto"); !strings.HasPrefix(w.Body.String(), "portada es") {
		t.Errorf("aceptó un idioma inventado: %q", w.Body)
	}
}

// Con sesión, / sigue siendo la lista de empresas, aunque el navegador tenga
// guardada la portada con la misma fecha.
func TestPortadaSoloSinSesion(t *testing.T) {
	h := portadaDePrueba(t)
	nombre, _ := (&Plataforma{cfg: Config{URLPublica: "https://ejemplo.test"}}).nombreCookie("sesion")
	w := pedir(h, "/", "Cookie", nombre+"=x", "If-Modified-Since", "Fri, 01 Jan 2100 00:00:00 GMT")
	if w.Code != 200 || w.Body.String() != "pantallas" {
		t.Errorf("con sesión: %d %q", w.Code, w.Body)
	}
	if v := w.Header().Get("Vary"); !strings.Contains(v, "Cookie") {
		t.Errorf("Vary: %q", v)
	}
	if w := pedir(h, "/entrar"); w.Body.String() != "pantallas" {
		t.Errorf("/entrar: %q", w.Body)
	}
}
