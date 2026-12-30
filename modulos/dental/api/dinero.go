package api

import (
	"strings"

	"plataforma/modulos/dental/datos"
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

func listarPresupuestos(c *sdk.Ctx) error {
	return listar(c, func(tx sdk.Tx, cur sdk.Cursor) ([]dominio.Presupuesto, error) {
		return datos.ListarPresupuestos(tx, cur, strings.TrimSpace(c.Consulta("q")), c.Consulta("estado"))
	}, func(p dominio.Presupuesto) string { return p.ID })
}

func contarPresupuestos(c *sdk.Ctx) error {
	return contar(c, func(tx sdk.Tx) (int, error) {
		return datos.ContarPresupuestos(tx, strings.TrimSpace(c.Consulta("q")), c.Consulta("estado"))
	})
}

func obtenerPresupuesto(c *sdk.Ctx) error { return porID(c, datos.Presupuesto) }

func leerPresupuesto(c *sdk.Ctx) (dominio.DatosPresupuesto, error) {
	d, err := leer[dominio.DatosPresupuesto](c)
	if err != nil {
		return d, err
	}
	return d, ids(map[string]string{"paciente_id": d.PacienteID, "especialista_id": d.EspecialistaID})
}

func crearPresupuesto(c *sdk.Ctx) error {
	d, err := leerPresupuesto(c)
	if err != nil {
		return err
	}
	return guardar(c, "presupuesto", func(tx sdk.Tx, _ string) (r dominio.PresupuestoCompleto, id string, err error) {
		if id, err = datos.CrearPresupuesto(tx, d); err != nil {
			return r, id, err
		}
		r, err = datos.Presupuesto(tx, id)
		return r, id, err
	})
}

func modificarPresupuesto(c *sdk.Ctx) error {
	d, err := leerPresupuesto(c)
	if err != nil {
		return err
	}
	return guardar(c, "presupuesto", func(tx sdk.Tx, id string) (r dominio.PresupuestoCompleto, _ string, err error) {
		if err = datos.ModificarPresupuesto(tx, id, d); err != nil {
			return r, id, err
		}
		r, err = datos.Presupuesto(tx, id)
		return r, id, err
	})
}

func cambiarPresupuesto(c *sdk.Ctx) error {
	var d dominio.Estado
	if err := c.Leer(&d); err != nil {
		return err
	}
	return guardar(c, "presupuesto", func(tx sdk.Tx, id string) (r dominio.PresupuestoCompleto, _ string, err error) {
		if err = datos.CambiarPresupuesto(tx, id, d.Estado); err != nil {
			return r, id, err
		}
		r, err = datos.Presupuesto(tx, id)
		return r, id, err
	})
}

func miCaja(c *sdk.Ctx) error { return responder(c, datos.MiCaja) }

func abrirCaja(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosApertura](c)
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		id, err := datos.AbrirCaja(tx, d, c.Usuario().Nombre)
		if err != nil {
			return err
		}
		if err := tx.Auditar("caja.abierta", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func cerrarCaja(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosCierre](c)
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		r, err := datos.CerrarCaja(tx, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("caja.cerrada", r.ID, nil); err != nil {
			return err
		}
		return c.JSON(200, r)
	})
}

func listarCajas(c *sdk.Ctx) error {
	return listar(c, datos.ListarCajas, func(x dominio.Caja) string { return x.ID })
}

func obtenerCaja(c *sdk.Ctx) error { return porID(c, datos.Caja) }

func registrar(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosMovimiento](c)
	if err != nil {
		return err
	}
	return guardar(c, "movimiento", func(tx sdk.Tx, _ string) (dominio.Movimiento, string, error) {
		m, err := datos.Registrar(tx, d, c.Usuario().Nombre, c.Puede(finanzas))
		return m, m.ID, err
	})
}

// registrarGasto es para quien administra las finanzas pero no cobra.
func registrarGasto(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosMovimiento](c)
	if err != nil {
		return err
	}
	if d.PacienteID != "" {
		return sdk.ErrSolicitud("Los pagos de pacientes se registran en la caja.")
	}
	return guardar(c, "movimiento", func(tx sdk.Tx, _ string) (dominio.Movimiento, string, error) {
		m, err := datos.Registrar(tx, d, c.Usuario().Nombre, true)
		return m, m.ID, err
	})
}

// filtroMovimientos lee ?q=, ?tipo=, ?desde= y ?hasta=. Todo puede faltar.
func filtroMovimientos(c *sdk.Ctx) (q, tipo, desde, hasta string, err error) {
	q, tipo, desde, hasta = strings.TrimSpace(c.Consulta("q")), c.Consulta("tipo"), c.Consulta("desde"), c.Consulta("hasta")
	for _, f := range []string{desde, hasta} {
		if f != "" && !dominio.EsFecha(f) {
			err = sdk.ErrSolicitud("La fecha no es válida.")
		}
	}
	return q, tipo, desde, hasta, err
}

func listarMovimientos(c *sdk.Ctx) error {
	q, tipo, desde, hasta, err := filtroMovimientos(c)
	if err != nil {
		return err
	}
	return listar(c, func(tx sdk.Tx, cur sdk.Cursor) ([]dominio.Movimiento, error) {
		return datos.ListarMovimientos(tx, cur, q, tipo, desde, hasta)
	}, func(m dominio.Movimiento) string { return m.ID })
}

func contarMovimientos(c *sdk.Ctx) error {
	q, tipo, desde, hasta, err := filtroMovimientos(c)
	if err != nil {
		return err
	}
	return contar(c, func(tx sdk.Tx) (int, error) { return datos.ContarMovimientos(tx, q, tipo, desde, hasta) })
}

// obtenerMovimiento es el recibo de un paciente. Lo demás, como los gastos,
// solo lo ve quien puede ver las finanzas.
func obtenerMovimiento(c *sdk.Ctx) error {
	return porID(c, func(tx sdk.Tx, id string) (dominio.Movimiento, error) {
		m, err := datos.Movimiento(tx, id)
		if err == nil && m.PacienteID == "" && !c.Puede(finanzas) {
			return dominio.Movimiento{}, sdk.ErrNoEncontrado()
		}
		return m, err
	})
}

func anularMovimiento(c *sdk.Ctx) error {
	d, err := leer[dominio.Motivo](c)
	if err != nil {
		return err
	}
	return cambiar(c, "movimiento.anulado", func(tx sdk.Tx, id string) error { return datos.AnularMovimiento(tx, id, d.Motivo, c.Puede(finanzas)) })
}
