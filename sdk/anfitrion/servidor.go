// Package anfitrion hace funcionar los módulos: aplica los controles de
// acceso, las migraciones y el traslado de datos. Lo usan la plataforma y el
// simulador (devkit), con el mismo código. Los módulos no lo importan.
package anfitrion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"path"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
)

// Acceso es lo que una persona puede hacer en una empresa.
type Acceso struct {
	Empresa  sdk.Empresa
	Usuario  sdk.Usuario
	Modulos  map[string]bool // módulos activos de la empresa
	Permisos map[string]bool
}

// Identidad resuelve quién hace la petición y qué puede hacer en la empresa.
// Hay dos implementaciones: la real (plataforma) y la simulada (devkit).
type Identidad interface {
	// Resolver devuelve ErrSinSesion o ErrSinAcceso si corresponde.
	Resolver(r *http.Request, slugEmpresa string) (Acceso, error)
}

// Errores de acceso. Una empresa ajena y una inexistente responden igual.
var (
	ErrSinSesion error = &sdk.Error{Estado: 401, Codigo: "sin_sesion", Mensaje: "Inicia sesión para continuar."}
	ErrSinAcceso error = &sdk.Error{Estado: 403, Codigo: "sin_acceso", Mensaje: "No tienes acceso."}
)

const limiteTiempo = 15 * time.Second

// Ruta describe una ruta registrada por un módulo.
type Ruta struct{ Metodo, Ruta, Permiso string }

type montado struct {
	man   sdk.Manifiesto
	mux   *http.ServeMux
	rutas []Ruta
}

// Servidor atiende la API de todos los módulos.
type Servidor struct {
	bd        *pgxpool.Pool
	identidad Identidad
	log       *slog.Logger
	modulos   map[string]*montado
	detallado bool
}

// Opciones del servidor.
type Opciones struct {
	Log *slog.Logger
	// Detallado agrega el texto de los errores al registro. Solo para
	// desarrollo, porque puede contener datos.
	Detallado bool
}

