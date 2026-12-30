// Generado por make modulos. No se edita.
package main

import (
	"plataforma/modulos/crm"
	"plataforma/modulos/inventario"
	"plataforma/modulos/musica"
	"plataforma/modulos/productos"
	"plataforma/sdk"
)

func modulos() []sdk.Modulo {
	return []sdk.Modulo{crm.Nuevo(), inventario.Nuevo(), musica.Nuevo(), productos.Nuevo()}
}
