package sdk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
	"uuid"
)

// Almacen guarda los archivos de los módulos. Uso del anfitrión: cambiar de
// lugar (por ejemplo, a un servicio compatible con S3) es escribir otro.
type Almacen interface {
	// Guardar lee r hasta el final. Si falla, no queda nada guardado.
	Guardar(ctx context.Context, clave string, r io.Reader) (int64, error)
	// Abrir devuelve ErrNoEncontrado si no existe.
	Abrir(ctx context.Context, clave string) (io.ReadSeekCloser, error)
	Borrar(ctx context.Context, clave string) error
	// Usado es cuánto ocupa una empresa, en bytes.
	Usado(empresa string) int64
}

// Archivo es lo que se acaba de recibir. El ID sirve para abrirlo, enviarlo o
// borrarlo, y va en una columna uuid del módulo.
type Archivo struct {
	ID     string
	Tamano int64
	// Huella es el SHA-256 del contenido, para reconocer repetidos.
	Huella string
}

// Envio dice cómo se entrega un archivo.
type Envio struct {
	// Tipo es el Content-Type. Lo decide el módulo, nunca quien subió el archivo.
	Tipo string
	// Recordar deja que el navegador guarde una copia ese tiempo. Cero, el
	// valor para datos sensibles, no guarda nada.
	Recordar time.Duration
}

// Una subida lenta no puede ocupar una conexión para siempre.
const limiteSubida = 15 * time.Minute

type contenido struct {
	envio Envio
	id    string
	datos io.ReadSeeker
}

// clave separa los archivos por empresa y módulo: un módulo no puede nombrar
// los de otro ni los de otra empresa.
func (c *Ctx) clave(id string) (string, error) {
	if !EsID(id) || !EsID(c.empresa.ID) {
		return "", ErrNoEncontrado()
	}
	return c.empresa.ID + "/" + c.modulo + "/" + id, nil
}

// RecibirArchivo guarda el cuerpo de la petición, que es el archivo tal cual,
// sin cargarlo en memoria. Si el handler termina con un error, se borra solo.
// Se llama antes de abrir la transacción.
func (c *Ctx) RecibirArchivo(maximo int64) (Archivo, error) {
	if c.archivos == nil {
		return Archivo{}, errors.New("no hay un almacén de archivos configurado")
	}
	grande := &Error{Estado: 413, Codigo: "archivo_grande", Mensaje: fmt.Sprintf("El archivo pesa demasiado. El máximo es %d MB.", maximo>>20)}
	if c.r.ContentLength > maximo {
		return Archivo{}, grande
	}
	if c.lleno(c.r.ContentLength) {
		return Archivo{}, errEspacio(*c.topes.Espacio)
	}
	id := uuid.NewV7().String()
	clave, err := c.clave(id)
	if err != nil {
		return Archivo{}, err
	}
	// Los límites habituales son para peticiones cortas. Terminada la subida,
	// el resto del handler vuelve a tener uno.
	http.NewResponseController(c.w).SetReadDeadline(time.Now().Add(limiteSubida))
	base := context.WithoutCancel(c.r.Context())
	huella := sha256.New()
	cuerpo := &lector{r: http.MaxBytesReader(c.w, c.r.Body, maximo)}
	n, err := c.archivos.Guardar(base, clave, io.TeeReader(cuerpo, huella))
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return Archivo{}, grande
	}
	if cuerpo.fallo != nil {
		return Archivo{}, ErrSolicitud("La subida se cortó. Intenta de nuevo.")
	}
	if err != nil {
		return Archivo{}, err
	}
	c.nuevos = append(c.nuevos, clave) // si algo falla desde aquí, se borra
	ctx, cancelar := context.WithTimeout(base, 15*time.Second)
	c.alTerminar = append(c.alTerminar, cancelar)
	c.r = c.r.WithContext(ctx)
	if c.lleno(0) { // no se conocía su tamaño, o subieron varios a la vez
		return Archivo{}, errEspacio(*c.topes.Espacio)
	}
	if n == 0 {
		return Archivo{}, ErrSolicitud("El archivo está vacío.")
	}
	return Archivo{ID: id, Tamano: n, Huella: hex.EncodeToString(huella.Sum(nil))}, nil
}

// lleno dice si con esos bytes más la empresa supera el espacio de su plan.
func (c *Ctx) lleno(mas int64) bool {
	return c.topes.Espacio != nil && c.archivos.Usado(c.empresa.ID)+max(mas, 0) > *c.topes.Espacio
}

func errEspacio(tope int64) error { return ErrLimite("MB en archivos", tope>>20) }

// lector distingue un fallo de la conexión de uno del almacén.
type lector struct {
	r     io.Reader
	fallo error
}

func (l *lector) Read(b []byte) (int, error) {
	n, err := l.r.Read(b)
	if err != nil && err != io.EOF {
		l.fallo = err
	}
	return n, err
}

// AbrirArchivo sirve para revisar uno recibido. Quien lo abre lo cierra.
func (c *Ctx) AbrirArchivo(id string) (io.ReadSeekCloser, error) {
	clave, err := c.clave(id)
	if err != nil {
		return nil, err
	}
	if c.archivos == nil {
		return nil, ErrNoEncontrado()
	}
	return c.archivos.Abrir(c.r.Context(), clave)
}

// EnviarArchivo responde con un archivo guardado, o devuelve ErrNoEncontrado.
// Acepta pedidos parciales, que el navegador usa para adelantar audio y video.
func (c *Ctx) EnviarArchivo(id string, e Envio) error {
	f, err := c.AbrirArchivo(id)
	if err != nil {
		return err
	}
	c.alTerminar = append(c.alTerminar, func() { f.Close() })
	c.respuesta = &respuesta{estado: http.StatusOK, contenido: &contenido{e, id, f}}
	return nil
}

// EnviarContenido es EnviarArchivo con datos que ya tiene el módulo.
func (c *Ctx) EnviarContenido(datos io.ReadSeeker, e Envio) error {
	c.respuesta = &respuesta{estado: http.StatusOK, contenido: &contenido{envio: e, datos: datos}}
	return nil
}

// BorrarArchivo lo borra cuando el handler termina sin error, así que se puede
// llamar dentro de Tx. No falla si ya no existe.
func (c *Ctx) BorrarArchivo(id string) error {
	clave, err := c.clave(id)
	if err == nil {
		c.borrar = append(c.borrar, clave)
	}
	return err
}

// limpiarArchivos borra lo recibido si el handler falló, o lo que pidió borrar
// si terminó bien.
func (c *Ctx) limpiarArchivos(bien bool) error {
	claves := c.nuevos
	if bien {
		claves = c.borrar
	}
	if c.archivos == nil {
		return nil
	}
	var errs []error
	for _, k := range claves {
		errs = append(errs, c.archivos.Borrar(context.WithoutCancel(c.r.Context()), k))
	}
	return errors.Join(errs...)
}

func (k *contenido) enviar(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", k.envio.Tipo)
	h.Set("X-Content-Type-Options", "nosniff")
	// Si alguien abre el archivo suelto, no puede ejecutar nada en este sitio.
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "no-store")
	if k.envio.Recordar > 0 {
		h.Set("Cache-Control", fmt.Sprintf("private, max-age=%d", int(k.envio.Recordar.Seconds())))
		if k.id != "" { // un archivo guardado nunca cambia
			h.Set("ETag", `"`+k.id+`"`)
		}
	}
	http.ServeContent(w, r, "", time.Time{}, k.datos)
}
