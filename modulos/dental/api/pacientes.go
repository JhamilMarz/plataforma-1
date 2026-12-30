package api

import (
	"io"
	"slices"
	"strconv"
	"strings"

	"plataforma/modulos/dental/datos"
	"plataforma/modulos/dental/dominio"
	"plataforma/modulos/dental/muestras"
	"plataforma/sdk"
)

func listarCitas(c *sdk.Ctx) error {
	desde, hasta, err := periodo(c, 45)
	if err != nil {
		return err
	}
	return responder(c, func(tx sdk.Tx) ([]dominio.Cita, error) { return datos.ListarCitas(tx, desde, hasta) })
}

func obtenerCita(c *sdk.Ctx) error { return porID(c, datos.Cita) }

func guardarCita(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosCita](c)
	if err != nil {
		return err
	}
	if err := ids(map[string]string{"paciente_id": d.PacienteID, "especialista_id": d.EspecialistaID}); err != nil {
		return err
	}
	return guardar(c, "cita", func(tx sdk.Tx, id string) (dominio.Cita, string, error) {
		x, err := datos.GuardarCita(tx, id, d)
		return x, x.ID, err
	})
}

// ids comprueba los que llegan en el cuerpo.
func ids(campos map[string]string) error {
	errs := map[string]string{}
	for campo, v := range campos {
		if !sdk.EsID(v) {
			errs[campo] = "Elige una opción de la lista."
		}
	}
	if len(errs) > 0 {
		return sdk.ErrDatos(errs)
	}
	return nil
}

func cambiarCita(c *sdk.Ctx) error {
	d, err := leer[dominio.Estado](c)
	if err != nil {
		return err
	}
	return guardar(c, "cita", func(tx sdk.Tx, id string) (dominio.Cita, string, error) {
		x, err := datos.CambiarCita(tx, id, d.Estado, d.Motivo)
		return x, x.ID, err
	})
}

func listarPacientes(c *sdk.Ctx) error {
	return listar(c, func(tx sdk.Tx, cur sdk.Cursor) ([]dominio.Paciente, error) {
		return datos.ListarPacientes(tx, cur, strings.TrimSpace(c.Consulta("q")), c.Consulta("filtro"))
	}, func(p dominio.Paciente) string { return p.ID })
}

func contarPacientes(c *sdk.Ctx) error {
	return contar(c, func(tx sdk.Tx) (int, error) {
		return datos.ContarPacientes(tx, strings.TrimSpace(c.Consulta("q")), c.Consulta("filtro"))
	})
}

func obtenerPaciente(c *sdk.Ctx) error { return porID(c, datos.Paciente) }

func guardarPaciente(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosPaciente](c)
	if err != nil {
		return err
	}
	return guardar(c, "paciente", func(tx sdk.Tx, id string) (dominio.Paciente, string, error) {
		p, err := datos.GuardarPaciente(tx, id, d)
		return p, p.ID, err
	})
}

func cambiarControl(c *sdk.Ctx) error {
	var d dominio.Fecha
	if err := c.Leer(&d); err != nil {
		return err
	}
	if d.Fecha != "" && !dominio.EsFecha(d.Fecha) {
		return sdk.ErrDatos(map[string]string{"fecha": "Elige una fecha válida."})
	}
	return cambiar(c, "paciente.modificado", func(tx sdk.Tx, id string) error { return datos.CambiarControl(tx, id, d.Fecha) })
}

func citasDe(c *sdk.Ctx) error {
	return porID(c, func(tx sdk.Tx, id string) ([]dominio.Cita, error) {
		if _, err := datos.Paciente(tx, id); err != nil {
			return nil, err
		}
		return datos.CitasDe(tx, id)
	})
}

func cuenta(c *sdk.Ctx) error { return porID(c, datos.Cuenta) }

func verClinica(c *sdk.Ctx) error { return porID(c, datos.Clinica) }

