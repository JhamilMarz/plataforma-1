// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/musica"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(musica.Nuevo()) }
