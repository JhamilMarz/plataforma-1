package plantilla

import (
	"testing"

	"plataforma/modulos/plantilla/dominio"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

func TestCrearYListar(t *testing.T) {
	c := conformidad.Preparar(t, Nuevo()).ClienteTotal(conformidad.EmpresaA)
	c.Pedir("POST", "/", dominio.DatosElemento{Nombre: " Uno "}).Exigir(201)
	c.Pedir("POST", "/", dominio.DatosElemento{}).Exigir(422)
	l := conformidad.JSON[sdk.Pagina[dominio.Elemento]](c.Pedir("GET", "/", nil).Exigir(200))
	if len(l.Items) != 1 || l.Items[0].Nombre != "Uno" {
		t.Errorf("lista inesperada: %+v", l.Items)
	}
}
