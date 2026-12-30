package plataforma

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/text/language"
)

// La portada pública, ya escrita en cada idioma por web/plataforma/portada.

// El primero se usa si el navegador no dice ninguno.
var idiomasPortada = []string{"es", "pt", "en"}

var comparador = language.NewMatcher([]language.Tag{language.Spanish, language.Portuguese, language.English})

// rutasPortada pone la portada en / para quien no ha entrado y en /es, /pt y
// /en para todos. Lo demás es de las pantallas de siempre.
func (p *Plataforma) rutasPortada(mux *http.ServeMux, pantallas http.HandlerFunc) {
	mux.HandleFunc("/", pantallas)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		// Según quién mire, / es la portada o la lista de empresas. Sin esto, el
		// navegador podría mostrar una guardada en lugar de la otra.
		w.Header().Set("Vary", "Cookie, Accept-Language")
		if p.cookie(r, "sesion") != "" {
			r.Header.Del("If-Modified-Since")
			pantallas(w, r)
			return
		}
		if !p.escribirPortada(w, p.idiomaPortada(r)) {
			pantallas(w, r)
		}
	})
	for _, idioma := range idiomasPortada {
		mux.HandleFunc("GET /"+idioma, func(w http.ResponseWriter, r *http.Request) {
			// Solo se recuerda lo elegido con el selector, no el idioma de un
			// enlace que mandó otra persona.
			if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
				p.ponerCookie(w, "idioma", idioma, 365*24*time.Hour)
			}
			if !p.escribirPortada(w, idioma) {
				pantallas(w, r)
			}
		})
	}
}

// idiomaPortada usa el elegido antes o, si no hay, el que informa el navegador.
// Con un idioma que no tenemos, muestra inglés.
func (p *Plataforma) idiomaPortada(r *http.Request) string {
	elegido := p.cookie(r, "idioma")
	for _, i := range idiomasPortada {
		if i == elegido {
			return i
		}
	}
	pedidos, _, err := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	if err != nil || len(pedidos) == 0 {
		return idiomasPortada[0]
	}
	_, i, confianza := comparador.Match(pedidos...)
	if confianza == language.No {
		return "en"
	}
	return idiomasPortada[i]
}

// escribirPortada responde falso si las pantallas no están compiladas.
func (p *Plataforma) escribirPortada(w http.ResponseWriter, idioma string) bool {
	b, err := os.ReadFile(filepath.Join(p.cfg.Web, "portada", idioma+".html"))
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write([]byte(strings.ReplaceAll(string(b), "__SITIO__", p.cfg.URLPublica)))
	return true
}
