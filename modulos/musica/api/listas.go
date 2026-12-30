package api

import (
	"plataforma/modulos/musica/datos"
	"plataforma/modulos/musica/dominio"
	"plataforma/sdk"
)

func leerLista(c *sdk.Ctx) (dominio.DatosLista, error) {
	var d dominio.DatosLista
	if err := c.Leer(&d); err != nil {
		return d, err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return d, sdk.ErrDatos(errs)
	}
	return d, nil
}

func crearLista(c *sdk.Ctx) error {
	d, err := leerLista(c)
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		l, err := datos.CrearLista(tx, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("lista.creada", l.ID, nil); err != nil {
			return err
		}
		return c.JSON(201, l)
	})
}

func cambiarLista(c *sdk.Ctx) error {
	d, err := leerLista(c)
	if err != nil {
		return err
	}
	return enLista(c, "lista.modificada", func(tx sdk.Tx, id string) error { return datos.CambiarLista(tx, id, d) })
}

func leerSeleccion(c *sdk.Ctx) ([]string, error) {
	var s dominio.Seleccion
	if err := c.Leer(&s); err != nil {
		return nil, err
	}
	for _, id := range s.Canciones {
		if !sdk.EsID(id) {
			return nil, sdk.ErrSolicitud("Una de las canciones no es válida.")
		}
	}
	if s.Canciones == nil || len(s.Canciones) > dominio.MaximoCanciones {
		return nil, sdk.ErrSolicitud("La selección de canciones no es válida.")
	}
	return s.Canciones, nil
}

func agregar(c *sdk.Ctx) error {
	s, err := leerSeleccion(c)
	if err != nil {
		return err
	}
	return enLista(c, "lista.modificada", func(tx sdk.Tx, id string) error { return datos.Agregar(tx, id, s) })
}

func ordenar(c *sdk.Ctx) error {
	s, err := leerSeleccion(c)
	if err != nil {
		return err
	}
	return enLista(c, "lista.modificada", func(tx sdk.Tx, id string) error { return datos.Ordenar(tx, id, s) })
}

// enLista hace un cambio en la lista de la ruta y responde cómo quedó.
func enLista(c *sdk.Ctx, accion string, cambio func(tx sdk.Tx, id string) error) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := cambio(tx, id); err != nil {
			return err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return err
		}
		l, err := datos.ObtenerLista(tx, id)
		if err != nil {
			return err
		}
		return c.JSON(200, l)
	})
}

func eliminarLista(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.EliminarLista(tx, id); err != nil {
			return err
		}
		if err := tx.Auditar("lista.eliminada", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}
