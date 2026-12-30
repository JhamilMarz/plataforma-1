package inventario

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"slices"
	"sync"
	"testing"
	"time"

	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

// prueba reúne lo que se repite: crear, pedir y comparar.
type prueba struct {
	t *testing.T
	e *conformidad.Entorno
	c conformidad.Cliente
	n int
}

func preparar(t *testing.T) *prueba {
	e := conformidad.Preparar(t, Nuevo())
	return &prueba{t: t, e: e, c: e.ClienteTotal(conformidad.EmpresaA)}
}

func l(articulo, cantidad, precio string) linea {
	return linea{ArticuloID: articulo, Cantidad: cantidad, Precio: precio}
}

func hoy() string { return time.Now().UTC().Format(time.DateOnly) }

type (
	ficha = dominio.Ficha
	orden = dominio.Orden
	linea = dominio.DatosLinea
	fallo struct {
		Error struct {
			Codigo, Mensaje string
			Campos          map[string]string
		}
	}
)

func (p *prueba) articulo(nombre, existencia, costo string) string {
	p.t.Helper()
	return conformidad.JSON[ficha](p.c.Pedir("POST", "/articulos", dominio.DatosArticulo{Nombre: nombre, Precio: "10", Costo: costo,
		Existencia: existencia, Activo: true, Fecha: hoy()}).Exigir(201)).Articulo.ID
}

func (p *prueba) ficha(id string) ficha {
	p.t.Helper()
	return conformidad.JSON[ficha](p.c.Pedir("GET", "/articulos/"+id, nil).Exigir(200))
}

func (p *prueba) hay(id, existencia, costo string) {
	p.t.Helper()
	if a := p.ficha(id).Articulo; a.Existencia != existencia || *a.Costo != costo {
		p.t.Errorf("%s: hay %s a %s, se esperaba %s a %s", a.Nombre, a.Existencia, *a.Costo, existencia, costo)
	}
}

func (p *prueba) datos(accion string, ls ...linea) dominio.DatosOrden {
	d := dominio.DatosOrden{Clave: p.clave(), Fecha: hoy(), Accion: accion, Lineas: ls}
	if accion != "borrador" {
		d.Pagos = []dominio.Cobro{{Medio: "efectivo"}} // todo
	}
	return d
}

func (p *prueba) clave() string {
	p.n++
	return fmt.Sprintf("00000000-0000-7000-8000-%012d", p.n)
}

func (p *prueba) orden(ruta string, d dominio.DatosOrden) orden {
	p.t.Helper()
	return conformidad.JSON[orden](p.c.Pedir("POST", ruta, d).Exigir(201))
}

func (p *prueba) paso(o orden, ruta, accion string, estado int, ls ...dominio.PasoLinea) orden {
	p.t.Helper()
	return conformidad.JSON[orden](p.c.Pedir("POST", ruta+"/"+o.ID+"/"+accion, dominio.Paso{Version: o.Version, Fecha: hoy(), Reembolso: "efectivo", Lineas: ls}).Exigir(estado))
}

func TestVentaYCompraMuevenExistenciasYCosto(t *testing.T) {
	p := preparar(t)
	a := p.articulo("Café", "10", "2")
	p.hay(a, "10", "2")

	// 10 a 2 y 30 a 4 dan un promedio de 3,50.
	p.orden("/compras", p.datos("completar", l(a, "30", "4")))
	p.hay(a, "40", "3.5")

	v := p.orden("/ventas", p.datos("confirmar", l(a, "15", "10")))
	if f := p.ficha(a); f.Articulo.Existencia != "40" || f.PorSalir != "15" || f.Disponible != "25" {
		t.Errorf("confirmar aparta pero no saca: %+v", f)
	}
	v = p.paso(v, "/ventas", "mover", 200, dominio.PasoLinea{LineaID: v.Lineas[0].ID, Cantidad: "5"})
	if v.Estado != "parcial" || v.Lineas[0].Hecho != "5" {
		t.Errorf("entrega parcial: %+v", v)
	}
	v = p.paso(v, "/ventas", "mover", 200)
	if v.Estado != "completa" {
		t.Errorf("entrega completa: %+v", v)
	}
	p.hay(a, "25", "3.5")
	p.paso(v, "/ventas", "mover", 409)

	r := conformidad.JSON[dominio.ReporteVentas](p.c.Pedir("GET", "/reportes/ventas?desde="+hoy()+"&hasta="+hoy(), nil).Exigir(200))
	if r.Ventas != "150.00" || r.Costo != "52.50" || r.Ganancia != "97.50" {
		t.Errorf("reporte: %+v", r)
	}
}

