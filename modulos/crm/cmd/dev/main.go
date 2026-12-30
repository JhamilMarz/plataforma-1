// Ejecuta el módulo solo, con identidad simulada.
package main

import (
	"plataforma/modulos/crm"
	"plataforma/sdk/devkit"
)

func main() { devkit.Ejecutar(crm.Nuevo()) }
