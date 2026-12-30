// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/dental"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(dental.Nuevo()) }
