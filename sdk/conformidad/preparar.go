// Package conformidad comprueba que un módulo cumple el contrato y da a sus
// pruebas una base de datos nueva y clientes con permisos simulados.
package conformidad

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Dos empresas para probar el aislamiento.
var (
	EmpresaA = sdk.Empresa{ID: "00000000-0000-7000-8000-0000000000aa", Slug: "empresa-a", Nombre: "Empresa A", Moneda: "BOB", Zona: "America/La_Paz"}
	EmpresaB = sdk.Empresa{ID: "00000000-0000-7000-8000-0000000000bb", Slug: "empresa-b", Nombre: "Empresa B", Moneda: "USD", Zona: "America/Lima"}
)

var usuario = sdk.Usuario{ID: "00000000-0000-7000-9000-000000000001", Nombre: "Persona de prueba"}

// Entorno es un módulo montado sobre una base nueva y vacía.
type Entorno struct {
	t        testing.TB
	mod      sdk.Modulo
	man      sdk.Manifiesto
	servidor *anfitrion.Servidor
	archivos almacen
	bd       *pgxpool.Pool // como la aplicación
	dueno    *pgxpool.Pool // como el migrador, que no está sujeto a RLS
}

// Preparar crea la base, aplica las migraciones y monta el módulo. Todo se
// borra al terminar la prueba.
func Preparar(t testing.TB, m sdk.Modulo) *Entorno {
	t.Helper()
	man, err := sdk.LeerManifiesto(m.Archivos())
	if err != nil {
		t.Fatal(err)
	}
	e := &Entorno{t: t, mod: m, man: man}
	e.dueno, e.bd = crearBase(t, m)
	disco, err := anfitrion.NuevoDisco(t.TempDir(), 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	e.montar(disco)
	return e
}

type almacen interface {
	sdk.Almacen
	Total() int64
}

func (e *Entorno) montar(a almacen) {
	e.t.Helper()
	var err error
	e.archivos = a
	e.servidor, err = anfitrion.Nuevo(e.t.Context(), e.bd, identidadFija{}, anfitrion.Opciones{Archivos: a,
		Fallos: anfitrion.Fallos{Detallado: true, Log: slog.New(slog.NewTextHandler(e.t.Output(), nil))}}, e.mod)
	if err != nil {
		e.t.Fatal(err)
	}
}

func crearBase(t testing.TB, m sdk.Modulo) (dueno, app *pgxpool.Pool) {
	t.Helper()
	return CrearBase(t, func(ctx context.Context, url string) error { return anfitrion.Migrar(ctx, url, m) })
}

// CrearBase crea una base vacía, le aplica migrar y la borra al terminar la
// prueba. Deja cargadas las variables de .env.test.
func CrearBase(t testing.TB, migrar func(ctx context.Context, url string) error) (dueno, app *pgxpool.Pool) {
	t.Helper()
	cargarEnvTest(t)
	ctx := context.Background()
	migrador, appURL := os.Getenv("BD_MIGRADOR_URL"), os.Getenv("BD_APP_URL")
	admin, err := pgx.Connect(ctx, migrador)
	if err != nil {
		t.Fatalf("no hay base de pruebas, levántala con «make bd-pruebas»: %v", err)
	}
	nombre := "prueba_" + strings.ToLower(rand.Text())
	// Los roles son comunes a todas las bases: se crean de a uno por vez.
	if _, err := admin.Exec(ctx, `SELECT pg_advisory_lock(727002)`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+nombre); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Exec(ctx, "DROP DATABASE "+nombre+" WITH (FORCE)")
		admin.Close(ctx)
	})
	if err := migrar(ctx, conBase(t, migrador, nombre)); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `SELECT pg_advisory_unlock(727002)`); err != nil {
		t.Fatal(err)
	}
	abrir := func(u string) *pgxpool.Pool {
		p, err := pgxpool.New(ctx, conBase(t, u, nombre))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	return abrir(migrador), abrir(appURL)
}

func conBase(t testing.TB, dsn, base string) string {
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("la dirección de la base no es una URL válida")
	}
	u.Path = "/" + base
	return u.String()
}

// raiz devuelve la carpeta del repositorio.
func raiz(t testing.TB) string {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for ; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			t.Fatal("no se encontró go.mod")
		}
	}
}