func TestNoSeVendeLoQueNoHay(t *testing.T) {
	p := preparar(t)
	a, b := p.articulo("Café", "3", "1"), p.articulo("Té", "10", "1")
	f := conformidad.JSON[fallo](p.c.Pedir("POST", "/ventas", p.datos("completar", l(b, "1", "1"), l(a, "3.001", "1"))).Exigir(409))
	if want := "No alcanza lo que hay. De «Café» quedan 3 u en Principal."; f.Error.Mensaje != want {
		t.Errorf("mensaje: %q", f.Error.Mensaje)
	}
	p.hay(b, "10", "1") // no quedó nada a medias
	if n := conformidad.JSON[map[string]int](p.c.Pedir("GET", "/ventas/total", nil))["total"]; n != 0 {
		t.Errorf("quedaron %d ventas", n)
	}
	// Sin existencias se puede confirmar y entregar después.
	p.orden("/ventas", p.datos("confirmar", l(a, "5", "1")))
}

func TestVentasALaVezNoDejanNegativos(t *testing.T) {
	p := preparar(t)
	a, b := p.articulo("Café", "10", "1"), p.articulo("Té", "10", "1")
	var wg sync.WaitGroup
	estados := make([]int, 20)
	for i := range estados {
		ls := []linea{l(a, "1", "1"), l(b, "1", "1")}
		if i%2 == 0 {
			slices.Reverse(ls) // en otro orden, para provocar un bloqueo mutuo
		}
		d := p.datos("completar", ls...)
		wg.Go(func() { estados[i] = p.c.Pedir("POST", "/ventas", d).Estado })
	}
	wg.Wait()
	bien := 0
	for _, e := range estados {
		if e == 201 {
			bien++
		} else if e != 409 {
			t.Errorf("estado inesperado: %d", e)
		}
	}
	if bien != 10 {
		t.Errorf("se vendieron %d, y había 10", bien)
	}
	p.hay(a, "0", "1")
	p.hay(b, "0", "1")
}

func TestEnvioRepetidoNoDuplica(t *testing.T) {
	p := preparar(t)
	a := p.articulo("Café", "10", "1")
	d := p.datos("completar", l(a, "4", "1"))
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { p.c.Pedir("POST", "/ventas", d) })
	}
	wg.Wait()
	p.hay(a, "6", "1")
	o := p.orden("/ventas", p.datos("confirmar", l(a, "2", "1")))
	if o.Numero != 2 {
		t.Errorf("la numeración quedó con huecos: %d", o.Numero)
	}
	// Repetir una entrega parcial tampoco: la versión ya cambió.
	uno := dominio.PasoLinea{LineaID: o.Lineas[0].ID, Cantidad: "1"}
	p.paso(o, "/ventas", "mover", 200, uno)
	p.paso(o, "/ventas", "mover", 409, uno)
	p.hay(a, "5", "1")
}

func TestDescuentoDevolucionYAnulacion(t *testing.T) {
	p := preparar(t)
	a, b, c := p.articulo("A", "10", "1"), p.articulo("B", "10", "1"), p.articulo("C", "10", "1")
	d := p.datos("completar", l(a, "1", "3.33"), l(b, "1", "3.33"), l(c, "1", "3.34"))
	d.Descuento = "1"
	v := p.orden("/ventas", d)
	if v.Subtotal != "10.00" || v.Total != "9.00" {
		t.Errorf("totales: %s y %s", v.Subtotal, v.Total)
	}
	vendido := func(want string) {
		t.Helper()
		r := conformidad.JSON[dominio.ReporteVentas](p.c.Pedir("GET", "/reportes/ventas?desde="+hoy()+"&hasta="+hoy(), nil).Exigir(200))
		if r.Ventas != want {
			t.Errorf("vendido %s, se esperaba %s", r.Ventas, want)
		}
	}
	vendido("9.00") // el descuento repartido suma exacto

	// Una compra a otro costo no cambia lo que costó lo vendido.
	p.orden("/compras", p.datos("completar", l(a, "9", "3")))
	p.hay(a, "18", "2")
	v = p.paso(v, "/ventas", "devolver", 200, dominio.PasoLinea{LineaID: v.Lineas[0].ID, Cantidad: "1"})
	p.hay(a, "19", "1.9474")
	p.paso(v, "/ventas", "devolver", 409, dominio.PasoLinea{LineaID: v.Lineas[0].ID, Cantidad: "1"})
	v = p.paso(v, "/ventas", "anular", 200)
	if v.Estado != "anulada" {
		t.Errorf("estado: %s", v.Estado)
	}
	p.hay(b, "10", "1")
	vendido("0.00")
	p.paso(v, "/ventas", "anular", 409)

	d.Clave, d.Descuento = p.datos("confirmar").Clave, "10.01"
	p.c.Pedir("POST", "/ventas", d).Exigir(422)
}

