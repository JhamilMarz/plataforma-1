package datos

import (
	"fmt"
	"time"

	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// Ejemplos crea datos ficticios para desarrollo y Demo: un almacén y una
// tienda, productos, compras, un mes de ventas y una caja.
func Ejemplos(tx sdk.Tx) error {
	const quien = "Ejemplo"
	hoy := time.Now().UTC()
	hace := func(dias int) string { return hoy.AddDate(0, 0, -dias).Format(time.DateOnly) }
	principal, err := asegurarPrincipal(tx)
	if err != nil {
		return err
	}
	tienda, err := GuardarAlmacen(tx, "", dominio.DatosAlmacen{Nombre: "Tienda Centro", Activo: true})
	if err != nil {
		return err
	}
	var ids []string
	for _, a := range []dominio.DatosArticulo{
		{SKU: "CAF-250", Nombre: "Café molido 250 g", Codigo: "7770000000011", Categoria: "Café y té", Precio: "38.50", Costo: "24", Minimo: "20", Existencia: "80"},
		{SKU: "TE-020", Nombre: "Té de coca, 20 bolsitas", Codigo: "7770000000028", Categoria: "Café y té", Unidad: "caja", Precio: "12", Costo: "6.80", Minimo: "30", Existencia: "120"},
		{SKU: "QUI-500", Nombre: "Quinua real 500 g", Codigo: "7770000000035", Categoria: "Granos", Precio: "24.90", Costo: "15.50", Minimo: "25", Existencia: "30"},
		{SKU: "ARR-GRA", Nombre: "Arroz a granel", Categoria: "Granos", Unidad: "kg", Precio: "9.50", Costo: "6.20", Minimo: "50", Existencia: "185.5"},
		{SKU: "MIE-1K", Nombre: "Miel de abeja 1 kg", Codigo: "7770000000042", Categoria: "Dulces", Precio: "65", Costo: "42", Minimo: "10", Existencia: "8"},
		{SKU: "CHO-080", Nombre: "Chocolate 70 % cacao 80 g", Codigo: "7770000000059", Categoria: "Dulces", Precio: "18", Costo: "10.25", Minimo: "40", Existencia: "150"},
		{SKU: "TAZ-CER", Nombre: "Taza de cerámica", Categoria: "Hogar", Precio: "35", Costo: "17", Existencia: "24"},
		{SKU: "FIL-100", Nombre: "Filtros de papel, 100 unidades", Categoria: "Hogar", Unidad: "paquete", Precio: "22", Costo: "11", Minimo: "15"},
	} {
		a.Activo = true
		a, _ = a.Normalizar()
		id, err := Crear(tx, a, hace(35), quien)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	// Seis variantes, para mostrar tallas y colores.
	polera := dominio.DatosArticulo{SKU: "POL", Nombre: "Polera de algodón", Categoria: "Ropa", Precio: "75", Costo: "38", Activo: true}
	for i, v := range []string{"S / Blanco", "M / Blanco", "L / Blanco", "S / Negro", "M / Negro", "L / Negro"} {
		polera.Variantes = append(polera.Variantes, dominio.DatosVariante{Nombre: v, Existencia: fmt.Sprint(4 + i*3%7)})
	}
	polera, _ = polera.Normalizar()
	if _, err := CrearVariantes(tx, polera, hace(35), quien); err != nil {
		return err
	}
	var clientes []string
	for _, n := range []string{"Cafetería La Esquina", "Ana Rojas", "Hotel Mirador"} {
		k, err := CrearContacto(tx, "cliente", dominio.DatosContacto{Nombre: n})
		if err != nil {
			return err
		}
		clientes = append(clientes, k.ID)
	}
	proveedor, err := CrearContacto(tx, "proveedor", dominio.DatosContacto{Nombre: "Distribuidora del Valle", Documento: "1020304050", Correo: "pedidos@ejemplo.test"})
	if err != nil {
		return err
	}
	n := 0
	orden := func(tipo, contacto, accion string, dias int, descuento, medio string, lineas ...dominio.DatosLinea) (string, error) {
		n++
		var pagos []dominio.Cobro // sin medio es a crédito
		if medio != "" {
			pagos = []dominio.Cobro{{Medio: medio}}
		}
		id, _, err := CrearOrden(tx, tipo, dominio.DatosOrden{Clave: fmt.Sprintf("00000000-0000-7000-8000-%012d", n), ContactoID: contacto,
			Fecha: hace(dias), Accion: accion, Descuento: descuento, Lineas: lineas, Pagos: pagos}, quien)
		return id, err
	}
	linea := func(i int, cantidad, precio string) dominio.DatosLinea {
		return dominio.DatosLinea{ArticuloID: ids[i], Cantidad: cantidad, Precio: precio}
	}
	if _, err := orden(dominio.Compra, proveedor.ID, dominio.AlCompletar, 30, "0", "transferencia", linea(0, "60", "25.50"), linea(5, "100", "10.80")); err != nil {
		return err
	}
	// Un mes de ventas, con más movimiento algunos días.
	for d := 28; d >= 0; d-- {
		if d == 0 { // la caja de hoy
			if _, err := AbrirCaja(tx, dominio.AbrirCaja{Inicial: "200"}, quien); err != nil {
				return err
			}
		}
		if _, err := orden(dominio.Venta, clientes[d%3], dominio.AlCompletar, d, "0", []string{"efectivo", "qr", "efectivo", "", "tarjeta", "qr"}[d%6],
			linea(0, fmt.Sprint(1+d*7%4), "38.50"), linea(5, fmt.Sprint(1+d*5%6), "18"), linea(3, fmt.Sprintf("%d.5", 1+d%4), "9.50")); err != nil {
			return err
		}
	}
	turno, err := MoverCaja(tx, dominio.DatosMovimientoCaja{Clave: "00000000-0000-7000-8000-00000000ca1a", Sale: true, Importe: "25", Motivo: "Transporte", Fecha: hace(0)}, quien)
	if err != nil {
		return err
	}
	f, err := Turno(tx, turno, true)
	if err != nil {
		return err
	}
	if _, err := CerrarCaja(tx, dominio.CerrarCaja{Contado: *f.Turno.Esperado}); err != nil {
		return err
	}
	if _, err := orden(dominio.Venta, clientes[2], dominio.AlConfirmar, 0, "20", "", linea(0, "12", "38.50"), linea(1, "10", "12"), linea(6, "6", "35")); err != nil {
		return err
	}
	if _, err := orden(dominio.Venta, clientes[0], dominio.AlBorrador, 0, "0", "", linea(1, "24", "11"), linea(5, "20", "17")); err != nil {
		return err
	}
	if _, err := orden(dominio.Compra, proveedor.ID, dominio.AlConfirmar, 1, "0", "", linea(7, "40", "10.50"), linea(4, "20", "41")); err != nil {
		return err
	}
	return Trasladar(tx, ids[1], dominio.Traslado{Desde: principal, Hacia: tienda, Cantidad: "20", Esperada: "120", Fecha: hace(10)}, quien)
}
