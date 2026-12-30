// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/inventario"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(inventario.Nuevo()) }
