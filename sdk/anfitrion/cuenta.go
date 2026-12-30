package anfitrion

import (
	"strings"
	"sync"

	"plataforma/sdk"
)

// ErrSinEspacio indica que se llegó al tope.
var ErrSinEspacio error = &sdk.Error{Estado: 507, Codigo: "sin_espacio", Mensaje: "No queda espacio para más archivos. Borra alguno o pide que amplíen el límite."}

// cuenta lleva cuánto ocupan los archivos, en total y por empresa.
type cuenta struct {
	mu    sync.Mutex
	usado int64
	por   map[string]int64
}

// sumar anota un cambio de tamaño y devuelve el total.
func (c *cuenta) sumar(clave string, n int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.por == nil {
		c.por = map[string]int64{}
	}
	empresa, _, _ := strings.Cut(clave, "/")
	c.usado += n
	c.por[empresa] += n
	return c.usado
}

// Total es cuánto ocupan los archivos de todas las empresas, en bytes.
func (c *cuenta) Total() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.usado
}

// Usado es cuánto ocupan los de una empresa.
func (c *cuenta) Usado(empresa string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.por[empresa]
}