func TestAnularCompraYaVendida(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "0", "0")
	k := p.orden("/compras", p.datos("completar", l(a, "10", "5")))
	p.orden("/ventas", p.datos("completar", l(a, "4", "8")))
	p.paso(k, "/compras", "anular", 409)
	p.hay(a, "6", "5")
	k = p.paso(k, "/compras", "devolver", 200, dominio.PasoLinea{LineaID: k.Lineas[0].ID, Cantidad: "6"})
	p.hay(a, "0", "5")
}

func TestCerrarLoPendiente(t *testing.T) {
	p := preparar(t)
	a, b := p.articulo("A", "0", "0"), p.articulo("B", "0", "0")
	d := p.datos("confirmar", l(a, "10", "5"), l(b, "10", "5"))
	d.Descuento = "10"
	k := p.orden("/compras", d)
	p.paso(k, "/compras", "cerrar", 409)
	k = p.paso(k, "/compras", "mover", 200, dominio.PasoLinea{LineaID: k.Lineas[0].ID, Cantidad: "8"})
	k = p.paso(k, "/compras", "cerrar", 200)
	if k.Estado != "completa" || k.Subtotal != "40.00" || k.Total != "36.00" {
		t.Errorf("cerrada: %+v", k)
	}
	if f := p.ficha(a); f.PorLlegar != "0" {
		t.Errorf("sigue por llegar: %s", f.PorLlegar)
	}
}

func TestModificarOrden(t *testing.T) {
	p := preparar(t)
	a, b := p.articulo("A", "10", "1"), p.articulo("B", "10", "1")
	v := p.orden("/ventas", p.datos("borrador", l(a, "1", "5")))
	d := p.datos("confirmar", l(b, "2", "5"))
	d.Version = v.Version
	v = conformidad.JSON[orden](p.c.Pedir("PUT", "/ventas/"+v.ID, d).Exigir(200))
	if v.Estado != "confirmada" || len(v.Lineas) != 1 || v.Lineas[0].ArticuloID != b || v.Total != "10.00" {
		t.Errorf("modificada: %+v", v)
	}
	p.c.Pedir("PUT", "/ventas/"+v.ID, d).Exigir(409) // versión vieja
	p.c.Pedir("DELETE", "/ventas/"+v.ID, nil).Exigir(409)
	v = p.paso(v, "/ventas", "mover", 200)
	d.Version = v.Version
	p.c.Pedir("PUT", "/ventas/"+v.ID, d).Exigir(409)
	// Una venta no se abre como compra.
	p.c.Pedir("GET", "/compras/"+v.ID, nil).Exigir(404)
	p.paso(v, "/compras", "anular", 404)

	borrador := p.orden("/ventas", p.datos("borrador", l(a, "1", "5")))
	p.c.Pedir("DELETE", "/ventas/"+borrador.ID, nil).Exigir(204)
}

func TestAjusteYTraslado(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "10", "2")
	ws := conformidad.JSON[[]dominio.Almacen](p.c.Pedir("POST", "/almacenes", dominio.DatosAlmacen{Nombre: "Tienda", Activo: true}).Exigir(201))
	principal, tienda := ws[0].ID, ws[1].ID

	tr := dominio.Traslado{Desde: principal, Hacia: tienda, Cantidad: "4", Esperada: "10", Fecha: hoy()}
	p.c.Pedir("POST", "/articulos/"+a+"/traslado", tr).Exigir(200)
	p.c.Pedir("POST", "/articulos/"+a+"/traslado", tr).Exigir(409) // repetido
	p.hay(a, "10", "2")
	aj := dominio.Ajuste{AlmacenID: tienda, Cantidad: "3", Esperada: "4", Motivo: "perdido", Fecha: hoy()}
	p.c.Pedir("POST", "/articulos/"+a+"/ajuste", aj).Exigir(200)
	p.c.Pedir("POST", "/articulos/"+a+"/ajuste", aj).Exigir(409)
	p.hay(a, "9", "2")

	// Con productos no se desactiva, y el principal nunca.
	p.c.Pedir("PUT", "/almacenes/"+tienda, dominio.DatosAlmacen{Nombre: "Tienda"}).Exigir(409)
	p.c.Pedir("PUT", "/almacenes/"+principal, dominio.DatosAlmacen{Nombre: "Principal", Activo: true}).Exigir(409)
	p.c.Pedir("PUT", "/almacenes/"+tienda, dominio.DatosAlmacen{Nombre: "Tienda", Principal: true, Activo: true}).Exigir(200)
	p.c.Pedir("POST", "/almacenes", dominio.DatosAlmacen{Nombre: "TIENDA", Activo: true}).Exigir(422)

	ms := conformidad.JSON[sdk.Pagina[dominio.Movimiento]](p.c.Pedir("GET", "/movimientos?articulo="+a, nil).Exigir(200)).Items
	var got []string
	for _, m := range ms {
		got = append(got, m.Tipo+m.Cantidad+"="+m.Saldo)
	}
	if want := []string{"ajuste-1=3", "traslado4=4", "traslado-4=6", "inicial10=10"}; !slices.Equal(got, want) {
		t.Errorf("movimientos: %v", got)
	}
}

