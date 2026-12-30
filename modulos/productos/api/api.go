// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"plataforma/modulos/productos/datos"
	"plataforma/modulos/productos/dominio"
	"plataforma/sdk"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	r.Get("/", "productos.ver", listar)
	r.Post("/", "productos.editar", crear)
	r.Get("/total", "productos.ver", contar)
	r.Get("/{id}", "productos.ver", obtener)
	r.Put("/{id}", "productos.editar", actualizar)
	r.Delete("/{id}", "productos.eliminar", eliminar)
}

func listar(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		ps, err := datos.Listar(tx, cur, c.Consulta("q"))
		if err != nil {
			return err
		}
		return c.JSON(200, sdk.NuevaPagina(ps, cur, func(p dominio.Producto) string { return p.ID }))
	})
}

func contar(c *sdk.Ctx) error {
	return c.Tx(func(tx sdk.Tx) error {
		n, err := datos.Contar(tx, c.Consulta("q"))
		if err != nil {
			return err
		}
		return c.JSON(200, map[string]int{"total": n})
	})
}

func obtener(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		p, err := datos.Obtener(tx, id)
		if err != nil {
			return err
		}
		return c.JSON(200, p)
	})
}

func leer(c *sdk.Ctx) (dominio.DatosProducto, error) {
	var d dominio.DatosProducto
	if err := c.Leer(&d); err != nil {
		return d, err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return d, sdk.ErrDatos(errs)
	}
	return d, nil
}

func crear(c *sdk.Ctx) error {
	d, err := leer(c)
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		p, err := datos.Insertar(tx, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("producto.creado", p.ID, nil); err != nil {
			return err
		}
		return c.JSON(201, p)
	})
}

func actualizar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer(c)
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		p, err := datos.Actualizar(tx, id, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("producto.modificado", id, nil); err != nil {
			return err
		}
		return c.JSON(200, p)
	})
}

func eliminar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Eliminar(tx, id); err != nil {
			return err
		}
		if err := tx.Auditar("producto.eliminado", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}