func guardarAntecedentes(c *sdk.Ctx) error {
	d, err := leer[dominio.Antecedentes](c)
	if err != nil {
		return err
	}
	return cambiar(c, "antecedentes.modificados", func(tx sdk.Tx, id string) error { return datos.GuardarAntecedentes(tx, id, d) })
}

func marcar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.DatosHallazgo](c)
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		h, err := datos.Marcar(tx, id, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("odontograma.marcado", h.ID, nil); err != nil {
			return err
		}
		return c.JSON(201, h)
	})
}

func desmarcar(c *sdk.Ctx) error { return cambiar(c, "odontograma.desmarcado", datos.Desmarcar) }

func registrarAtencion(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.DatosAtencion](c)
	if err != nil {
		return err
	}
	if err := ids(map[string]string{"especialista_id": d.EspecialistaID}); err != nil {
		return err
	}
	for _, h := range slices.Concat(d.Hechas, d.Avances) {
		if !sdk.EsID(h) {
			return sdk.ErrSolicitud("Un tratamiento marcado no es válido.")
		}
	}
	if d.CitaID != "" && !sdk.EsID(d.CitaID) {
		return sdk.ErrNoEncontrado()
	}
	return escribir(c, func(tx sdk.Tx) error {
		e, err := datos.Atender(tx, id, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("atencion.registrada", e, map[string]any{"tratamientos": len(d.Hechas) + len(d.Avances) + len(d.Adicionales)}); err != nil {
			return err
		}
		return c.JSON(201, map[string]string{"id": e})
	})
}

func anularEvolucion(c *sdk.Ctx) error {
	d, err := leer[dominio.Motivo](c)
	if err != nil {
		return err
	}
	return cambiar(c, "atencion.anulada", func(tx sdk.Tx, id string) error { return datos.AnularEvolucion(tx, id, d.Motivo) })
}

func listarArchivos(c *sdk.Ctx) error { return porID(c, datos.ListarArchivos) }

func subirArchivo(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d := dominio.DatosArchivo{Nombre: c.Consulta("nombre"), Clase: c.Consulta("clase")}
	if v := c.Consulta("pieza"); v != "" {
		n, _ := strconv.Atoi(v) // lo que no es un número queda en 0, que no es una pieza
		d.Pieza = &n
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return sdk.ErrDatos(errs)
	}
	a, err := c.RecibirArchivo(dominio.MaximoArchivo)
	if err != nil {
		return err
	}
	tipo, err := tipoDe(c, a.ID)
	if err != nil {
		return err
	}
	return escribir(c, func(tx sdk.Tx) error {
		r, err := datos.AgregarArchivo(tx, id, a, tipo, d, false)
		if err != nil {
			return err
		}
		if err := tx.Auditar("archivo.subido", a.ID, nil); err != nil {
			return err
		}
		return c.JSON(201, r)
	})
}

func tipoDe(c *sdk.Ctx, id string) (string, error) {
	f, err := c.AbrirArchivo(id)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 16))
	if err != nil {
		return "", err
	}
	tipo := dominio.TipoDeArchivo(b)
	if tipo == "" {
		return "", sdk.ErrSolicitud("Ese archivo no sirve. Usa una imagen JPG o PNG, o un PDF.")
	}
	return tipo, nil
}

func enviarArchivo(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	var a datos.ArchivoGuardado
	if err := c.Tx(func(tx sdk.Tx) (err error) {
		a, err = datos.Archivo(tx, id)
		return err
	}); err != nil {
		return err
	}
	if a.Ejemplo {
		return c.EnviarContenido(muestras.Imagen(), sdk.Envio{Tipo: a.Tipo})
	}
	return c.EnviarArchivo(id, sdk.Envio{Tipo: a.Tipo})
}

func eliminarArchivo(c *sdk.Ctx) error {
	return cambiar(c, "archivo.eliminado", func(tx sdk.Tx, id string) error {
		if err := datos.EliminarArchivo(tx, id); err != nil {
			return err
		}
		return c.BorrarArchivo(id)
	})
}