func TestProductos(t *testing.T) {
	p := preparar(t)
	a, b := p.ficha(p.articulo("Café Ñandú", "0", "0")).Articulo, p.ficha(p.articulo("Té", "1", "0")).Articulo
	if a.SKU != "P-00001" || b.SKU != "P-00002" {
		t.Errorf("SKU automáticos: %s y %s", a.SKU, b.SKU)
	}
	nuevo := func(estado int, d dominio.DatosArticulo) conformidad.Respuesta {
		t.Helper()
		d.Activo, d.Fecha = true, hoy()
		return p.c.Pedir("POST", "/articulos", d).Exigir(estado)
	}
	nuevo(201, dominio.DatosArticulo{Nombre: "Ocupa", SKU: "p-00003", Codigo: "777"})
	if s := conformidad.JSON[ficha](nuevo(201, dominio.DatosArticulo{Nombre: "Salta"})).Articulo.SKU; s != "P-00004" {
		t.Errorf("no saltó el SKU ocupado: %s", s)
	}
	nuevo(422, dominio.DatosArticulo{Nombre: "Otro", Codigo: "777"})
	nuevo(422, dominio.DatosArticulo{Nombre: "Otro", SKU: "P-00001"})
	nuevo(422, dominio.DatosArticulo{Nombre: " "})
	nuevo(422, dominio.DatosArticulo{Nombre: "X", Precio: "1,5"})

	for q, n := range map[string]int{"cafe": 1, "NANDU+caf%C3%A9": 1, "777": 1, "%25": 0, "_": 0, "p-0000": 4} {
		if got := conformidad.JSON[map[string]int](p.c.Pedir("GET", "/articulos/total?q="+q, nil).Exigir(200))["total"]; got != n {
			t.Errorf("búsqueda %q: %d, se esperaba %d", q, got, n)
		}
	}
	if es := conformidad.JSON[[]dominio.Encontrado](p.c.Pedir("GET", "/articulos/buscar?q=777", nil).Exigir(200)); len(es) != 1 || es[0].Nombre != "Ocupa" {
		t.Errorf("código de barras: %+v", es)
	}
	// El que nunca se usó se elimina; el que ya se vendió, no.
	p.orden("/ventas", p.datos("completar", l(b.ID, "1", "1")))
	p.c.Pedir("DELETE", "/articulos/"+a.ID, nil).Exigir(204)
	p.c.Pedir("DELETE", "/articulos/"+b.ID, nil).Exigir(409)
}

func TestReponer(t *testing.T) {
	p := preparar(t)
	a := conformidad.JSON[ficha](p.c.Pedir("POST", "/articulos", dominio.DatosArticulo{Nombre: "A", Minimo: "10", Existencia: "4", Activo: true, Fecha: hoy()}).Exigir(201)).Articulo.ID
	p.articulo("Sin mínimo", "0", "0")
	p.orden("/ventas", p.datos("confirmar", l(a, "2", "1")))
	p.orden("/compras", p.datos("confirmar", l(a, "5", "1")))
	ss := conformidad.JSON[[]dominio.Sugerencia](p.c.Pedir("GET", "/articulos/reponer", nil).Exigir(200))
	// Doble del mínimo (20) menos disponible (2) menos por llegar (5).
	if len(ss) != 1 || ss[0].Comprar != "13" {
		t.Errorf("sugerencias: %+v", ss)
	}
}

func TestVendedorNoVeCostosNiAnula(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "10", "2")
	v := p.orden("/ventas", p.datos("completar", l(a, "1", "5")))
	c := p.e.Cliente(conformidad.EmpresaA, "inventario.ver", "inventario.vender")
	if f := conformidad.JSON[ficha](c.Pedir("GET", "/articulos/"+a, nil).Exigir(200)); f.Articulo.Costo != nil {
		t.Error("el vendedor ve el costo en la ficha")
	}
	if es := conformidad.JSON[[]dominio.Encontrado](c.Pedir("GET", "/articulos/buscar", nil).Exigir(200)); es[0].Costo != nil {
		t.Error("el vendedor ve el costo al buscar")
	}
	if r := conformidad.JSON[dominio.Resumen](c.Pedir("GET", "/resumen?hoy="+hoy(), nil).Exigir(200)); r.Dinero != nil || len(r.Dias) > 0 || r.PorEntregar == nil || r.PorRecibir != nil {
		t.Errorf("resumen del vendedor: %+v", r)
	}
	c.Pedir("POST", "/ventas/"+v.ID+"/anular", dominio.Paso{Version: v.Version, Fecha: hoy()}).Exigir(403)
	// Quien anula también necesita el permiso de vender.
	soloAnula := p.e.Cliente(conformidad.EmpresaA, "inventario.anular")
	soloAnula.Pedir("POST", "/ventas/"+v.ID+"/anular", dominio.Paso{Version: v.Version, Fecha: hoy()}).Exigir(403)
	// Modificar un producto sin ver el costo no lo borra.
	p.e.Cliente(conformidad.EmpresaA, "inventario.ver", "inventario.productos").
		Pedir("PUT", "/articulos/"+a, dominio.DatosArticulo{Nombre: "A2", Precio: "1", Activo: true}).Exigir(200)
	p.hay(a, "9", "2")
}

