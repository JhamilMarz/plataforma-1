package api

import (
	"plataforma/modulos/inventario/datos"
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

func resumen(c *sdk.Ctx) error {
	hoy := c.Consulta("hoy")
	if !dominio.FechaValida(hoy) {
		return sdk.ErrSolicitud("Falta la fecha de hoy.")
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Resumen, error) {
		return datos.Resumen(tx, hoy, datos.Ver{Dinero: c.Puede(reportes), Ventas: c.Puede(vender), Compras: c.Puede(comprar)})
	})
}

func reporteVentas(c *sdk.Ctx) error {
	desde, hasta, err := entreFechas(c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.ReporteVentas, error) { return datos.ReporteVentas(tx, desde, hasta) })
}

func entreFechas(c *sdk.Ctx) (desde, hasta string, err error) {
	desde, hasta = c.Consulta("desde"), c.Consulta("hasta")
	if !dominio.FechaValida(desde) || !dominio.FechaValida(hasta) || desde > hasta {
		err = sdk.ErrSolicitud("Elige una fecha de inicio y una de fin, en orden.")
	}
	return desde, hasta, err
}

func valorPorCategoria(c *sdk.Ctx) error { return responder(c, 200, datos.ValorPorCategoria) }
