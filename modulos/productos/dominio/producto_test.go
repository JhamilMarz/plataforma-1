package dominio

import "testing"

func TestNormalizar(t *testing.T) {
	d, errs := DatosProducto{SKU: " caf-1 ", Nombre: " Café ", Precio: "12.5"}.Normalizar()
	if len(errs) != 0 || d.SKU != "CAF-1" || d.Nombre != "Café" {
		t.Fatalf("got %+v, %v", d, errs)
	}
	for _, precio := range []string{"", "-1", "1.234", "1,50", "1e3", "NaN", "12345678901"} {
		if _, errs := (DatosProducto{SKU: "A", Nombre: "A", Precio: precio}).Normalizar(); errs["precio"] == "" {
			t.Errorf("aceptó el precio %q", precio)
		}
	}
	if _, errs := (DatosProducto{Precio: "0"}).Normalizar(); errs["sku"] == "" || errs["nombre"] == "" || errs["precio"] != "" {
		t.Errorf("errores inesperados: %v", errs)
	}
}
