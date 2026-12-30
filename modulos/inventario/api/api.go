// Package api conecta las rutas HTTP con el dominio y los datos.
package api

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

const (
	ver         = "inventario.ver"
	productos   = "inventario.productos"
	ajustarP    = "inventario.ajustar"
	vender      = "inventario.vender"
	comprar     = "inventario.comprar"
	anularP     = "inventario.anular"
	reportes    = "inventario.reportes"
	administrar = "inventario.administrar"
)

// Rutas declara la API del módulo.
func Rutas(r sdk.Router) {
	r.Get("/resumen", ver, resumen)
	r.Get("/reportes/ventas", reportes, reporteVentas)
	r.Get("/reportes/valor", reportes, valorPorCategoria)
	r.Get("/reportes/dinero", reportes, reporteDinero)

	r.Get("/caja", vender, miCaja)
	r.Post("/caja/abrir", vender, abrirCaja)
	r.Post("/caja/cerrar", vender, cerrarCaja)
	r.Post("/caja/movimiento", vender, moverCaja)
	r.Get("/caja/turnos", vender, turnos)
	r.Get("/caja/turnos/{id}", vender, turno)

	r.Get("/articulos", ver, listar)
	r.Post("/articulos", productos, crear)
	r.Get("/articulos/total", ver, contar)
	r.Get("/articulos/categorias", ver, categorias)
	r.Get("/articulos/buscar", ver, buscar)
	r.Get("/articulos/reponer", comprar, porReponer)
	r.Post("/articulos/importar", productos, importar)
	r.Post("/articulos/skus", productos, porSKU)
	r.Get("/articulos/{id}", ver, obtener)
	r.Put("/articulos/{id}", productos, actualizar)
	r.Delete("/articulos/{id}", productos, eliminar)
	r.Post("/articulos/{id}/imagen", productos, subirImagen)
	r.Delete("/articulos/{id}/imagen", productos, quitarImagen)
	r.Post("/articulos/{id}/ajuste", ajustarP, ajustar)
	r.Post("/articulos/{id}/traslado", ajustarP, trasladar)
	r.Get("/imagenes/{id}", ver, imagen)
	r.Get("/movimientos", ver, movimientos)

	r.Get("/almacenes", ver, almacenes)
	r.Post("/almacenes", administrar, guardarAlmacen)
	r.Put("/almacenes/{id}", administrar, guardarAlmacen)

	for _, o := range []struct{ tipo, ruta, permiso, contacto, contactos string }{
		{dominio.Venta, "/ventas", vender, "cliente", "/clientes"},
		{dominio.Compra, "/compras", comprar, "proveedor", "/proveedores"},
	} {
		h := ordenes{o.tipo, o.permiso}
		r.Get(o.ruta, o.permiso, h.listar)
		r.Post(o.ruta, o.permiso, h.crear)
		r.Get(o.ruta+"/total", o.permiso, h.contar)
		r.Get(o.ruta+"/{id}", o.permiso, h.obtener)
		r.Put(o.ruta+"/{id}", o.permiso, h.actualizar)
		r.Delete(o.ruta+"/{id}", o.permiso, h.eliminar)
		r.Post(o.ruta+"/{id}/confirmar", o.permiso, h.confirmar)
		r.Post(o.ruta+"/{id}/mover", o.permiso, h.mover)
		r.Post(o.ruta+"/{id}/cerrar", o.permiso, h.cerrar)
		r.Post(o.ruta+"/{id}/devolver", anularP, h.devolver)
		r.Post(o.ruta+"/{id}/anular", anularP, h.anular)
		r.Post(o.ruta+"/{id}/pagos", o.permiso, h.pagar)
		r.Post(o.ruta+"/{id}/pagos/{pago}/anular", anularP, h.anularPago)

		k := contactos{o.contacto}
		r.Get(o.contactos, o.permiso, k.listar)
		r.Post(o.contactos, o.permiso, k.crear)
		r.Get(o.contactos+"/total", o.permiso, k.contar)
		r.Get(o.contactos+"/{id}", o.permiso, k.obtener)
		r.Put(o.contactos+"/{id}", o.permiso, k.actualizar)
		r.Delete(o.contactos+"/{id}", o.permiso, k.eliminar)
		r.Post(o.contactos+"/{id}/pagos", o.permiso, k.abonar)
		r.Post(o.contactos+"/{id}/saldo", o.permiso, k.saldoAnterior)
	}
}

// leer decodifica el cuerpo y aplica las reglas del dominio.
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

// responder abre una transacción y envía lo que devuelve f.
func responder[T any](c *sdk.Ctx, estado int, f func(tx sdk.Tx) (T, error)) error {
	return c.Tx(func(tx sdk.Tx) error {
		v, err := f(tx)
		if err != nil {
			return err
		}
		return c.JSON(estado, v)
	})
}

type total struct {
	Total int `json:"total"`
}

func responderTotal(c *sdk.Ctx, f func(tx sdk.Tx) (int, error)) error {
	return responder(c, 200, func(tx sdk.Tx) (total, error) {
		n, err := f(tx)
		return total{n}, err
	})
}

// corto evita que una búsqueda enorme gaste el servidor.
func corto(s string) string {
	if r := []rune(s); len(r) > 100 {
		return string(r[:100])
	}
	return s
}
