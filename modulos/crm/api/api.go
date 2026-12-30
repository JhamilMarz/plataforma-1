// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"time"

	"plataforma/modulos/crm/datos"
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

const (
	ver        = "crm.ver"
	editar     = "crm.editar"
	equipo     = "crm.equipo"
	eliminar   = "crm.eliminar"
	configurar = "crm.configurar"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	r.Get("/base", ver, leer(func(_ *sdk.Ctx, tx sdk.Tx, _ datos.Vista) (dominio.Base, error) { return datos.Base(tx) }))
	r.Post("/entrada", ver, entrar)
	r.Put("/ajustes", configurar, guardarAjustes)
	r.Get("/resumen", ver, resumen)
	r.Get("/reporte", ver, reporte)

	r.Get("/equipo", equipo, cargas)
	r.Put("/equipo/{id}", configurar, guardarIntegrante)
	r.Post("/equipo/{id}/traspaso", equipo, traspasar)

	r.Get("/contactos", ver, listarContactos)
	r.Post("/contactos", editar, crearContacto)
	r.Get("/contactos/total", ver, total(func(c *sdk.Ctx, tx sdk.Tx, _ datos.Vista) (int, error) {
		return datos.ContarContactos(tx, c.Consulta("q"))
	}))
	r.Get("/contactos/inactivos", ver, inactivos)
	r.Post("/contactos/importar", editar, importar)
	r.Get("/contactos/{id}", ver, ficha(datos.FichaContacto))
	r.Put("/contactos/{id}", editar, cambiarContacto)
	r.Delete("/contactos/{id}", eliminar, borrar("contacto.eliminado", func(tx sdk.Tx, _ datos.Vista, id string) error {
		return datos.EliminarContacto(tx, id)
	}))
	r.Post("/seguimientos", editar, anotar)
	r.Delete("/seguimientos/{id}", editar, borrar("nota.eliminada", func(tx sdk.Tx, _ datos.Vista, id string) error {
		return datos.EliminarNota(tx, id)
	}))

	r.Get("/oportunidades", ver, listarOportunidades)
	r.Post("/oportunidades", editar, crearOportunidad)
	r.Get("/oportunidades/total", ver, total(func(c *sdk.Ctx, tx sdk.Tx, v datos.Vista) (int, error) {
		return datos.ContarOportunidades(tx, v, c.Consulta("q"), c.Consulta("estado"))
	}))
	r.Get("/oportunidades/tablero", ver, leer(func(c *sdk.Ctx, tx sdk.Tx, v datos.Vista) (dominio.Tablero, error) {
		return datos.Tablero(tx, v, c.Consulta("q"))
	}))
	r.Get("/oportunidades/{id}", ver, ficha(datos.FichaOportunidad))
	r.Put("/oportunidades/{id}", editar, cambiarOportunidad)
	r.Put("/oportunidades/{id}/etapa", editar, moverOportunidad)
	r.Put("/oportunidades/{id}/espera", editar, esperarRespuesta)
	r.Post("/oportunidades/{id}/cierre", editar, cerrarOportunidad)
	r.Post("/oportunidades/{id}/cotizaciones", editar, crearCotizacion)
	r.Delete("/oportunidades/{id}", eliminar, borrar("venta.eliminada", datos.EliminarOportunidad))
	r.Get("/cotizaciones/{id}", ver, ficha(datos.Cotizacion))
	r.Put("/cotizaciones/{id}", editar, cambiarCotizacion)
	r.Put("/cotizaciones/{id}/estado", editar, responderCotizacion)

	r.Get("/casos", ver, listarCasos)
	r.Post("/casos", editar, crearCaso)
	r.Get("/casos/total", ver, total(func(c *sdk.Ctx, tx sdk.Tx, v datos.Vista) (int, error) {
		return datos.ContarCasos(tx, v, c.Consulta("q"), c.Consulta("ver"))
	}))
	r.Get("/casos/{id}", ver, ficha(datos.FichaCaso))
	r.Put("/casos/{id}", editar, cambiarCaso)
	r.Put("/casos/{id}/estado", editar, moverCaso)
	r.Delete("/casos/{id}", eliminar, borrar("caso.eliminado", datos.EliminarCaso))

	r.Get("/tareas", ver, listarTareas)
	r.Post("/tareas", editar, crearTarea)
	r.Get("/tareas/total", ver, contarTareas)
	r.Get("/tareas/agenda", ver, agenda)
	r.Put("/tareas/{id}", editar, cambiarTarea)
	r.Put("/tareas/{id}/hecha", editar, terminarTarea)
	r.Delete("/tareas/{id}", editar, borrar("tarea.eliminada", datos.EliminarTarea))
}

