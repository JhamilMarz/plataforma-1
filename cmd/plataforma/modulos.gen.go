// Generado por make modulos. No se edita.
package main

import (
	"plataforma/modulos/dental"
	"plataforma/modulos/musica"
	"plataforma/modulos/productos"
	"plataforma/sdk"
)

func modulos() []sdk.Modulo { return []sdk.Modulo{dental.Nuevo(), musica.Nuevo(), productos.Nuevo()} }
