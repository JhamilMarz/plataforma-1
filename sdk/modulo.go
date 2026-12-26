// Package sdk es el contrato entre la plataforma y los módulos de negocio.
// Es lo único de este repositorio que un módulo puede importar.
// La guía de uso está en sdk/CONTRATO.md.
package sdk

import "io/fs"

// Version es la versión del contrato. Sube solo con cambios incompatibles.
const Version = 1

// Modulo es lo que entrega cada negocio.
type Modulo interface {
	// Archivos contiene modulo.yaml y la carpeta datos/migraciones.
	Archivos() fs.FS
	// Rutas declara la API del módulo, cada ruta con su permiso.
	Rutas(r Router)
	// Ejemplos crea datos ficticios para la empresa de la transacción.
	// Debe llenar todas las tablas del módulo.
	Ejemplos(tx Tx) error
}

// Router registra rutas. La ruta es relativa al módulo ("/", "/{id}").
type Router interface {
	Get(ruta, permiso string, h Handler)
	Post(ruta, permiso string, h Handler)
	Put(ruta, permiso string, h Handler)
	Delete(ruta, permiso string, h Handler)
}

// Handler atiende una petición ya autenticada y autorizada.
type Handler func(c *Ctx) error
