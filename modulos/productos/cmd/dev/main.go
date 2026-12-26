// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/productos"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(productos.Nuevo()) }