// Nuevo monta los módulos. Falla si alguno no cumple el contrato, por
// ejemplo si una ruta no exige un permiso declarado.
func Nuevo(ctx context.Context, bd *pgxpool.Pool, id Identidad, op Opciones, modulos ...sdk.Modulo) (*Servidor, error) {
	if op.Log == nil {
		op.Log = slog.Default()
	}
	var privilegiado bool
	if err := bd.QueryRow(ctx, `SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&privilegiado); err != nil {
		return nil, fmt.Errorf("conectar a la base: %w", err)
	}
	if privilegiado {
		return nil, errors.New("la aplicación se conecta con un rol que se salta RLS: usa " + RolApp)
	}
	s := &Servidor{bd: bd, identidad: id, log: op.Log, detallado: op.Detallado, modulos: map[string]*montado{}}
	for _, m := range modulos {
		mo, err := montar(m, s)
		if err != nil {
			return nil, err
		}
		if s.modulos[mo.man.ID] != nil {
			return nil, fmt.Errorf("hay dos módulos con id %q", mo.man.ID)
		}
		s.modulos[mo.man.ID] = mo
	}
	return s, nil
}

// Rutas devuelve las rutas de un módulo.
func (s *Servidor) Rutas(modulo string) []Ruta { return s.modulos[modulo].rutas }

type claveAcceso struct{}

type router struct {
	mo   *montado
	s    *Servidor
	errs []error
}

func (r *router) Get(ruta, p string, h sdk.Handler)    { r.registrar("GET", ruta, p, h) }
func (r *router) Post(ruta, p string, h sdk.Handler)   { r.registrar("POST", ruta, p, h) }
func (r *router) Put(ruta, p string, h sdk.Handler)    { r.registrar("PUT", ruta, p, h) }
func (r *router) Delete(ruta, p string, h sdk.Handler) { r.registrar("DELETE", ruta, p, h) }

func (r *router) registrar(metodo, ruta, permiso string, h sdk.Handler) {
	id := r.mo.man.ID
	defer func() { // ServeMux entra en pánico con patrones inválidos o repetidos
		if e := recover(); e != nil {
			r.errs = append(r.errs, fmt.Errorf("%s: ruta %s %s: %v", id, metodo, ruta, e))
		}
	}()
	if _, ok := r.mo.man.Permisos[permiso]; !ok {
		r.errs = append(r.errs, fmt.Errorf("%s: la ruta %s %s usa el permiso %q, que no está en modulo.yaml", id, metodo, ruta, permiso))
		return
	}
	patron := ruta
	if strings.HasSuffix(ruta, "/") {
		patron += "{$}"
	}
	r.mo.mux.HandleFunc(metodo+" "+patron, func(w http.ResponseWriter, req *http.Request) {
		a := req.Context().Value(claveAcceso{}).(Acceso)
		if !a.Permisos[permiso] {
			r.s.fallar(w, req, ErrSinAcceso)
			return
		}
		estado, cuerpo, err := sdk.Atender(sdk.Peticion{W: w, R: req, BD: r.s.bd, Modulo: id,
			Empresa: a.Empresa, Usuario: a.Usuario, Permisos: a.Permisos}, h)
		if err != nil {
			r.s.fallar(w, req, err)
			return
		}
		responder(w, estado, cuerpo)
	})
	r.mo.rutas = append(r.mo.rutas, Ruta{metodo, ruta, permiso})
}

func montar(m sdk.Modulo, s *Servidor) (*montado, error) {
	man, err := sdk.LeerManifiesto(m.Archivos())
	if err != nil {
		return nil, err
	}
	r := &router{mo: &montado{man: man, mux: http.NewServeMux()}, s: s}
	m.Rutas(r)
	return r.mo, errors.Join(r.errs...)
}

// ServeHTTP atiende /api/t/{empresa}/contexto y /api/t/{empresa}/m/{modulo}/...
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if e := recover(); e != nil {
			s.log.Error("pánico", "metodo", r.Method, "tipo", fmt.Sprintf("%T", e), "pila", string(debug.Stack()))
			s.fallar(w, r, errors.New("pánico"))
		}
	}()
	ctx, cancelar := context.WithTimeout(r.Context(), limiteTiempo)
	defer cancelar()
	r = r.WithContext(ctx)

	resto, ok := strings.CutPrefix(r.URL.Path, "/api/t/")
	slug, resto, hay := strings.Cut(resto, "/")
	if !ok || !hay || slug == "" {
		s.fallar(w, r, sdk.ErrNoEncontrado())
		return
	}
	a, err := s.identidad.Resolver(r, slug)
	if err != nil {
		s.fallar(w, r, err)
		return
	}
	if resto == "contexto" && r.Method == http.MethodGet {
		s.contexto(w, r, a)
		return
	}
	resto, ok = strings.CutPrefix(resto, "m/")
	id, ruta, _ := strings.Cut(resto, "/")
	mo := s.modulos[id]
	if !ok || mo == nil {
		s.fallar(w, r, sdk.ErrNoEncontrado())
		return
	}
	if !a.Modulos[id] {
		s.fallar(w, r, ErrSinAcceso)
		return
	}
	mo.servir(s, w, r.WithContext(context.WithValue(ctx, claveAcceso{}, a)), "/"+ruta)
}

func (mo *montado) servir(s *Servidor, w http.ResponseWriter, r *http.Request, ruta string) {
	// ServeMux redirige las rutas no canónicas y perdería el prefijo.
	if limpia := path.Clean(ruta); limpia != ruta {
		s.fallar(w, r, sdk.ErrNoEncontrado())
		return
	}
	interna := r.Clone(r.Context())
	interna.URL.Path, interna.URL.RawPath = ruta, ""
	if _, patron := mo.mux.Handler(interna); patron != "" {
		mo.mux.ServeHTTP(w, interna)
		return
	}
	for _, m := range []string{"GET", "POST", "PUT", "DELETE"} {
		otra := interna.Clone(r.Context())
		otra.Method = m
		if _, patron := mo.mux.Handler(otra); patron != "" {
			s.fallar(w, r, &sdk.Error{Estado: 405, Codigo: "metodo_no_permitido", Mensaje: "Esta operación no está disponible aquí."})
			return
		}
	}
	s.fallar(w, r, sdk.ErrNoEncontrado())
}

// Contexto es lo que el frontend necesita para dibujar el marco visual.
type Contexto struct {
	Empresa  sdk.Empresa      `json:"empresa"`
	Usuario  sdk.Usuario      `json:"usuario"`
	Permisos []string         `json:"permisos"`
	Modulos  []ModuloContexto `json:"modulos"`
}

// ModuloContexto es un módulo activo, con el menú que la persona puede ver.
type ModuloContexto struct {
	ID     string            `json:"id"`
	Nombre string            `json:"nombre"`
	Menu   []sdk.EntradaMenu `json:"menu"`
}

func (s *Servidor) contexto(w http.ResponseWriter, r *http.Request, a Acceso) {
	c := Contexto{Empresa: a.Empresa, Usuario: a.Usuario, Permisos: []string{}, Modulos: []ModuloContexto{}}
	for _, p := range slices.Sorted(maps.Keys(a.Permisos)) {
		if a.Permisos[p] {
			c.Permisos = append(c.Permisos, p)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.modulos)) {
		if !a.Modulos[id] {
			continue
		}
		mc := ModuloContexto{ID: id, Nombre: s.modulos[id].man.Nombre, Menu: []sdk.EntradaMenu{}}
		for _, e := range s.modulos[id].man.Menu {
			if a.Permisos[e.Permiso] {
				mc.Menu = append(mc.Menu, e)
			}
		}
		c.Modulos = append(c.Modulos, mc)
	}
	b, err := json.Marshal(c)
	if err != nil {
		s.fallar(w, r, err)
		return
	}
	responder(w, 200, b)
}

func responder(w http.ResponseWriter, estado int, cuerpo []byte) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if cuerpo != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.WriteHeader(estado)
	w.Write(cuerpo)
}

// fallar responde siempre con el mismo formato: {"error": {codigo, mensaje, campos}}.
func (s *Servidor) fallar(w http.ResponseWriter, r *http.Request, err error) {
	var e *sdk.Error
	if !errors.As(err, &e) {
		s.registrar(r, err)
		e = &sdk.Error{Estado: 500, Codigo: "error_interno", Mensaje: "Algo falló de nuestro lado. Intenta de nuevo."}
	}
	b, _ := json.Marshal(map[string]*sdk.Error{"error": e})
	responder(w, e.Estado, b)
}

// registrar anota el fallo sin datos personales: los mensajes de PostgreSQL
// pueden incluir valores de las filas.
func (s *Servidor) registrar(r *http.Request, err error) {
	attrs := []any{"metodo", r.Method, "patron", r.Pattern, "tipo", fmt.Sprintf("%T", err)}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		attrs = append(attrs, "sqlstate", pg.Code, "tabla", pg.TableName, "restriccion", pg.ConstraintName)
	}
	if s.detallado {
		attrs = append(attrs, "error", err.Error())
	}
	s.log.Error("petición fallida", attrs...)
}
