// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"strconv"
	"time"

	"plataforma/modulos/dental/datos"
	"plataforma/modulos/dental/dominio"
	"plataforma/sdk"
)

const (
	ver          = "dental.ver"
	agendar      = "dental.agendar"
	clinica      = "dental.clinica"
	atender      = "dental.atender"
	presupuestar = "dental.presupuestar"
	cobrar       = "dental.cobrar"
	finanzas     = "dental.finanzas"
	configurar   = "dental.configurar"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	r.Get("/base", ver, base)
	r.Get("/inicio", ver, inicio)
	r.Get("/reportes", finanzas, reporte)
	r.Get("/reportes/balance", finanzas, balance)
	r.Put("/ajustes", configurar, guardarAjustes)
	r.Post("/especialistas", configurar, guardarEspecialista)
	r.Put("/especialistas/{id}", configurar, guardarEspecialista)
	r.Post("/tratamientos", configurar, guardarTratamiento)
	r.Put("/tratamientos/{id}", configurar, guardarTratamiento)
	r.Post("/tratamientos/habituales", configurar, agregarHabituales)

	r.Get("/citas", ver, listarCitas)
	r.Post("/citas", agendar, guardarCita)
	r.Get("/citas/{id}", ver, obtenerCita)
	r.Put("/citas/{id}", agendar, guardarCita)
	r.Put("/citas/{id}/estado", agendar, cambiarCita)

	r.Get("/pacientes", ver, listarPacientes)
	r.Post("/pacientes", agendar, guardarPaciente)
	r.Get("/pacientes/total", ver, contarPacientes)
	r.Get("/pacientes/{id}", ver, obtenerPaciente)
	r.Put("/pacientes/{id}", agendar, guardarPaciente)
	r.Put("/pacientes/{id}/control", agendar, cambiarControl)
	r.Get("/pacientes/{id}/citas", ver, citasDe)
	r.Get("/pacientes/{id}/cuenta", ver, cuenta)

	r.Get("/pacientes/{id}/clinica", clinica, verClinica)
	r.Put("/pacientes/{id}/antecedentes", atender, guardarAntecedentes)
	r.Post("/pacientes/{id}/hallazgos", atender, marcar)
	r.Delete("/hallazgos/{id}", atender, desmarcar)
	r.Post("/pacientes/{id}/atenciones", atender, registrarAtencion)
	r.Put("/evoluciones/{id}/anular", atender, anularEvolucion)
	r.Get("/pacientes/{id}/archivos", clinica, listarArchivos)
	r.Post("/pacientes/{id}/archivos", atender, subirArchivo)
	r.Get("/archivos/{id}", clinica, enviarArchivo)
	r.Delete("/archivos/{id}", atender, eliminarArchivo)

	r.Get("/presupuestos", ver, listarPresupuestos)
	r.Post("/presupuestos", presupuestar, crearPresupuesto)
	r.Get("/presupuestos/total", ver, contarPresupuestos)
	r.Get("/presupuestos/{id}", ver, obtenerPresupuesto)
	r.Put("/presupuestos/{id}", presupuestar, modificarPresupuesto)
	r.Put("/presupuestos/{id}/estado", presupuestar, cambiarPresupuesto)

	r.Get("/caja", cobrar, miCaja)
	r.Post("/caja", cobrar, abrirCaja)
	r.Put("/caja/cerrar", cobrar, cerrarCaja)
	r.Get("/por-cobrar", cobrar, porCobrar)
	r.Get("/cajas", finanzas, listarCajas)
	r.Get("/cajas/{id}", finanzas, obtenerCaja)
	r.Post("/movimientos", cobrar, registrar)
	r.Post("/gastos", finanzas, registrarGasto)
	r.Get("/movimientos", finanzas, listarMovimientos)
	r.Get("/movimientos/total", finanzas, contarMovimientos)
	r.Get("/movimientos/resumen", finanzas, resumirMovimientos)
	r.Get("/movimientos/{id}", ver, obtenerMovimiento)
	r.Put("/movimientos/{id}/anular", cobrar, anularMovimiento)
}

// leer decodifica y valida el cuerpo.
func leer[T interface {
	Normalizar() (T, map[string]string)
}](c *sdk.Ctx) (T, error) {
	var d T
	if err := c.Leer(&d); err != nil {
		return d, err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return d, sdk.ErrDatos(errs)
	}
	return d, nil
}

// responder envía lo que devuelve una consulta.
func responder[T any](c *sdk.Ctx, f func(tx sdk.Tx) (T, error)) error {
	return c.Tx(func(tx sdk.Tx) error {
		v, err := f(tx)
		if err != nil {
			return err
		}
		return c.JSON(200, v)
	})
}

// escribir abre una transacción que cambia datos.
func escribir(c *sdk.Ctx, f func(tx sdk.Tx) error) error {
	return c.Tx(func(tx sdk.Tx) error {
		if err := datos.FijarZona(tx, c.Empresa().Zona); err != nil {
			return err
		}
		return f(tx)
	})
}