func texto(s string) *string { return &s }

func TestImportar(t *testing.T) {
	p := preparar(t)
	importar := func(actualizar bool, fs ...dominio.FilaImportada) dominio.ResultadoImportacion {
		t.Helper()
		return conformidad.JSON[dominio.ResultadoImportacion](p.c.Pedir("POST", "/articulos/importar",
			dominio.Importacion{Filas: fs, Actualizar: actualizar, Fecha: hoy()}).Exigir(200))
	}
	filas := []dominio.FilaImportada{
		{SKU: texto("a-1"), Nombre: texto("Uno"), Precio: texto("5"), Costo: texto("2"), Existencia: texto("7")},
		{Nombre: texto("Sin código"), Existencia: texto("1")},
		{Codigo: texto("888"), Nombre: texto("Con barras")},
		{SKU: texto("A-1"), Nombre: texto("Repetido")},
		{SKU: texto("B"), Nombre: texto("Mal precio"), Precio: texto("abc")},
		{SKU: texto("C")},
	}
	r := importar(false, filas...)
	if r.Creados != 3 || len(r.Errores) != 3 || r.Errores[0].Fila != 3 || r.Errores[2].Mensaje != "Escribe el nombre del producto." {
		t.Fatalf("primera vez: %+v", r)
	}
	// Repetir el mismo archivo no duplica nada, tampoco lo que no trae SKU.
	if r = importar(false, filas[:3]...); r.Creados != 0 || r.Omitidos != 3 {
		t.Errorf("repetida: %+v", r)
	}
	// Actualizar toca solo lo que viene, y nunca las existencias.
	r = importar(true, dominio.FilaImportada{SKU: texto("A-1"), Precio: texto("6"), Existencia: texto("99")},
		dominio.FilaImportada{SKU: texto("NUEVO"), Nombre: texto("X"), Codigo: texto("888")})
	if r.Actualizados != 1 || len(r.Errores) != 1 {
		t.Errorf("actualizar: %+v", r)
	}
	as := conformidad.JSON[sdk.Pagina[dominio.Articulo]](p.c.Pedir("GET", "/articulos?q=a-1", nil).Exigir(200)).Items
	if len(as) != 1 || as[0].Nombre != "Uno" || as[0].Precio != "6.00" || as[0].Existencia != "7" || *as[0].Costo != "2" {
		t.Errorf("después de actualizar: %+v", as)
	}
}

func TestImagenes(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "0", "0")
	foto := func(lado int) []byte {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, lado, lado)), nil); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	ruta := "/articulos/" + a + "/imagen"
	p.c.Pedir("POST", ruta, []byte("no es una imagen")).Exigir(400)
	p.c.Pedir("POST", ruta, make([]byte, dominio.MaximoImagen+1)).Exigir(413)
	p.c.Pedir("POST", ruta, foto(10)).Exigir(200)
	segunda := foto(40)
	id := conformidad.JSON[map[string]string](p.c.Pedir("POST", ruta, segunda).Exigir(200))["imagen"]
	if got := p.e.EspacioUsado(); got != int64(len(segunda)) {
		t.Errorf("quedaron imágenes sueltas: %d bytes", got)
	}
	p.c.Pedir("GET", "/imagenes/"+id, nil).Exigir(200)
	p.e.ClienteTotal(conformidad.EmpresaB).Pedir("GET", "/imagenes/"+id, nil).Exigir(404)
	p.c.Pedir("DELETE", "/articulos/"+a, nil).Exigir(204)
	if got := p.e.EspacioUsado(); got != 0 {
		t.Errorf("eliminar dejó %d bytes", got)
	}
}

