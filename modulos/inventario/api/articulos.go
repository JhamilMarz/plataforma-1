package api

import (
	"fmt"
	"image/jpeg"
	"slices"
	"strings"
	"time"

	"plataforma/modulos/inventario/datos"
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

func filtro(c *sdk.Ctx) datos.Filtro {
	return datos.Filtro{Busca: corto(c.Consulta("q")), Categoria: c.Consulta("categoria"), Vista: c.Consulta("vista")}
}

func listar(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (sdk.Pagina[dominio.Articulo], error) {
		as, err := datos.Listar(tx, cur, filtro(c))
		for i := range as {
			ocultar(c, &as[i].Costo)
		}
		return sdk.NuevaPagina(as, cur, func(a dominio.Articulo) string { return a.ID }), err
	})
}

// ocultar quita un costo a quien no puede verlo.
func ocultar(c *sdk.Ctx, costo **string) {
	if !c.Puede(reportes) && !c.Puede(comprar) {
		*costo = nil
	}
}

func contar(c *sdk.Ctx) error {
	return responderTotal(c, func(tx sdk.Tx) (int, error) { return datos.Contar(tx, filtro(c)) })
}

func categorias(c *sdk.Ctx) error { return responder(c, 200, datos.Categorias) }

func buscar(c *sdk.Ctx) error {
	return responder(c, 200, func(tx sdk.Tx) ([]dominio.Encontrado, error) {
		es, err := datos.Buscar(tx, strings.TrimSpace(corto(c.Consulta("q"))))
		for i := range es {
			ocultar(c, &es[i].Costo)
		}
		return es, err
	})
}

func porReponer(c *sdk.Ctx) error { return responder(c, 200, datos.PorReponer) }

func obtener(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Ficha, error) { return ficha(c, tx, id) })
}

func ficha(c *sdk.Ctx, tx sdk.Tx, id string) (dominio.Ficha, error) {
	f, err := datos.Obtener(tx, id)
	ocultar(c, &f.Articulo.Costo)
	return f, err
}

func crear(c *sdk.Ctx) error {
	d, err := leer[dominio.DatosArticulo](c)
	if err != nil {
		return err
	}
	if !dominio.FechaDeOperacion(d.Fecha) {
		return sdk.ErrSolicitud("La fecha no es válida.")
	}
	return responder(c, 201, func(tx sdk.Tx) (dominio.Ficha, error) {
		guardar := datos.Crear
		if len(d.Variantes) > 0 {
			guardar = datos.CrearVariantes
		}
		id, err := guardar(tx, d, d.Fecha, c.Usuario().Nombre)
		if err != nil {
			return dominio.Ficha{}, err
		}
		if err := tx.Auditar("articulo.creado", id, nil); err != nil {
			return dominio.Ficha{}, err
		}
		return ficha(c, tx, id)
	})
}

func actualizar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.DatosArticulo](c)
	if err != nil {
		return err
	}
	costo := &d.Costo
	ocultar(c, &costo) // quien no ve el costo tampoco lo cambia
	return responder(c, 200, func(tx sdk.Tx) (dominio.Ficha, error) {
		if err := datos.Actualizar(tx, id, d, costo); err != nil {
			return dominio.Ficha{}, err
		}
		if err := tx.Auditar("articulo.modificado", id, nil); err != nil {
			return dominio.Ficha{}, err
		}
		return ficha(c, tx, id)
	})
}

func eliminar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		imagen, err := datos.Eliminar(tx, id)
		if err != nil {
			return err
		}
		if err := borrarImagen(c, imagen); err != nil {
			return err
		}
		if err := tx.Auditar("articulo.eliminado", id, nil); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func importar(c *sdk.Ctx) error {
	var d dominio.Importacion
	if err := c.Leer(&d); err != nil {
		return err
	}
	if len(d.Filas) == 0 || len(d.Filas) > dominio.MaximoFilas {
		return sdk.ErrSolicitud(fmt.Sprintf("Envía entre 1 y %d filas por vez.", dominio.MaximoFilas))
	}
	if !dominio.FechaDeOperacion(d.Fecha) {
		return sdk.ErrSolicitud("La fecha no es válida.")
	}
	if !c.Puede(reportes) && !c.Puede(comprar) {
		for i := range d.Filas {
			if d.Actualizar {
				d.Filas[i].Costo = nil
			}
		}
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.ResultadoImportacion, error) {
		r, err := datos.Importar(tx, d, c.Usuario().Nombre)
		if err == nil && r.Creados+r.Actualizados > 0 {
			err = tx.Auditar("articulos.importados", "", map[string]any{"creados": r.Creados, "actualizados": r.Actualizados})
		}
		return r, err
	})
}

