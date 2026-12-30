package api

import (
	"plataforma/modulos/inventario/datos"
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// ordenes atiende las ventas o las compras.
type ordenes struct{ tipo, permiso string }

func (h ordenes) filtro(c *sdk.Ctx) (datos.FiltroOrdenes, error) {
	contacto, err := idOpcional(c, "contacto")
	return datos.FiltroOrdenes{Tipo: h.tipo, Busca: corto(c.Consulta("q")), Estado: c.Consulta("estado"), Contacto: contacto}, err
}

func (h ordenes) listar(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	f, err := h.filtro(c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (sdk.Pagina[dominio.OrdenResumen], error) {
		os, err := datos.Ordenes(tx, cur, f)
		return sdk.NuevaPagina(os, cur, func(o dominio.OrdenResumen) string { return o.ID }), err
	})
}

func (h ordenes) contar(c *sdk.Ctx) error {
	f, err := h.filtro(c)
	if err != nil {
		return err
	}
	return responderTotal(c, func(tx sdk.Tx) (int, error) { return datos.ContarOrdenes(tx, f) })
}

func (h ordenes) obtener(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Orden, error) { return datos.Orden(tx, h.tipo, id) })
}

func (h ordenes) crear(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosOrden](c)
	if err != nil {
		return err
	}
	return responder(c, 201, func(tx sdk.Tx) (dominio.Orden, error) {
		id, nueva, err := datos.CrearOrden(tx, h.tipo, d, c.Usuario().Nombre)
		if err != nil {
			return dominio.Orden{}, err
		}
		if nueva {
			if err := tx.Auditar(h.tipo+".creada", id, map[string]any{"accion": d.Accion}); err != nil {
				return dominio.Orden{}, err
			}
		}
		return datos.Orden(tx, h.tipo, id)
	})
}

func (h ordenes) actualizar(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosOrden](c)
	if err != nil {
		return err
	}
	return h.cambiar(c, "modificada", func(tx sdk.Tx, id string) error {
		return datos.ActualizarOrden(tx, h.tipo, id, d, c.Usuario().Nombre)
	})
}

// cambiar aplica f, lo audita y responde con la orden como quedó.
func (h ordenes) cambiar(c *sdk.Ctx, accion string, f func(tx sdk.Tx, id string) error) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Orden, error) {
		if err := f(tx, id); err != nil {
			return dominio.Orden{}, err
		}
		if err := tx.Auditar(h.tipo+"."+accion, id, nil); err != nil {
			return dominio.Orden{}, err
		}
		return datos.Orden(tx, h.tipo, id)
	})
}

func (h ordenes) paso(c *sdk.Ctx, accion string, f func(tx sdk.Tx, id string, p dominio.Paso) error) error {
	p, err := leer[dominio.Paso](c)
	if err != nil {
		return err
	}
	return h.cambiar(c, accion, func(tx sdk.Tx, id string) error { return f(tx, id, p) })
}

func (h ordenes) confirmar(c *sdk.Ctx) error {
	return h.paso(c, "confirmada", func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.Confirmar(tx, h.tipo, id, p.Version)
	})
}

func (h ordenes) mover(c *sdk.Ctx) error {
	return h.paso(c, map[string]string{dominio.Venta: "entregada", dominio.Compra: "recibida"}[h.tipo], func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.Mover(tx, h.tipo, id, p, false, c.Usuario().Nombre)
	})
}

func (h ordenes) cerrar(c *sdk.Ctx) error {
	return h.paso(c, "cerrada", func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.Cerrar(tx, h.tipo, id, p, c.Usuario().Nombre)
	})
}

// Devolver y anular piden su propio permiso y también el de vender o comprar.
func (h ordenes) devolver(c *sdk.Ctx) error {
	if !c.Puede(h.permiso) {
		return sinPermiso()
	}
	return h.paso(c, "devuelta", func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.Mover(tx, h.tipo, id, p, true, c.Usuario().Nombre)
	})
}

func (h ordenes) anular(c *sdk.Ctx) error {
	if !c.Puede(h.permiso) {
		return sinPermiso()
	}
	return h.paso(c, "anulada", func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.Anular(tx, h.tipo, id, p, c.Usuario().Nombre)
	})
}

func sinPermiso() error {
	return &sdk.Error{Estado: 403, Codigo: "sin_acceso", Mensaje: "No tienes acceso."}
}

func (h ordenes) eliminar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.EliminarOrden(tx, h.tipo, id); err != nil {
			return err
		}
		if err := tx.Auditar(h.tipo+".eliminada", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}