func TestClientesYProveedores(t *testing.T) {
	p := preparar(t)
	k := conformidad.JSON[dominio.Contacto](p.c.Pedir("POST", "/clientes", dominio.DatosContacto{Nombre: "Ana"}).Exigir(201))
	p.c.Pedir("POST", "/clientes", dominio.DatosContacto{Nombre: "Ana", Correo: "x"}).Exigir(422)
	p.c.Pedir("GET", "/proveedores/"+k.ID, nil).Exigir(404)
	a := p.articulo("A", "1", "1")
	d := p.datos("confirmar", l(a, "1", "1"))
	d.ContactoID = k.ID
	p.c.Pedir("POST", "/compras", d).Exigir(422) // un cliente no es proveedor
	v := p.orden("/ventas", d)
	if vs := conformidad.JSON[sdk.Pagina[dominio.OrdenResumen]](p.c.Pedir("GET", "/ventas?contacto="+k.ID+"&estado=pendientes&q=V-00001", nil).Exigir(200)); len(vs.Items) != 1 || vs.Items[0].ID != v.ID || vs.Items[0].Contacto != "Ana" {
		t.Errorf("ventas del cliente: %+v", vs)
	}
	p.c.Pedir("DELETE", "/clientes/"+k.ID, nil).Exigir(409)
}

// cobro es la cuenta de una orden, para comparar de un vistazo.
func cobro(o orden) string { return o.Pagado + " de " + o.Total + ", falta " + o.Saldo }

func (p *prueba) pagar(ruta, medio, importe string, estado int) conformidad.Respuesta {
	p.t.Helper()
	return p.c.Pedir("POST", ruta, dominio.DatosPago{Clave: p.clave(), Medio: medio, Importe: importe, Fecha: hoy()}).Exigir(estado)
}

func igual(t *testing.T, que, hay, quiero string) {
	t.Helper()
	if hay != quiero {
		t.Errorf("%s: %q, se esperaba %q", que, hay, quiero)
	}
}

func TestCreditoYAbonos(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "100", "1")
	ana := conformidad.JSON[dominio.Contacto](p.c.Pedir("POST", "/clientes", dominio.DatosContacto{Nombre: "Ana"}).Exigir(201)).ID
	debe := func(quiero string) {
		t.Helper()
		igual(t, "debe Ana", conformidad.JSON[dominio.Contacto](p.c.Pedir("GET", "/clientes/"+ana, nil).Exigir(200)).Saldo, quiero)
	}
	vender := func(cantidad string, pagos ...dominio.Cobro) orden {
		t.Helper()
		d := p.datos("completar", l(a, cantidad, "10"))
		d.ContactoID, d.Pagos = ana, pagos
		return p.orden("/ventas", d)
	}
	// Sin cliente no se vende a crédito.
	d := p.datos("completar", l(a, "1", "10"))
	d.Pagos = []dominio.Cobro{{Medio: "efectivo", Importe: "9.99"}}
	p.c.Pedir("POST", "/ventas", d).Exigir(422)
	d.Pagos = []dominio.Cobro{{Medio: "efectivo", Importe: "6"}, {Medio: "qr", Importe: "4.01"}}
	p.c.Pedir("POST", "/ventas", d).Exigir(422) // más que el total
	d.Pagos = []dominio.Cobro{{Medio: "efectivo", Importe: "6"}, {Medio: "qr"}}
	igual(t, "mixto", cobro(p.orden("/ventas", d)), "10.00 de 10.00, falta 0.00")
	p.hay(a, "99", "1")

	p.c.Pedir("POST", "/clientes/"+ana+"/saldo", dominio.DatosSaldo{Clave: p.clave(), Importe: "50", Fecha: hoy()}).Exigir(200)
	v1, v2 := vender("3"), vender("2", dominio.Cobro{Medio: "tarjeta", Importe: "5"})
	igual(t, "parcial", cobro(v2), "5.00 de 20.00, falta 15.00")
	debe("95.00")
	igual(t, "deudores", fmt.Sprint(conformidad.JSON[map[string]int](p.c.Pedir("GET", "/clientes/total?vista=deben", nil).Exigir(200))["total"]), "1")

	// El abono paga lo más antiguo primero, y repetir el envío no lo repite.
	abono := dominio.DatosPago{Clave: p.clave(), Medio: "efectivo", Importe: "70", Fecha: hoy()}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { p.c.Pedir("POST", "/clientes/"+ana+"/pagos", abono) })
	}
	wg.Wait()
	debe("25.00")
	ver := func(o orden) orden {
		return conformidad.JSON[orden](p.c.Pedir("GET", "/ventas/"+o.ID, nil).Exigir(200))
	}
	igual(t, "venta antigua", cobro(ver(v1)), "20.00 de 30.00, falta 10.00")
	igual(t, "venta nueva", cobro(ver(v2)), "5.00 de 20.00, falta 15.00")
	p.pagar("/clientes/"+ana+"/pagos", "qr", "25.01", 422)
	p.pagar("/ventas/"+v1.ID+"/pagos", "qr", "", 200)
	p.pagar("/ventas/"+v1.ID+"/pagos", "qr", "", 409)

	// Lo que devuelve sin reembolso queda a favor, y se usa en la siguiente venta.
	v1 = ver(v1)
	v1 = conformidad.JSON[orden](p.c.Pedir("POST", "/ventas/"+v1.ID+"/devolver", dominio.Paso{Version: v1.Version, Fecha: hoy(),
		Lineas: []dominio.PasoLinea{{LineaID: v1.Lineas[0].ID, Cantidad: "2"}}}).Exigir(200))
	igual(t, "a favor", cobro(v1), "30.00 de 30.00, falta -20.00")
	debe("-5.00")
	v3 := vender("1")
	debe("5.00")
	igual(t, "usada", ver(v1).Saldo, "0.00")
	p.pagar("/clientes/"+ana+"/pagos", "qr", "", 200)
	debe("0.00")
	igual(t, "última", ver(v3).Saldo, "0.00")

	r := conformidad.JSON[dominio.ReporteDinero](p.c.Pedir("GET", "/reportes/dinero?desde="+hoy()+"&hasta="+hoy(), nil).Exigir(200))
	igual(t, "dinero", fmt.Sprint(r.Entro, " ", r.Salio, " ", r.Medios), "100.00 0.00 [{efectivo 76.00} {qr 19.00} {tarjeta 5.00}]")
}

