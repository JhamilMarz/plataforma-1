// Package musica guarda y reproduce la música de una empresa.
package musica

import (
	"embed"
	"io/fs"

	"plataforma/modulos/musica/api"
	"plataforma/modulos/musica/datos"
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
