package api

import (
	"time"

	"plataforma/modulos/crm/datos"
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

func listarContactos(c *sdk.Ctx) error {
	return pagina(c, func(x dominio.Contacto) string { return x.ID }, func(tx sdk.Tx, _ datos.Vista, cur sdk.Cursor) ([]dominio.Contacto, error) {
		return datos.Contactos(tx, cur, c.Consulta("q"))
	})
}

func crearContacto(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosContacto.Normalizar)
	if err != nil {
		return err
	}
	return guardar(c, 201, "contacto.creado", func(tx sdk.Tx, _ datos.Vista) (string, dominio.Contacto, error) {
		x, err := datos.CrearContacto(tx, d)
		return x.ID, x, err
	})
}

func cambiarContacto(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosContacto.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "contacto.modificado", func(tx sdk.Tx, _ datos.Vista, id string) error {
		_, err := datos.CambiarContacto(tx, id, d)
		return err
	})
}

func inactivos(c *sdk.Ctx) error {
	hoy, err := fecha(c, "hoy")
	if err != nil {
		return err
	}
	return leer(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) ([]dominio.Inactivo, error) {
		return datos.Inactivos(tx, v, hoy, 100)
	})(c)
}

// importar guarda las filas correctas y dice qué falló en las demás.
func importar(c *sdk.Ctx) error {
	var d dominio.Importacion
	if err := c.Leer(&d); err != nil {
		return err
	}
	if len(d.Contactos) == 0 || len(d.Contactos) > dominio.MaximoImportar {
		return sdk.ErrSolicitud("Envía entre 1 y 200 clientes por vez.")
	}
	r := dominio.Importado{Errores: []dominio.ErrorFila{}}
	bien := []dominio.DatosContacto{}
	for i, x := range d.Contactos {
		x, errs := x.Normalizar()
		if len(errs) == 0 {
			bien = append(bien, x)
			continue
		}
		for _, campo := range []string{"nombre", "telefono", "correo", "empresa", "cargo", "notas", "origen"} {
			if m := errs[campo]; m != "" {
				r.Errores = append(r.Errores, dominio.ErrorFila{Fila: i, Mensaje: m})
				break
			}
		}
	}
	return guardar(c, 200, "contactos.importados", func(tx sdk.Tx, _ datos.Vista) (string, dominio.Importado, error) {
		var err error
		r.Repetidos, err = datos.Importar(tx, bien)
		r.Creados = len(bien) - r.Repetidos
		return c.Empresa().ID, r, err
	})
}

func anotar(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosSeguimiento.Normalizar)
	if err != nil {
		return err
	}
	return crear(c, "nota.creada", func(tx sdk.Tx, v datos.Vista) (string, error) { return datos.Anotar(tx, v, d) })
}

func listarOportunidades(c *sdk.Ctx) error {
	estado, err := opcion(c, "estado", "abierta", "ganada", "perdida", "espera")
	if err != nil {
		return err
	}
	return pagina(c, func(x dominio.Oportunidad) string { return x.ID }, func(tx sdk.Tx, v datos.Vista, cur sdk.Cursor) ([]dominio.Oportunidad, error) {
		return datos.Oportunidades(tx, v, cur, c.Consulta("q"), estado)
	})
}

func crearOportunidad(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.DatosOportunidad) (dominio.DatosOportunidad, dominio.Errores) {
		return d.Normalizar(true)
	})
	if err != nil {
		return err
	}
	return crear(c, "venta.creada", func(tx sdk.Tx, v datos.Vista) (string, error) { return datos.CrearOportunidad(tx, v, d) })
}

func cambiarOportunidad(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.DatosOportunidad) (dominio.DatosOportunidad, dominio.Errores) {
		return d.Normalizar(false)
	})
	if err != nil {
		return err
	}
	return cambiar(c, "venta.modificada", func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.CambiarOportunidad(tx, v, id, d)
	})
}

func moverOportunidad(c *sdk.Ctx) error {
	var d dominio.CambioEtapa
	if err := c.Leer(&d); err != nil {
		return err
	}
	return cambiar(c, "venta.movida", func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.MoverOportunidad(tx, v, id, d.EtapaID)
	})
}

func esperarRespuesta(c *sdk.Ctx) error {
	var d dominio.Espera
	if err := c.Leer(&d); err != nil {
		return err
	}
	return cambiar(c, "venta.respuesta", func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.EsperarRespuesta(tx, v, id, d.Espera)
	})
}

func cerrarOportunidad(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.Cierre) (dominio.Cierre, dominio.Errores) { return d.Normalizar(time.Now()) })
	if err != nil {
		return err
	}
	return cambiar(c, "venta."+d.Estado, func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.CerrarOportunidad(tx, v, id, d)
	})
}

func crearCotizacion(c *sdk.Ctx) error {
	venta, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := cuerpo(c, dominio.DatosCotizacion.Normalizar)
	if err != nil {
		return err
	}
	return crear(c, "cotizacion.creada", func(tx sdk.Tx, v datos.Vista) (string, error) { return datos.CrearCotizacion(tx, v, venta, d) })
}

func cambiarCotizacion(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosCotizacion.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "cotizacion.modificada", func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.CambiarCotizacion(tx, v, id, d)
	})
}

func responderCotizacion(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.EstadoCotizacion) (dominio.EstadoCotizacion, dominio.Errores) {
		return d.Normalizar(time.Now())
	})
	if err != nil {
		return err
	}
	return cambiar(c, "cotizacion."+d.Estado, func(tx sdk.Tx, v datos.Vista, id string) error {
		return datos.ResponderCotizacion(tx, v, id, d)
	})
}