func TestReembolsoYPagoAnulado(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "10", "1")
	d := p.datos("completar", l(a, "3", "3.33"), l(p.articulo("B", "10", "1"), "1", "0.01"))
	d.Descuento = "1"
	v := p.orden("/ventas", d)
	paso := dominio.Paso{Version: v.Version, Fecha: hoy(), Lineas: []dominio.PasoLinea{{LineaID: v.Lineas[0].ID, Cantidad: "1"}}}
	p.c.Pedir("POST", "/ventas/"+v.ID+"/devolver", paso).Exigir(422) // sin cliente no queda a favor
	for range 3 {
		v = p.paso(v, "/ventas", "devolver", 200, dominio.PasoLinea{LineaID: v.Lineas[0].ID, Cantidad: "1"})
	}
	v = p.paso(v, "/ventas", "devolver", 200)
	igual(t, "devuelta por partes", cobro(v), "0.00 de 9.00, falta 0.00")

	// Anular un pago deja la venta por cobrar, una sola vez.
	v = p.orden("/ventas", p.datos("completar", l(a, "1", "10")))
	ruta := "/ventas/" + v.ID + "/pagos/" + v.Pagos[0].ID + "/anular"
	p.e.Cliente(conformidad.EmpresaA, "inventario.vender").Pedir("POST", ruta, dominio.Paso{Fecha: hoy()}).Exigir(403)
	v = conformidad.JSON[orden](p.c.Pedir("POST", ruta, dominio.Paso{Fecha: hoy()}).Exigir(200))
	igual(t, "pago anulado", cobro(v), "0.00 de 10.00, falta 10.00")
	p.c.Pedir("POST", ruta, dominio.Paso{Fecha: hoy()}).Exigir(409)
	p.pagar("/ventas/"+v.ID+"/pagos", "qr", "", 200)

	// Una compra pagada es dinero que sale.
	k := p.orden("/compras", p.datos("completar", l(a, "2", "5")))
	igual(t, "compra", cobro(k), "10.00 de 10.00, falta 0.00")
	r := conformidad.JSON[dominio.ReporteDinero](p.c.Pedir("GET", "/reportes/dinero?desde="+hoy()+"&hasta="+hoy(), nil).Exigir(200))
	igual(t, "dinero", r.Entro+" "+r.Salio, "10.00 10.00")
	k = p.paso(k, "/compras", "anular", 200)
	igual(t, "compra anulada", cobro(k), "0.00 de 10.00, falta 0.00")
}

