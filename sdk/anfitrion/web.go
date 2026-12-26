package anfitrion

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Defensas agrega las protecciones del navegador: rechaza cambios pedidos por
// otro sitio (CSRF) y limita lo que una página puede cargar. Las usan la
// plataforma y el modo aislado, para que un módulo no descubra al integrarse
// que las incumple.
func Defensas(h http.Handler) http.Handler {
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		c.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "same-origin")
		h.ServeHTTP(w, r)
	}))
}

// Pagina entrega los archivos del frontend; toda ruta de pantalla usa index.html.
func Pagina(web string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		camino := path.Clean("/" + r.URL.Path)
		archivo := filepath.Join(web, filepath.FromSlash(camino))
		w.Header().Set("Cache-Control", "no-cache")
		if i, err := os.Stat(archivo); err != nil || i.IsDir() {
			archivo = filepath.Join(web, "index.html")
		} else if strings.HasPrefix(camino, "/assets/") { // su nombre cambia con el contenido
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if _, err := os.Stat(archivo); err != nil {
			http.Error(w, "Falta compilar las pantallas: usa make dev, o npm run build.", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, archivo)
	}
}
