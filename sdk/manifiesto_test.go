package sdk

import (
	"strings"
	"testing"
	"testing/fstest"
)

const manifiestoBueno = `id: ventas
nombre: Ventas
version: 1.0.0
sdk: 1
permisos: {ventas.ver: Ver}
roles_sugeridos: {Consulta: [ventas.ver]}
menu: [{texto: Ventas, ruta: /, permiso: ventas.ver}]
tablas: [{nombre: venta, datos_sensibles: false}]
`

func TestLeerManifiesto(t *testing.T) {
	for _, c := range []struct{ busca, pone, espera string }{
		{"", "", ""},
		{"id: ventas", "id: sdk", "reservado"},
		{"id: ventas", "id: Ventas-1", "no es válido"},
		{"sdk: 1", "sdk: 2", "sdk es 2"},
		{"{ventas.ver: Ver}", "{otro.ver: Ver}", "debe empezar con"},
		{"[ventas.ver]", "[ventas.borrar]", "no declarado"},
		{", datos_sensibles: false", "", "datos_sensibles"},
		{"nombre: Ventas", "nombre: Ventas\ncolor: rojo", "color"},
	} {
		y := strings.Replace(manifiestoBueno, c.busca, c.pone, 1)
		_, err := LeerManifiesto(fstest.MapFS{"modulo.yaml": {Data: []byte(y)}})
		if (err == nil) != (c.espera == "") || (err != nil && !strings.Contains(err.Error(), c.espera)) {
			t.Errorf("%q: se esperaba %q, se obtuvo %v", c.pone, c.espera, err)
		}
	}
}
