// Generado por make modulos. No se edita.
package main

import (
	"plataforma/modulos/inventario"
	"plataforma/modulos/musica"
	"plataforma/modulos/productos"
	"plataforma/sdk"
)

func modulos() []sdk.Modulo {
	return []sdk.Modulo{inventario.Nuevo(), musica.Nuevo(), productos.Nuevo()}
}
