package api

import (
	"plataforma/modulos/inventario/datos"
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// contactos atiende a los clientes o a los proveedores.
type contactos struct{ tipo string }

func (h contactos) listar(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (sdk.Pagina[dominio.Contacto], error) {
		ks, err := datos.Contactos(tx, cur, h.tipo, corto(c.Consulta("q")), c.Consulta("vista") == "deben")
		return sdk.NuevaPagina(ks, cur, func(k dominio.Contacto) string { return k.ID }), err
	})
}

func (h contactos) contar(c *sdk.Ctx) error {
	return responderTotal(c, func(tx sdk.Tx) (int, error) {
		return datos.ContarContactos(tx, h.tipo, corto(c.Consulta("q")), c.Consulta("vista") == "deben")
	})
}

func (h contactos) obtener(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Contacto, error) { return datos.Contacto(tx, h.tipo, id) })
}

func (h contactos) crear(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosContacto](c)
	if err != nil {
		return err
	}
	return responder(c, 201, func(tx sdk.Tx) (dominio.Contacto, error) {
		k, err := datos.CrearContacto(tx, h.tipo, d)
		if err != nil {
			return k, err
		}
		return k, tx.Auditar(h.tipo+".creado", k.ID, nil)
	})
}

func (h contactos) actualizar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.DatosContacto](c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Contacto, error) {
		k, err := datos.ActualizarContacto(tx, h.tipo, id, d)
		if err != nil {
			return k, err
		}
		return k, tx.Auditar(h.tipo+".modificado", id, nil)
	})
}

func (h contactos) eliminar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.EliminarContacto(tx, h.tipo, id); err != nil {
			return err
		}
		if err := tx.Auditar(h.tipo+".eliminado", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}