// porID es responder para una ruta con {id}.
func porID[T any](c *sdk.Ctx, f func(tx sdk.Tx, id string) (T, error)) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, func(tx sdk.Tx) (T, error) { return f(tx, id) })
}

// cambiar ejecuta un cambio sobre {id} y lo audita. No responde contenido.
func cambiar(c *sdk.Ctx, accion string, f func(tx sdk.Tx, id string) error) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		if err := f(tx, id); err != nil {
			return err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

// guardar crea si la ruta no tiene {id}, o modifica si lo tiene.
func guardar[T any](c *sdk.Ctx, objeto string, f func(tx sdk.Tx, id string) (T, string, error)) error {
	id, estado, accion := "", 201, objeto+".creado"
	if c.Param("id") != "" {
		var err error
		if id, err = c.ParamID("id"); err != nil {
			return err
		}
		estado, accion = 200, objeto+".modificado"
	}
	return escribir(c, func(tx sdk.Tx) error {
		v, id, err := f(tx, id)
		if err != nil {
			return err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return err
		}
		return c.JSON(estado, v)
	})
}

func listar[T any](c *sdk.Ctx, f func(tx sdk.Tx, cur sdk.Cursor) ([]T, error), id func(T) string) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return responder(c, func(tx sdk.Tx) (p sdk.Pagina[T], err error) {
		vs, err := f(tx, cur)
		return sdk.NuevaPagina(vs, cur, id), err
	})
}

func contar(c *sdk.Ctx, f func(tx sdk.Tx) (int, error)) error {
	return responder(c, func(tx sdk.Tx) (map[string]int, error) {
		n, err := f(tx)
		return map[string]int{"total": n}, err
	})
}

// periodo lee ?desde= y ?hasta=, de hasta max días.
func periodo(c *sdk.Ctx, max int) (desde, hasta string, err error) {
	desde, hasta = c.Consulta("desde"), c.Consulta("hasta")
	if !dominio.EsFecha(desde) || !dominio.EsFecha(hasta) {
		return "", "", sdk.ErrSolicitud("Elige las dos fechas.")
	}
	a, _ := time.Parse(time.DateOnly, desde)
	b, _ := time.Parse(time.DateOnly, hasta)
	if b.Before(a) || b.Sub(a) > time.Duration(max)*24*time.Hour {
		return "", "", sdk.ErrSolicitud("Elige un periodo más corto, que empiece antes de terminar.")
	}
	return desde, hasta, nil
}

func base(c *sdk.Ctx) error {
	return responder(c, func(tx sdk.Tx) (dominio.Base, error) { return datos.Base(tx, c.Empresa().Zona) })
}

func inicio(c *sdk.Ctx) error {
	return responder(c, func(tx sdk.Tx) (dominio.Inicio, error) {
		return datos.Inicio(tx, c.Puede(cobrar), c.Puede(finanzas))
	})
}

func reporte(c *sdk.Ctx) error {
	desde, hasta, err := periodo(c, 366)
	if err != nil {
		return err
	}
	return responder(c, func(tx sdk.Tx) (dominio.Reporte, error) { return datos.Reporte(tx, desde, hasta) })
}

func balance(c *sdk.Ctx) error {
	anio, err := strconv.Atoi(c.Consulta("anio"))
	if err != nil || anio < 1900 || anio > 2200 {
		return sdk.ErrSolicitud("Elige un año.")
	}
	return responder(c, func(tx sdk.Tx) (dominio.Balance, error) { return datos.Balance(tx, anio) })
}

func guardarAjustes(c *sdk.Ctx) error {
	d, err := leer[dominio.Ajustes](c)
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		if err := datos.GuardarAjustes(tx, d); err != nil {
			return err
		}
		if err := tx.Auditar("ajustes.modificados", "ajustes", nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func guardarEspecialista(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosEspecialista](c)
	if err != nil {
		return err
	}
	return guardar(c, "especialista", func(tx sdk.Tx, id string) (dominio.Especialista, string, error) {
		p, err := datos.GuardarEspecialista(tx, id, d)
		return p, p.ID, err
	})
}

func guardarTratamiento(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosTratamiento](c)
	if err != nil {
		return err
	}
	return guardar(c, "tratamiento", func(tx sdk.Tx, id string) (dominio.Tratamiento, string, error) {
		t, err := datos.GuardarTratamiento(tx, id, d)
		return t, t.ID, err
	})
}

func agregarHabituales(c *sdk.Ctx) error {
	return escribir(c, func(tx sdk.Tx) error {
		n, err := datos.AgregarHabituales(tx)
		if err != nil {
			return err
		}
		if err := tx.Auditar("tratamientos.agregados", "tratamiento", map[string]any{"cantidad": n}); err != nil {
			return err
		}
		return c.Vacio()
	})
}
