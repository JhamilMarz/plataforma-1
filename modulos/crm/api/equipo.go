package api

import (
	"time"

	"plataforma/modulos/crm/datos"
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

// entrar pone al día el equipo cuando alguien abre el CRM. No se audita,
// porque no cambia ningún dato del negocio.
func entrar(c *sdk.Ctx) error {
	equipo, err := c.Equipo(ver)
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.Sumar(tx, equipo); err != nil {
			return err
		}
		if err := datos.Entrar(tx, c.Usuario()); err != nil {
			return err
		}
		b, err := datos.Base(tx)
		if err != nil {
			return err
		}
		return c.JSON(200, b)
	})
}

func guardarAjustes(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosAjustes.Normalizar)
	if err != nil {
		return err
	}
	return guardar(c, 200, "ajustes.modificados", func(tx sdk.Tx, _ datos.Vista) (string, dominio.Base, error) {
		if err := datos.GuardarAjustes(tx, d); err != nil {
			return "", dominio.Base{}, err
		}
		b, err := datos.Base(tx)
		return c.Empresa().ID, b, err
	})
}

func cargas(c *sdk.Ctx) error {
	hoy, err := fecha(c, "hoy")
	if err != nil {
		return err
	}
	return leer(func(_ *sdk.Ctx, tx sdk.Tx, _ datos.Vista) ([]dominio.Carga, error) { return datos.Cargas(tx, hoy) })(c)
}

func guardarIntegrante(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosIntegrante.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "integrante.modificado", func(tx sdk.Tx, _ datos.Vista, id string) error {
		return datos.GuardarIntegrante(tx, id, d)
	})
}

func traspasar(c *sdk.Ctx) error {
	var d dominio.Traspaso
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	if err := c.Leer(&d); err != nil {
		return err
	}
	return guardar(c, 200, "trabajo.traspasado", func(tx sdk.Tx, _ datos.Vista) (string, map[string]int64, error) {
		n, err := datos.Traspasar(tx, id, d.A)
		return id, map[string]int64{"movidos": n}, err
	})
}

func resumen(c *sdk.Ctx) error {
	hoy, err := fecha(c, "hoy")
	if err != nil {
		return err
	}
	return leer(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) (dominio.Resumen, error) { return datos.Resumen(tx, v, hoy) })(c)
}

// rango lee ?desde= y ?hasta=, con un máximo que protege a la base.
func rango(c *sdk.Ctx, maximo int) (desde, hasta string, err error) {
	if desde, err = fecha(c, "desde"); err != nil {
		return "", "", err
	}
	if hasta, err = fecha(c, "hasta"); err != nil {
		return "", "", err
	}
	a, _ := time.Parse(time.DateOnly, desde)
	b, _ := time.Parse(time.DateOnly, hasta)
	if b.Before(a) || b.Sub(a) > time.Duration(maximo)*24*time.Hour {
		return "", "", sdk.ErrSolicitud("Ese periodo no es válido. Elige uno más corto.")
	}
	return desde, hasta, nil
}

func reporte(c *sdk.Ctx) error {
	desde, hasta, err := rango(c, 731)
	if err != nil {
		return err
	}
	return leer(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) (dominio.Reporte, error) {
		return datos.Reporte(tx, v, desde, hasta)
	})(c)
}
