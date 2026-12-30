package anfitrion

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"plataforma/sdk"
)

// Disco guarda los archivos en una carpeta: empresa/módulo/id. Tiene un tope,
// porque llenar el disco detendría también la base de datos.
type Disco struct {
	raiz   *os.Root // no deja salir de la carpeta
	maximo int64
	mu     sync.Mutex
	usado  int64
	por    map[string]int64 // lo mismo, por empresa
}

// sumar anota un cambio de tamaño y devuelve el total.
func (d *Disco) sumar(clave string, n int64) int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	empresa, _, _ := strings.Cut(clave, "/")
	d.usado += n
	d.por[empresa] += n
	return d.usado
}

const parcial = ".parcial"

// ErrSinEspacio indica que se llegó al tope.
var ErrSinEspacio error = &sdk.Error{Estado: 507, Codigo: "sin_espacio", Mensaje: "No queda espacio para más archivos. Borra alguno o pide que amplíen el límite."}

// NuevoDisco abre la carpeta, o la crea, y suma lo que ya ocupa.
func NuevoDisco(carpeta string, maximo int64) (*Disco, error) {
	if err := os.MkdirAll(carpeta, 0o700); err != nil {
		return nil, err
	}
	raiz, err := os.OpenRoot(carpeta)
	if err != nil {
		return nil, err
	}
	d := &Disco{raiz: raiz, maximo: maximo, por: map[string]int64{}}
	return d, fs.WalkDir(raiz.FS(), ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		i, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) { // otra instancia lo acaba de borrar
			return nil
		}
		if err != nil {
			return err
		}
		// Queda de una subida que cortó un apagón. Una reciente puede seguir en curso.
		if strings.HasSuffix(p, parcial) && time.Since(i.ModTime()) > time.Hour {
			return raiz.Remove(p)
		}
		d.sumar(p, i.Size())
		return nil
	})
}

// Total es cuánto ocupan los archivos de todas las empresas, en bytes.
func (d *Disco) Total() int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.usado
}

// Usado es cuánto ocupan los de una empresa.
func (d *Disco) Usado(empresa string) int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.por[empresa]
}

// Guardar escribe con otro nombre y lo cambia al terminar, para que nunca se
// vea un archivo a medias.
func (d *Disco) Guardar(_ context.Context, clave string, r io.Reader) (n int64, err error) {
	if err := d.raiz.MkdirAll(path.Dir(clave), 0o700); err != nil {
		return 0, err
	}
	f, err := d.raiz.OpenFile(clave+parcial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			f.Close()
			d.raiz.Remove(clave + parcial)
			d.sumar(clave, -n)
			n = 0
		}
	}()
	b := make([]byte, 64<<10)
	for {
		leidos, fallo := r.Read(b)
		n += int64(leidos)
		if d.sumar(clave, int64(leidos)) > d.maximo {
			return n, ErrSinEspacio
		}
		if _, err := f.Write(b[:leidos]); err != nil {
			return n, err
		}
		if fallo == io.EOF {
			break
		}
		if fallo != nil {
			return n, fallo
		}
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return n, err
	}
	return n, d.raiz.Rename(clave+parcial, clave)
}

// Abrir devuelve ErrNoEncontrado si no existe.
func (d *Disco) Abrir(_ context.Context, clave string) (io.ReadSeekCloser, error) {
	f, err := d.raiz.Open(clave)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, sdk.ErrNoEncontrado()
	}
	return f, err
}

// Borrar no falla si el archivo ya no existe.
func (d *Disco) Borrar(_ context.Context, clave string) error {
	i, err := d.raiz.Stat(clave)
	if err == nil {
		err = d.raiz.Remove(clave)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		d.sumar(clave, -i.Size())
	}
	return err
}
