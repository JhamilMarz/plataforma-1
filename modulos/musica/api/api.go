// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"errors"
	"io"
	"time"

	"plataforma/modulos/musica/datos"
	"plataforma/modulos/musica/dominio"
	"plataforma/modulos/musica/muestras"
	"plataforma/sdk"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	const escuchar, administrar = "musica.escuchar", "musica.administrar"
	r.Get("/", escuchar, biblioteca)
	r.Post("/canciones", administrar, subir)
	r.Put("/canciones/{id}", administrar, corregir)
	r.Delete("/canciones/{id}", administrar, eliminar)
	r.Post("/canciones/{id}/portada", administrar, cambiarPortada)
	r.Get("/canciones/{id}/audio", escuchar, audio)
	r.Get("/portadas/{id}", escuchar, portada)
	r.Put("/canciones/{id}/favorita", escuchar, marcar)
	r.Post("/canciones/{id}/reproduccion", escuchar, escuchada)

	r.Post("/listas", escuchar, crearLista)
	r.Put("/listas/{id}", escuchar, cambiarLista)
	r.Delete("/listas/{id}", escuchar, eliminarLista)
	r.Post("/listas/{id}/canciones", escuchar, agregar)
	r.Put("/listas/{id}/canciones", escuchar, ordenar)
}

func biblioteca(c *sdk.Ctx) error {
	return c.Tx(func(tx sdk.Tx) error {
		b, err := datos.Biblioteca(tx)
		if err != nil {
			return err
		}
		return c.JSON(200, b)
	})
}

// subir recibe el mp3 tal cual y lo guarda sin tocarlo, con su calidad original.
func subir(c *sdk.Ctx) error {
	a, err := c.RecibirArchivo(dominio.MaximoAudio)
	if err != nil {
		return err
	}
	f, err := c.AbrirArchivo(a.ID)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := dominio.LeerMP3(f)
	if errors.Is(err, dominio.ErrNoEsMP3) {
		return sdk.ErrSolicitud("Este archivo no es un MP3 o está dañado.")
	}
	if err != nil {
		return err
	}
	info.Etiquetas = info.Etiquetas.Completar(c.Consulta("nombre"))
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Insertar(tx, datos.Nueva{ID: a.ID, Huella: a.Huella, Tamano: a.Tamano, Audio: info}); err != nil {
			return err
		}
		if err := tx.Auditar("cancion.subida", a.ID, nil); err != nil {
			return err
		}
		return responderCancion(c, tx, 201, a.ID)
	})
}

func responderCancion(c *sdk.Ctx, tx sdk.Tx, estado int, id string) error {
	x, err := datos.Obtener(tx, id)
	if err != nil {
		return err
	}
	return c.JSON(estado, x)
}

// El navegador guarda una copia una semana, para no bajar lo mismo cada vez.
const recordar = 7 * 24 * time.Hour

func audio(c *sdk.Ctx) error {
	return enviar(c, sdk.Envio{Tipo: "audio/mpeg", Recordar: recordar}, datos.Ejemplo, muestras.Audio)
}

func portada(c *sdk.Ctx) error {
	return enviar(c, sdk.Envio{Tipo: "image/jpeg", Recordar: recordar}, datos.EjemploDePortada, muestras.Portada)
}

// enviar entrega el archivo guardado sin consultar la base. Solo si no está,
// mira si es una de las muestras.
func enviar(c *sdk.Ctx, e sdk.Envio, cual func(sdk.Tx, string) (*int16, error), muestra func(int16) (io.ReadSeeker, error)) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	if err = c.EnviarArchivo(id, e); err == nil {
		return nil
	}
	if s, ok := errors.AsType[*sdk.Error](err); !ok || s.Estado != 404 {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		n, err := cual(tx, id)
		if err != nil {
			return err
		}
		if n == nil {
			return sdk.ErrNoEncontrado()
		}
		datos, err := muestra(*n)
		if err != nil {
			return err
		}
		return c.EnviarContenido(datos, e)
	})
}

func corregir(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	var d dominio.DatosCancion
	if err := c.Leer(&d); err != nil {
		return err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return sdk.ErrDatos(errs)
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Corregir(tx, id, d); err != nil {
			return err
		}
		if err := tx.Auditar("cancion.corregida", id, nil); err != nil {
			return err
		}
		return responderCancion(c, tx, 200, id)
	})
}

func cambiarPortada(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	a, err := c.RecibirArchivo(dominio.MaximoPortada)
	if err != nil {
		return err
	}
	f, err := c.AbrirArchivo(a.ID)
	if err != nil {
		return err
	}
	defer f.Close()
	if !dominio.EsPortada(f) {
		return sdk.ErrSolicitud("La portada debe ser una imagen JPEG de hasta 1000 píxeles por lado.")
	}
	return c.Tx(func(tx sdk.Tx) error {
		anterior, err := datos.CambiarPortada(tx, id, a.ID)
		if err != nil {
			return err
		}
		if anterior != nil {
			if err := c.BorrarArchivo(*anterior); err != nil {
				return err
			}
		}
		if err := tx.Auditar("cancion.portada", id, nil); err != nil {
			return err
		}
		return responderCancion(c, tx, 200, id)
	})
}

func eliminar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		portada, err := datos.Eliminar(tx, id)
		if err != nil {
			return err
		}
		if err := c.BorrarArchivo(id); err != nil {
			return err
		}
		if portada != nil {
			if err := c.BorrarArchivo(*portada); err != nil {
				return err
			}
		}
		if err := tx.Auditar("cancion.eliminada", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func marcar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	var d dominio.Marca
	if err := c.Leer(&d); err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Marcar(tx, id, d.Favorita); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func escuchada(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Escuchada(tx, id); err != nil {
			return err
		}
		return c.Vacio()
	})
}