func TestCaja(t *testing.T) {
	p := preparar(t)
	a := p.articulo("A", "50", "1")
	c := p.e.Cliente(conformidad.EmpresaA, "inventario.ver", "inventario.vender")
	mover := func(sale bool, importe string, estado int) conformidad.Respuesta {
		t.Helper()
		return c.Pedir("POST", "/caja/movimiento", dominio.DatosMovimientoCaja{Clave: p.clave(), Sale: sale, Importe: importe, Motivo: "Taxi", Fecha: hoy()}).Exigir(estado)
	}
	vender := func(medio string) {
		c.Pedir("POST", "/ventas", func() dominio.DatosOrden {
			d := p.datos("completar", l(a, "1", "10"))
			d.Pagos[0].Medio = medio
			return d
		}()).Exigir(201)
	}
	vender("efectivo") // sin caja abierta también se vende
	mover(true, "5", 409)
	c.Pedir("POST", "/caja/abrir", dominio.AbrirCaja{Inicial: "100"}).Exigir(201)
	c.Pedir("POST", "/caja/abrir", dominio.AbrirCaja{}).Exigir(409)
	vender("efectivo")
	vender("efectivo")
	vender("qr")
	mover(true, "15.50", 200)
	f := conformidad.JSON[dominio.FichaTurno](mover(false, "3", 200))
	// Quien no ve reportes cuenta sin saber cuánto debería haber.
	if f.Turno.Esperado != nil || len(f.Medios) != 1 || f.Medios[0].Nombre != "qr" || len(f.Movimientos) != 2 {
		t.Errorf("caja abierta: %+v", f)
	}
	f = conformidad.JSON[dominio.FichaTurno](c.Pedir("POST", "/caja/cerrar", dominio.CerrarCaja{Contado: "105"}).Exigir(200))
	if f.Turno.Esperado == nil || *f.Turno.Esperado != "107.50" || *f.Turno.Diferencia != "-2.50" {
		t.Errorf("cierre: %+v", f.Turno)
	}
	c.Pedir("POST", "/caja/cerrar", dominio.CerrarCaja{Contado: "105"}).Exigir(409)
	if m := conformidad.JSON[dominio.MiCaja](c.Pedir("GET", "/caja", nil).Exigir(200)); m.Abierta != nil || m.Sugerido != "105.00" {
		t.Errorf("mi caja: %+v", m)
	}
	// Una venta hecha después no cambia un turno cerrado.
	vender("efectivo")
	f = conformidad.JSON[dominio.FichaTurno](p.c.Pedir("GET", "/caja/turnos/"+f.Turno.ID, nil).Exigir(200))
	igual(t, "esperado", *f.Turno.Esperado, "107.50")
}

func TestVariantes(t *testing.T) {
	p := preparar(t)
	d := dominio.DatosArticulo{Nombre: "Polera", SKU: "pol", Precio: "60", Costo: "30", Activo: true, Fecha: hoy(),
		Variantes: []dominio.DatosVariante{{Nombre: "S / Rojo", Existencia: "3"}, {Nombre: "M / Rojo"}, {Nombre: "L / Rojo", Existencia: "7"}}}
	f := conformidad.JSON[ficha](p.c.Pedir("POST", "/articulos", d).Exigir(201))
	igual(t, "primera", f.Articulo.SKU+" "+f.Articulo.Nombre+" "+f.Articulo.Existencia, "POL-1 Polera / S / Rojo 3")
	if len(f.Variantes) != 2 || f.Variantes[1].Variante != "L / Rojo" || f.Variantes[1].Existencia != "7" {
		t.Errorf("las otras: %+v", f.Variantes)
	}
	d.SKU = "pol2"
	d.Variantes[1].Nombre = "s / rojo"
	p.c.Pedir("POST", "/articulos", d).Exigir(422)
}

// El libro de movimientos y las existencias guardadas siempre deben coincidir.
func TestLosEjemplosCuadran(t *testing.T) {
	p := preparar(t)
	err := p.e.EnTx(conformidad.EmpresaA, func(tx sdk.Tx) error {
		if err := Nuevo().Ejemplos(tx); err != nil {
			return err
		}
		n, err := sdk.Valor[int](tx, `
			SELECT count(*) FROM inventario.articulo a WHERE a.existencia
			  <> coalesce((SELECT sum(cantidad) FROM inventario.movimiento WHERE articulo_id = a.id), 0)
			OR a.existencia <> coalesce((SELECT sum(cantidad) FROM inventario.existencia WHERE articulo_id = a.id), 0)`)
		if n > 0 {
			t.Errorf("%d productos no cuadran", n)
		}
		if err != nil {
			return err
		}
		n, err = sdk.Valor[int](tx, `
			SELECT count(*) FROM inventario.orden o WHERE o.pagado
			  <> coalesce((SELECT sum(CASE o.tipo WHEN 'venta' THEN importe ELSE -importe END) FROM inventario.pago WHERE orden_id = o.id), 0)`)
		if n > 0 {
			t.Errorf("%d órdenes no cuadran con sus pagos", n)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	r := conformidad.JSON[dominio.Resumen](p.c.Pedir("GET", "/resumen?hoy="+hoy(), nil).Exigir(200))
	if r.Articulos != 14 || r.PorCobrar == nil || *r.PorCobrar == "0.00" || len(r.Dias) != 30 || len(r.MasVendidos) != 3 || *r.PorEntregar != 1 || r.PorReponer < 2 {
		t.Errorf("resumen: %+v", r)
	}
}
