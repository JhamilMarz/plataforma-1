// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"plataforma/modulos/plantilla/datos"
	"plataforma/modulos/plantilla/dominio"
	"plataforma/sdk"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	r.Get("/", "plantilla.ver", listar)
	r.Post("/", "plantilla.editar", crear)
}

func listar(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		es, err := datos.Listar(tx, cur)
		if err != nil {
			return err
		}
		return c.JSON(200, sdk.NuevaPagina(es, cur, func(e dominio.Elemento) string { return e.ID }))
	})
}

func crear(c *sdk.Ctx) error {
	var d dominio.DatosElemento
	if err := c.Leer(&d); err != nil {
		return err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return sdk.ErrDatos(errs)
	}
	return c.Tx(func(tx sdk.Tx) error {
		e, err := datos.Insertar(tx, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("elemento.creado", e.ID, nil); err != nil {
			return err
		}
		return c.JSON(201, e)
	})
}
