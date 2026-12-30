package api

import (
	"plataforma/modulos/crm/datos"
	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

func listarCasos(c *sdk.Ctx) error {
	ver, err := opcion(c, "ver", "abiertos", "cola", "resueltos")
	if err != nil {
		return err
	}
	return pagina(c, func(x dominio.Caso) string { return x.ID }, func(tx sdk.Tx, v datos.Vista, cur sdk.Cursor) ([]dominio.Caso, error) {
		return datos.Casos(tx, v, cur, c.Consulta("q"), ver)
	})
}

func crearCaso(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.DatosCaso) (dominio.DatosCaso, dominio.Errores) { return d.Normalizar(true) })
	if err != nil {
		return err
	}
	return crear(c, "caso.creado", func(tx sdk.Tx, v datos.Vista) (string, error) { return datos.CrearCaso(tx, v, d) })
}

func cambiarCaso(c *sdk.Ctx) error {
	d, err := cuerpo(c, func(d dominio.DatosCaso) (dominio.DatosCaso, dominio.Errores) { return d.Normalizar(false) })
	if err != nil {
		return err
	}
	return cambiar(c, "caso.modificado", func(tx sdk.Tx, v datos.Vista, id string) error { return datos.CambiarCaso(tx, v, id, d) })
}

func moverCaso(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.EstadoCaso.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "caso."+d.Estado, func(tx sdk.Tx, v datos.Vista, id string) error { return datos.MoverCaso(tx, v, id, d.Estado) })
}

// filtroTareas lee ?ver= y ?hoy=.
func filtroTareas(c *sdk.Ctx) (ver, hoy string, err error) {
	if ver, err = opcion(c, "ver", "hoy", "proximas", "hechas"); err == nil {
		hoy, err = fecha(c, "hoy")
	}
	return ver, hoy, err
}

func listarTareas(c *sdk.Ctx) error {
	ver, hoy, err := filtroTareas(c)
	if err != nil {
		return err
	}
	return pagina(c, func(x dominio.Tarea) string { return x.ID }, func(tx sdk.Tx, v datos.Vista, cur sdk.Cursor) ([]dominio.Tarea, error) {
		return datos.Tareas(tx, v, cur, ver, hoy)
	})
}

func contarTareas(c *sdk.Ctx) error {
	ver, hoy, err := filtroTareas(c)
	if err != nil {
		return err
	}
	return total(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) (int, error) { return datos.ContarTareas(tx, v, ver, hoy) })(c)
}

func agenda(c *sdk.Ctx) error {
	desde, hasta, err := rango(c, 62)
	if err != nil {
		return err
	}
	return leer(func(_ *sdk.Ctx, tx sdk.Tx, v datos.Vista) ([]dominio.Tarea, error) {
		return datos.Agenda(tx, v, desde, hasta)
	})(c)
}

func crearTarea(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosTarea.Normalizar)
	if err != nil {
		return err
	}
	return crear(c, "tarea.creada", func(tx sdk.Tx, v datos.Vista) (string, error) { return datos.CrearTarea(tx, v, d) })
}

func cambiarTarea(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.DatosTarea.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "tarea.modificada", func(tx sdk.Tx, v datos.Vista, id string) error { return datos.CambiarTarea(tx, v, id, d) })
}

func terminarTarea(c *sdk.Ctx) error {
	d, err := cuerpo(c, dominio.Hecha.Normalizar)
	if err != nil {
		return err
	}
	return cambiar(c, "tarea.terminada", func(tx sdk.Tx, v datos.Vista, id string) error { return datos.TerminarTarea(tx, v, id, d) })
}
