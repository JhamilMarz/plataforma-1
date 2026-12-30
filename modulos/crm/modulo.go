// Package crm lleva las ventas, la atención de clientes y las tareas de un equipo.
package crm

import (
	"embed"
	"io/fs"

	"plataforma/modulos/crm/api"
	"plataforma/modulos/crm/datos"
	"plataforma/sdk"
)

//go:embed modulo.yaml datos/migraciones/*.sql
var archivos embed.FS

type modulo struct{}

// Nuevo es el punto de entrada del módulo.
func Nuevo() sdk.Modulo { return modulo{} }

func (modulo) Archivos() fs.FS          { return archivos }
func (modulo) Rutas(r sdk.Router)       { api.Rutas(r) }
func (modulo) Ejemplos(tx sdk.Tx) error { return datos.Ejemplos(tx) }