// vista dice qué puede ver la persona. ?responsable= la limita a alguien.
func vista(c *sdk.Ctx) datos.Vista {
	return datos.Vista{Todo: c.Puede(equipo), Yo: c.Usuario().ID, De: c.Consulta("responsable")}
}

// leer responde lo que devuelve f.
func leer[T any](f func(*sdk.Ctx, sdk.Tx, datos.Vista) (T, error)) sdk.Handler {
	return func(c *sdk.Ctx) error {
		return c.Tx(func(tx sdk.Tx) error {
			r, err := f(c, tx, vista(c))
			if err != nil {
				return err
			}
			return c.JSON(200, r)
		})
	}
}

// ficha responde algo que se pide por su id.
func ficha[T any](f func(sdk.Tx, datos.Vista, string) (T, error)) sdk.Handler {
	return func(c *sdk.Ctx) error {
		id, err := c.ParamID("id")
		if err != nil {
			return err
		}
		return leer(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) (T, error) { return f(tx, v, id) })(c)
	}
}

func total(f func(*sdk.Ctx, sdk.Tx, datos.Vista) (int, error)) sdk.Handler {
	return leer(func(c *sdk.Ctx, tx sdk.Tx, v datos.Vista) (map[string]int, error) {
		n, err := f(c, tx, v)
		return map[string]int{"total": n}, err
	})
}

func pagina[T any](c *sdk.Ctx, id func(T) string, f func(sdk.Tx, datos.Vista, sdk.Cursor) ([]T, error)) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		items, err := f(tx, vista(c), cur)
		if err != nil {
			return err
		}
		return c.JSON(200, sdk.NuevaPagina(items, cur, id))
	})
}

// guardar hace un cambio, lo audita y responde lo que devuelve f. Registra
// antes a la persona en el equipo, porque puede quedar como responsable.
func guardar[T any](c *sdk.Ctx, estado int, accion string, f func(sdk.Tx, datos.Vista) (string, T, error)) error {
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Entrar(tx, c.Usuario()); err != nil {
			return err
		}
		id, r, err := f(tx, vista(c))
		if err != nil {
			return err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return err
		}
		return c.JSON(estado, r)
	})
}

// creado responde el id de algo nuevo.
type creado struct {
	ID string `json:"id"`
}

func crear(c *sdk.Ctx, accion string, f func(sdk.Tx, datos.Vista) (string, error)) error {
	return guardar(c, 201, accion, func(tx sdk.Tx, v datos.Vista) (string, creado, error) {
		id, err := f(tx, v)
		return id, creado{id}, err
	})
}

// cambiar aplica f al id de la ruta. Responde vacío.
func cambiar(c *sdk.Ctx, accion string, f func(sdk.Tx, datos.Vista, string) error) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Entrar(tx, c.Usuario()); err != nil {
			return err
		}
		if err := f(tx, vista(c), id); err != nil {
			return err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func borrar(accion string, f func(sdk.Tx, datos.Vista, string) error) sdk.Handler {
	return func(c *sdk.Ctx) error { return cambiar(c, accion, f) }
}

// cuerpo lee y valida lo que envió la persona.
func cuerpo[T any](c *sdk.Ctx, normalizar func(T) (T, dominio.Errores)) (T, error) {
	var d T
	if err := c.Leer(&d); err != nil {
		return d, err
	}
	d, errs := normalizar(d)
	if len(errs) > 0 {
		return d, sdk.ErrDatos(errs)
	}
	return d, nil
}

// fecha lee una fecha de la consulta. Vacía es hoy, en UTC.
func fecha(c *sdk.Ctx, nombre string) (string, error) {
	v := c.Consulta(nombre)
	if v == "" {
		return time.Now().UTC().Format(time.DateOnly), nil
	}
	if !dominio.EsFecha(v) {
		return "", sdk.ErrSolicitud("La fecha debe tener la forma AAAA-MM-DD.")
	}
	return v, nil
}

func opcion(c *sdk.Ctx, nombre string, validas ...string) (string, error) {
	v := c.Consulta(nombre)
	for _, x := range append(validas, "") {
		if v == x {
			return v, nil
		}
	}
	return "", sdk.ErrSolicitud("El filtro no es válido.")
}
