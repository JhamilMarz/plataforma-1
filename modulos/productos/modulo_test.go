package productos

import (
	"fmt"
	"slices"
	"testing"

	"plataforma/modulos/productos/dominio"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

type (
	producto = dominio.Producto
	entrada  = dominio.DatosProducto
	fallo    struct {
		Error struct {
			Codigo string
			Campos map[string]string
		}
	}
)

func TestCicloDeVida(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	c := e.ClienteTotal(conformidad.EmpresaA)

	p := conformidad.JSON[producto](c.Pedir("POST", "/", entrada{SKU: "caf-1", Nombre: "Café", Precio: "12.5"}).Exigir(201))
	if p.SKU != "CAF-1" || p.Precio != "12.50" || p.CreadoEn.IsZero() {
		t.Fatalf("producto inesperado: %+v", p)
	}
	c.Pedir("PUT", "/"+p.ID, entrada{SKU: "CAF-1", Nombre: "Café tostado", Precio: "13"}).Exigir(200)
	if p = conformidad.JSON[producto](c.Pedir("GET", "/"+p.ID, nil).Exigir(200)); p.Nombre != "Café tostado" || p.Precio != "13.00" {
		t.Fatalf("no se guardó el cambio: %+v", p)
	}
	c.Pedir("DELETE", "/"+p.ID, nil).Exigir(204)
	c.Pedir("GET", "/"+p.ID, nil).Exigir(404)
	c.Pedir("DELETE", "/"+p.ID, nil).Exigir(404)

	want := []string{"producto.creado", "producto.modificado", "producto.eliminado"}
	if got := e.Acciones(conformidad.EmpresaA); !slices.Equal(got, want) {
		t.Errorf("auditoría: %v, se esperaba %v", got, want)
	}
}

func TestSKUUnicoPorEmpresa(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	a, b := e.ClienteTotal(conformidad.EmpresaA), e.ClienteTotal(conformidad.EmpresaB)
	d := entrada{SKU: "X-1", Nombre: "Uno", Precio: "1"}

	a.Pedir("POST", "/", d).Exigir(201)
	f := conformidad.JSON[fallo](a.Pedir("POST", "/", d).Exigir(422))
	if f.Error.Codigo != "datos_invalidos" || f.Error.Campos["sku"] == "" {
		t.Errorf("error inesperado: %+v", f)
	}
	b.Pedir("POST", "/", d).Exigir(201)
}

func TestOtraEmpresaNoPuedeModificar(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	a, b := e.ClienteTotal(conformidad.EmpresaA), e.ClienteTotal(conformidad.EmpresaB)
	p := conformidad.JSON[producto](a.Pedir("POST", "/", entrada{SKU: "X-1", Nombre: "Uno", Precio: "1"}).Exigir(201))

	b.Pedir("PUT", "/"+p.ID, entrada{SKU: "X-1", Nombre: "Robado", Precio: "0"}).Exigir(404)
	if l := conformidad.JSON[sdk.Pagina[producto]](b.Pedir("GET", "/", nil).Exigir(200)); len(l.Items) != 0 {
		t.Errorf("la empresa B ve %d productos ajenos", len(l.Items))
	}
	if l := conformidad.JSON[sdk.Pagina[producto]](a.Pedir("GET", "/", nil).Exigir(200)); len(l.Items) != 1 || l.Items[0].Nombre != "Uno" {
		t.Errorf("el producto de la empresa A cambió: %+v", l.Items)
	}
}

func TestListaPaginadaYBusqueda(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	c := e.ClienteTotal(conformidad.EmpresaA)
	for i := range 5 {
		c.Pedir("POST", "/", entrada{SKU: fmt.Sprintf("P-%d", i), Nombre: "Artículo 100%", Precio: "1"}).Exigir(201)
	}
	var vistos []string
	url := "/?limite=2"
	for vueltas := 0; ; vueltas++ {
		l := conformidad.JSON[sdk.Pagina[producto]](c.Pedir("GET", url, nil).Exigir(200))
		for _, p := range l.Items {
			vistos = append(vistos, p.SKU)
		}
		if l.Siguiente == nil || vueltas > 5 {
			break
		}
		url = "/?limite=2&despues=" + *l.Siguiente
	}
	if want := []string{"P-4", "P-3", "P-2", "P-1", "P-0"}; !slices.Equal(vistos, want) {
		t.Errorf("páginas: %v, se esperaba %v", vistos, want)
	}
	for q, n := range map[string]int{"p-3": 1, "ART%C3%8DCULO": 5, "%25": 5, "_": 0} {
		if l := conformidad.JSON[sdk.Pagina[producto]](c.Pedir("GET", "/?q="+q, nil).Exigir(200)); len(l.Items) != n {
			t.Errorf("búsqueda %q: %d resultados, se esperaban %d", q, len(l.Items), n)
		}
		if got := conformidad.JSON[map[string]int](c.Pedir("GET", "/total?q="+q, nil).Exigir(200))["total"]; got != n {
			t.Errorf("total de %q: %d, se esperaba %d", q, got, n)
		}
	}
	c.Pedir("GET", "/?limite=0", nil).Exigir(400)
	c.Pedir("GET", "/?despues=x", nil).Exigir(400)
}

func TestSolicitudesInvalidas(t *testing.T) {
	c := conformidad.Preparar(t, Nuevo()).ClienteTotal(conformidad.EmpresaA)
	c.Pedir("POST", "/", map[string]any{"sku": "A", "nombre": "A", "precio": "1", "tenant_id": conformidad.EmpresaB.ID}).Exigir(400)
	c.Pedir("POST", "/", nil).Exigir(400)
	c.Pedir("POST", "/", entrada{SKU: "A", Nombre: "A", Precio: "-1"}).Exigir(422)
	c.Pedir("GET", "/no-es-un-id", nil).Exigir(404)
	c.Pedir("GET", "/a/b", nil).Exigir(404)
	c.Pedir("DELETE", "/", nil).Exigir(405)
}
