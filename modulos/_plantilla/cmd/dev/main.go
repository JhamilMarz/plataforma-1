// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/plantilla"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(plantilla.Nuevo()) }
