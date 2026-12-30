package api

import (
	"plataforma/modulos/inventario/datos"
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

func (h ordenes) pagar(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosPago](c)
	if err != nil {
		return err
	}
	return h.cambiar(c, "pagada", func(tx sdk.Tx, id string) error {
		return datos.Pagar(tx, h.tipo, id, d, c.Puede(anularP), c.Usuario().Nombre)
	})
}

func (h ordenes) anularPago(c *sdk.Ctx) error {
	if !c.Puede(h.permiso) {
		return sinPermiso()
	}
	pago, err := c.ParamID("pago")
	if err != nil {
		return err
	}
	return h.paso(c, "pago_anulado", func(tx sdk.Tx, id string, p dominio.Paso) error {
		return datos.AnularPago(tx, h.tipo, id, pago, p.Fecha, c.Usuario().Nombre)
	})
}

// cuenta cambia lo que debe un contacto y responde con él.
func (h contactos) cuenta(c *sdk.Ctx, accion string, f func(tx sdk.Tx, orden, id string) error) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	orden := dominio.Venta
	if h.tipo == "proveedor" {
		orden = dominio.Compra
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Contacto, error) {
		if err := f(tx, orden, id); err != nil {
			return dominio.Contacto{}, err
		}
		if err := tx.Auditar(h.tipo+"."+accion, id, nil); err != nil {
			return dominio.Contacto{}, err
		}
		return datos.Contacto(tx, h.tipo, id)
	})
}

func (h contactos) abonar(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosPago](c)
	if err != nil {
		return err
	}
	return h.cuenta(c, "abono", func(tx sdk.Tx, orden, id string) error {
		return datos.Abonar(tx, orden, id, d, c.Usuario().Nombre)
	})
}

func (h contactos) saldoAnterior(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosSaldo](c)
	if err != nil {
		return err
	}
	return h.cuenta(c, "saldo_anterior", func(tx sdk.Tx, orden, id string) error {
		return datos.SaldoAnterior(tx, orden, id, d, c.Usuario().Nombre)
	})
}

func miCaja(c *sdk.Ctx) error {
	return responder(c, 200, func(tx sdk.Tx) (dominio.MiCaja, error) { return datos.MiCaja(tx, c.Puede(reportes)) })
}

// cambiarCaja audita y responde con el turno como quedó.
func cambiarCaja(c *sdk.Ctx, estado int, accion string, f func(tx sdk.Tx) (string, error)) error {
	return responder(c, estado, func(tx sdk.Tx) (dominio.FichaTurno, error) {
		id, err := f(tx)
		if err != nil {
			return dominio.FichaTurno{}, err
		}
		if err := tx.Auditar("caja."+accion, id, nil); err != nil {
			return dominio.FichaTurno{}, err
		}
		return datos.Turno(tx, id, c.Puede(reportes))
	})
}

func abrirCaja(c *sdk.Ctx) error {
	d, err := leer[dominio.AbrirCaja](c)
	if err != nil {
		return err
	}
	return cambiarCaja(c, 201, "abierta", func(tx sdk.Tx) (string, error) { return datos.AbrirCaja(tx, d, c.Usuario().Nombre) })
}

func cerrarCaja(c *sdk.Ctx) error {
	d, err := leer[dominio.CerrarCaja](c)
	if err != nil {
		return err
	}
	return cambiarCaja(c, 200, "cerrada", func(tx sdk.Tx) (string, error) { return datos.CerrarCaja(tx, d) })
}

func moverCaja(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosMovimientoCaja](c)
	if err != nil {
		return err
	}
	return cambiarCaja(c, 200, "movimiento", func(tx sdk.Tx) (string, error) { return datos.MoverCaja(tx, d, c.Usuario().Nombre) })
}

func turnos(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (sdk.Pagina[dominio.Turno], error) {
		ts, err := datos.Turnos(tx, cur, c.Puede(reportes))
		return sdk.NuevaPagina(ts, cur, func(t dominio.Turno) string { return t.ID }), err
	})
}

func turno(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.FichaTurno, error) { return datos.Turno(tx, id, c.Puede(reportes)) })
}

func reporteDinero(c *sdk.Ctx) error {
	desde, hasta, err := entreFechas(c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.ReporteDinero, error) { return datos.ReporteDinero(tx, desde, hasta) })
}
