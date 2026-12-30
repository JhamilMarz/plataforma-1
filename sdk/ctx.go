package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
)

// Empresa es el tenant actual.
type Empresa struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Nombre string `json:"nombre"`
	// Moneda es un código ISO 4217, por ejemplo BOB. Zona es la zona horaria,
	// por ejemplo America/La_Paz.
	Moneda string `json:"moneda"`
	Zona   string `json:"zona"`
}

// Usuario es quien hace la petición. El ID es propio de la plataforma y no
// cambia aunque cambie el proveedor de identidad.
type Usuario struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// Ctx es una petición que ya pasó los controles de acceso.
type Ctx struct {
	r         *http.Request
	w         http.ResponseWriter
	bd        Conexion
	modulo    string
	empresa   Empresa
	usuario   Usuario
	permisos  map[string]bool
	respuesta *respuesta
	topes     Topes
	equipo    func(ctx context.Context, permiso string) ([]Usuario, error)

	archivos       Almacen
	nuevos, borrar []string // claves del almacén
	alTerminar     []func()
}

type respuesta struct {
	estado    int
	cuerpo    []byte
	contenido *contenido
}

// Contexto se cancela si la persona se va o se agota el tiempo.
func (c *Ctx) Contexto() context.Context { return c.r.Context() }

// Empresa devuelve la empresa actual.
func (c *Ctx) Empresa() Empresa { return c.empresa }

// Usuario devuelve quién hace la petición.
func (c *Ctx) Usuario() Usuario { return c.usuario }

// Puede comprueba un permiso adicional al que ya exige la ruta.
func (c *Ctx) Puede(permiso string) bool { return c.permisos[permiso] }

// Equipo devuelve las personas de la empresa que tienen ese permiso, ordenadas
// por nombre. Sirve para elegir a quién se asigna algo.
func (c *Ctx) Equipo(permiso string) ([]Usuario, error) {
	us, err := c.equipo(c.r.Context(), permiso)
	if us == nil {
		us = []Usuario{}
	}
	return us, err
}

// Tx abre una transacción limitada a la empresa actual. Si f devuelve un
// error, se deshacen todos los cambios.
func (c *Ctx) Tx(f func(tx Tx) error) error {
	topes := &c.topes
	if c.r.Method == http.MethodGet { // no cambia datos, así que no hay qué contar
		topes = nil
	}
	return enTx(c.r.Context(), c.bd, c.modulo, c.empresa, c.usuario, topes, f)
}

const maxCuerpo = 1 << 20

// Leer decodifica el cuerpo JSON en dest y rechaza campos desconocidos.
func (c *Ctx) Leer(dest any) error { return LeerJSON(c.w, c.r, dest) }

// LeerJSON es Leer fuera de un módulo. Uso del anfitrión.
func LeerJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCuerpo))
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return ErrSolicitud("El cuerpo no es un JSON válido para esta operación.")
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return ErrSolicitud("El cuerpo debe tener un solo valor JSON.")
	}
	return nil
}

var reUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// EsID dice si v es un identificador válido.
func EsID(v string) bool { return reUUID.MatchString(v) }

// ParamID devuelve un identificador de la ruta, por ejemplo "id" en "/{id}".
// Si no es un UUID devuelve ErrNoEncontrado.
func (c *Ctx) ParamID(nombre string) (string, error) {
	v := c.r.PathValue(nombre)
	if !EsID(v) {
		return "", ErrNoEncontrado()
	}
	return v, nil
}

// Param devuelve un segmento de la ruta sin validar.
func (c *Ctx) Param(nombre string) string { return c.r.PathValue(nombre) }

// Consulta devuelve un parámetro de la URL (?q=...), o "" si no está.
func (c *Ctx) Consulta(nombre string) string { return c.r.URL.Query().Get(nombre) }

// Cursor indica qué página pide la persona.
type Cursor struct {
	// Despues es el ID del último elemento visto, o nil en la primera página.
	Despues *string
	Limite  int
}

// Cursor lee ?despues= y ?limite= (50 por defecto, 100 como máximo).
func (c *Ctx) Cursor() (Cursor, error) { return LeerCursor(c.r) }

// LeerCursor es Cursor fuera de un módulo. Uso del anfitrión.
func LeerCursor(r *http.Request) (Cursor, error) {
	q := r.URL.Query()
	cur := Cursor{Limite: 50}
	if v := q.Get("limite"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return cur, ErrSolicitud("El límite debe estar entre 1 y 100.")
		}
		cur.Limite = n
	}
	if v := q.Get("despues"); v != "" {
		if !EsID(v) {
			return cur, ErrSolicitud("El cursor no es válido.")
		}
		cur.Despues = &v
	}
	return cur, nil
}

// Pagina es la respuesta de toda lista.
type Pagina[T any] struct {
	Items []T `json:"items"`
	// Siguiente va en ?despues= para pedir la próxima página; null si no hay.
	Siguiente *string `json:"siguiente"`
}

// NuevaPagina arma la respuesta. La consulta debe pedir cur.Limite+1 filas,
// para saber si hay otra página.
func NuevaPagina[T any](items []T, cur Cursor, id func(T) string) Pagina[T] {
	p := Pagina[T]{Items: items}
	if len(items) > cur.Limite {
		p.Items = items[:cur.Limite]
		ultimo := id(p.Items[cur.Limite-1])
		p.Siguiente = &ultimo
	}
	return p
}

// JSON prepara la respuesta. Se envía cuando el handler termina sin error,
// así que se puede llamar dentro de Tx.
func (c *Ctx) JSON(estado int, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.respuesta = &respuesta{estado: estado, cuerpo: b}
	return nil
}

// Vacio prepara una respuesta 204 sin cuerpo.
func (c *Ctx) Vacio() error {
	c.respuesta = &respuesta{estado: http.StatusNoContent}
	return nil
}

// Peticion reúne lo que el anfitrión resolvió antes de llamar al módulo.
type Peticion struct {
	W        http.ResponseWriter
	R        *http.Request
	BD       Conexion
	Modulo   string
	Empresa  Empresa
	Usuario  Usuario
	Permisos map[string]bool
	Archivos Almacen // nil si no hay
	Topes    Topes
	// Equipo busca a las personas de la empresa con un permiso.
	Equipo func(ctx context.Context, permiso string) ([]Usuario, error)
	// Responder envía una respuesta JSON o vacía.
	Responder func(estado int, cuerpo []byte)
	// Avisar registra un fallo que ya no cambia la respuesta.
	Avisar func(error)
}

// Atender ejecuta un handler y envía su respuesta. Si devuelve un error, no se
// envió nada. Uso del anfitrión.
func Atender(p Peticion, h Handler) error {
	c := &Ctx{r: p.R, w: p.W, bd: p.BD, modulo: p.Modulo, empresa: p.Empresa, usuario: p.Usuario, permisos: p.Permisos,
		archivos: p.Archivos, topes: p.Topes, equipo: p.Equipo}
	bien := false
	defer func() { // también si el handler entra en pánico
		if err := c.limpiarArchivos(bien); err != nil {
			p.Avisar(err)
		}
		for _, f := range c.alTerminar {
			f()
		}
	}()
	if err := h(c); err != nil {
		return err
	}
	if c.respuesta == nil {
		return errors.New("el handler terminó sin responder: usa c.JSON, c.Vacio o c.EnviarArchivo")
	}
	bien = true
	if k := c.respuesta.contenido; k != nil {
		k.enviar(p.W, p.R)
		return nil
	}
	p.Responder(c.respuesta.estado, c.respuesta.cuerpo)
	return nil
}