func porSKU(c *sdk.Ctx) error {
	var skus []string
	if err := c.Leer(&skus); err != nil {
		return err
	}
	if len(skus) == 0 || len(skus) > dominio.MaximoFilas {
		return sdk.ErrSolicitud(fmt.Sprintf("Envía entre 1 y %d por vez.", dominio.MaximoFilas))
	}
	return responder(c, 200, func(tx sdk.Tx) ([]dominio.PorSKU, error) { return datos.PorSKU(tx, skus) })
}

// subirImagen recibe un JPEG que la pantalla ya achicó, así el servidor no gasta
// memoria en procesarlo.
func subirImagen(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	a, err := c.RecibirArchivo(dominio.MaximoImagen)
	if err != nil {
		return err
	}
	f, err := c.AbrirArchivo(a.ID)
	if err != nil {
		return err
	}
	defer f.Close()
	// DecodeConfig lee solo la cabecera.
	if m, err := jpeg.DecodeConfig(f); err != nil || m.Width > 2000 || m.Height > 2000 {
		return sdk.ErrSolicitud("Esta imagen no sirve o está dañada.")
	}
	return responder(c, 200, func(tx sdk.Tx) (map[string]string, error) {
		anterior, err := datos.CambiarImagen(tx, id, &a.ID, a.Tamano)
		if err != nil {
			return nil, err
		}
		return map[string]string{"imagen": a.ID}, borrarImagen(c, anterior)
	})
}

func quitarImagen(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.Tx(func(tx sdk.Tx) error {
		anterior, err := datos.CambiarImagen(tx, id, nil, 0)
		if err != nil {
			return err
		}
		if err := borrarImagen(c, anterior); err != nil {
			return err
		}
		return c.Vacio()
	})
}

func borrarImagen(c *sdk.Ctx, id *string) error {
	if id == nil {
		return nil
	}
	return c.BorrarArchivo(*id)
}

// imagen no consulta la base: el archivo ya está separado por empresa.
func imagen(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	return c.EnviarArchivo(id, sdk.Envio{Tipo: "image/jpeg", Recordar: 30 * 24 * time.Hour})
}

func ajustar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.Ajuste](c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Ficha, error) {
		if err := datos.Ajustar(tx, id, d, c.Usuario().Nombre); err != nil {
			return dominio.Ficha{}, err
		}
		if err := tx.Auditar("existencia.ajustada", id, map[string]any{"motivo": d.Motivo}); err != nil {
			return dominio.Ficha{}, err
		}
		return ficha(c, tx, id)
	})
}

func trasladar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")
	if err != nil {
		return err
	}
	d, err := leer[dominio.Traslado](c)
	if err != nil {
		return err
	}
	return responder(c, 200, func(tx sdk.Tx) (dominio.Ficha, error) {
		if err := datos.Trasladar(tx, id, d, c.Usuario().Nombre); err != nil {
			return dominio.Ficha{}, err
		}
		if err := tx.Auditar("existencia.trasladada", id, nil); err != nil {
			return dominio.Ficha{}, err
		}
		return ficha(c, tx, id)
	})
}

var tiposMovimiento = []string{"", "inicial", "compra", "venta", "ajuste", "traslado", "devolucion_compra", "devolucion_venta"}

func movimientos(c *sdk.Ctx) error {
	cur, err := c.Cursor()
	if err != nil {
		return err
	}
	articulo, err := idOpcional(c, "articulo")
	if err != nil {
		return err
	}
	tipo := c.Consulta("tipo")
	if !slices.Contains(tiposMovimiento, tipo) {
		return sdk.ErrSolicitud("Ese tipo de movimiento no existe.")
	}
	return responder(c, 200, func(tx sdk.Tx) (sdk.Pagina[dominio.Movimiento], error) {
		ms, err := datos.Movimientos(tx, cur, articulo, tipo)
		return sdk.NuevaPagina(ms, cur, func(m dominio.Movimiento) string { return m.ID }), err
	})
}

func idOpcional(c *sdk.Ctx, nombre string) (*string, error) {
	v := c.Consulta(nombre)
	if v == "" {
		return nil, nil
	}
	if !sdk.EsID(v) {
		return nil, sdk.ErrNoEncontrado()
	}
	return &v, nil
}

func almacenes(c *sdk.Ctx) error { return responder(c, 200, datos.Almacenes) }

func guardarAlmacen(c *sdk.Ctx) error {
	id, estado, accion := "", 201, "almacen.creado"
	if c.Param("id") != "" {
		var err error
		if id, err = c.ParamID("id"); err != nil {
			return err
		}
		estado, accion = 200, "almacen.modificado"
	}
	d, err := leer[dominio.DatosAlmacen](c)
	if err != nil {
		return err
	}
	return responder(c, estado, func(tx sdk.Tx) ([]dominio.Almacen, error) {
		id, err := datos.GuardarAlmacen(tx, id, d)
		if err != nil {
			return nil, err
		}
		if err := tx.Auditar(accion, id, nil); err != nil {
			return nil, err
		}
		return datos.Almacenes(tx)
	})
}
