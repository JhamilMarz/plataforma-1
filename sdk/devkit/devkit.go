// Package devkit ejecuta un módulo solo, con identidad simulada. No tiene
// ningún control de acceso real: es solo para desarrollo.
package devkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

type config struct{ migradorURL, appURL, direccion, web string }

func leerConfig() (config, error) {
	var errs []error
	exigir := func(n string) string {
		v := os.Getenv(n)
		if v == "" {
			errs = append(errs, fmt.Errorf("falta la variable %s (mira .env.example)", n))
		}
		return v
	}
	c := config{migradorURL: exigir("BD_MIGRADOR_URL"), appURL: exigir("BD_APP_URL"),
		direccion: exigir("DEVKIT_DIRECCION"), web: exigir("DEVKIT_WEB")}
	if e := exigir("ENTORNO"); e != "" && e != "desarrollo" && e != "pruebas" {
		errs = append(errs, fmt.Errorf("devkit no tiene login real y no funciona con ENTORNO=%s", e))
	}
	// Dentro de Docker debe escuchar en todas las interfaces del contenedor;
	// compose.yaml lo publica solo en 127.0.0.1.
	if host, _, err := net.SplitHostPort(c.direccion); c.direccion != "" && os.Getenv("DEVKIT_EN_DOCKER") != "si" {
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			errs = append(errs, fmt.Errorf("DEVKIT_DIRECCION debe usar 127.0.0.1, porque devkit no tiene login real"))
		}
	}
	return c, errors.Join(errs...)
}

// Ejecutar levanta el módulo. Es todo lo que hace cmd/dev de cada módulo.
func Ejecutar(m sdk.Modulo) {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := ejecutar(ctx, m); err != nil {
		log.Fatal(err)
	}
}

func ejecutar(ctx context.Context, m sdk.Modulo) error {
	cfg, err := leerConfig()
	if err != nil {
		return err
	}
	man, err := sdk.LeerManifiesto(m.Archivos())
	if err != nil {
		return err
	}
	if err := anfitrion.Migrar(ctx, cfg.migradorURL, m); err != nil {
		return err
	}
	bd, err := pgxpool.New(ctx, cfg.appURL)
	if err != nil {
		return err
	}
	defer bd.Close()
	id := nuevaIdentidad(man)
	if err := sembrar(ctx, bd, m, man, id.personas[0].Usuario); err != nil {
		return fmt.Errorf("datos de ejemplo: %w", err)
	}
	api, err := anfitrion.Nuevo(ctx, bd, id, anfitrion.Opciones{Detallado: true}, m)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: cfg.direccion, Handler: manejador(api, id, cfg.web), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		fin, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		srv.Shutdown(fin)
	}()
	slog.Info("módulo en modo aislado, con identidad simulada", "modulo", man.ID, "direccion", cfg.direccion)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// sembrar carga los ejemplos en cada empresa que aún no tiene datos.
func sembrar(ctx context.Context, bd *pgxpool.Pool, m sdk.Modulo, man sdk.Manifiesto, u sdk.Usuario) error {
	for _, e := range empresas {
		err := sdk.EnTx(ctx, bd, man.ID, e, u, func(tx sdk.Tx) error {
			for _, t := range man.Tablas {
				hay, err := sdk.Valor[bool](tx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s.%s)`, man.ID, t.Nombre))
				if err != nil || hay {
					return err
				}
			}
			return m.Ejemplos(tx)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func manejador(api http.Handler, id identidad, web string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.HandleFunc("GET /devkit/estado", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]any{"modulo": id.modulo, "empresas": empresas,
			"personas": id.personas, "persona": id.actual(r).ID})
	})
	mux.HandleFunc("POST /devkit/persona/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: cookiePersona, Value: r.PathValue("id"), Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { pagina(w, r, web) })

	// Las mismas defensas del navegador que tendrá la plataforma, para que un
	// módulo no descubra al integrarse que las incumple.
	csrf := http.NewCrossOriginProtection()
	return csrf.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		mux.ServeHTTP(w, r)
	}))
}

// pagina entrega los archivos del frontend; toda ruta de pantalla usa index.html.
func pagina(w http.ResponseWriter, r *http.Request, web string) {
	archivo := filepath.Join(web, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
	if i, err := os.Stat(archivo); err != nil || i.IsDir() {
		archivo = filepath.Join(web, "index.html")
	}
	if _, err := os.Stat(archivo); err != nil {
		http.Error(w, "Falta compilar las pantallas: usa make dev, o npm run build.", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, archivo)
}