// cargarEnvTest lee siempre .env.test, para que las pruebas nunca usen la
// base de desarrollo aunque la terminal tenga cargado .env.
func cargarEnvTest(t testing.TB) {
	f, err := os.Open(filepath.Join(raiz(t), ".env.test"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if k, v, ok := strings.Cut(s.Text(), "="); ok && !strings.HasPrefix(k, "#") {
			os.Setenv(k, v)
		}
	}
}

type claveAcceso struct{}

// identidadFija toma el acceso que la prueba puso en la petición.
type identidadFija struct{}

func (identidadFija) Resolver(r *http.Request, slug string) (anfitrion.Acceso, error) {
	a, ok := r.Context().Value(claveAcceso{}).(anfitrion.Acceso)
	if !ok {
		return a, anfitrion.ErrSinSesion
	}
	if a.Empresa.Slug != slug {
		return a, anfitrion.ErrSinAcceso
	}
	return a, nil
}

// Equipo es siempre la misma persona, la de Cliente.
func (identidadFija) Equipo(context.Context, sdk.Empresa, string) ([]sdk.Usuario, error) {
	return []sdk.Usuario{usuario}, nil
}

// Cliente hace peticiones al módulo en nombre de una persona.
type Cliente struct {
	e      *Entorno
	slug   string
	acceso *anfitrion.Acceso
}

// Cliente crea una persona de la empresa con esos permisos exactos.
func (e *Entorno) Cliente(empresa sdk.Empresa, permisos ...string) Cliente {
	a := anfitrion.Acceso{Empresa: empresa, Usuario: usuario,
		Modulos: map[string]bool{e.man.ID: true}, Permisos: map[string]bool{}}
	for _, p := range permisos {
		if _, ok := e.man.Permisos[p]; !ok {
			e.t.Fatalf("el permiso %q no está en modulo.yaml", p)
		}
		a.Permisos[p] = true
	}
	return Cliente{e, empresa.Slug, &a}
}

// ClienteTotal crea una persona con todos los permisos del módulo.
func (e *Entorno) ClienteTotal(empresa sdk.Empresa) Cliente {
	var ps []string
	for p := range e.man.Permisos {
		ps = append(ps, p)
	}
	slices.Sort(ps)
	return e.Cliente(empresa, ps...)
}

// Como devuelve el mismo cliente, pero de otra persona de la empresa, para
// probar lo que es propio de cada una. usuarioID es un UUID cualquiera.
func (c Cliente) Como(usuarioID string) Cliente {
	a := *c.acceso
	a.Usuario = sdk.Usuario{ID: usuarioID, Nombre: "Otra persona"}
	c.acceso = &a
	return c
}

// Respuesta de una petición de prueba.
type Respuesta struct {
	t      testing.TB
	Estado int
	Cuerpo []byte
}

// Pedir llama a una ruta del módulo. cuerpo se envía como JSON; nil es vacío, y
// []byte es un archivo, que se envía tal cual.
func (c Cliente) Pedir(metodo, ruta string, cuerpo any) Respuesta {
	c.e.t.Helper()
	return c.pedir(metodo, "/m/"+c.e.man.ID+ruta, cuerpo)
}

func (c Cliente) pedir(metodo, ruta string, cuerpo any) Respuesta {
	c.e.t.Helper()
	b := ""
	if archivo, ok := cuerpo.([]byte); ok {
		b = string(archivo)
	} else if cuerpo != nil {
		j, err := json.Marshal(cuerpo)
		if err != nil {
			c.e.t.Fatal(err)
		}
		b = string(j)
	}
	r := httptest.NewRequest(metodo, "/api/t/"+c.slug+ruta, strings.NewReader(b))
	if c.acceso != nil {
		r = r.WithContext(context.WithValue(r.Context(), claveAcceso{}, *c.acceso))
	}
	w := httptest.NewRecorder()
	c.e.servidor.ServeHTTP(w, r)
	return Respuesta{c.e.t, w.Code, w.Body.Bytes()}
}

// EspacioUsado es cuánto ocupan los archivos guardados, para comprobar que no
// queda ninguno suelto.
func (e *Entorno) EspacioUsado() int64 { return e.archivos.Total() }

// Exigir detiene la prueba si el estado no es el esperado.
func (r Respuesta) Exigir(estado int) Respuesta {
	r.t.Helper()
	if r.Estado != estado {
		r.t.Fatalf("estado %d, se esperaba %d: %s", r.Estado, estado, r.Cuerpo)
	}
	return r
}

// JSON decodifica la respuesta como T.
func JSON[T any](r Respuesta) T {
	r.t.Helper()
	var v T
	if err := json.Unmarshal(r.Cuerpo, &v); err != nil {
		r.t.Fatalf("la respuesta no es el JSON esperado: %v: %s", err, r.Cuerpo)
	}
	return v
}

// EnTx ejecuta f con el rol del módulo y la empresa fijada.
func (e *Entorno) EnTx(empresa sdk.Empresa, f func(sdk.Tx) error) error {
	return sdk.EnTx(e.t.Context(), e.bd, e.man.ID, empresa, usuario, f)
}

// Acciones devuelve lo auditado en una empresa, en orden.
func (e *Entorno) Acciones(empresa sdk.Empresa) []string {
	e.t.Helper()
	filas, err := e.dueno.Query(e.t.Context(), `SELECT accion FROM sdk.auditoria WHERE tenant_id = $1 ORDER BY id`, empresa.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	r, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}
