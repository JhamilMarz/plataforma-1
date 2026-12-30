// Package muestras trae tres pistas cortas, hechas para este proyecto, para
// probar el módulo sin subir nada. Viajan dentro del programa: no ocupan el
// espacio de la música ni dejan restos al reiniciar la Demo.
package muestras

import (
	"bytes"
	"embed"
	"fmt"
	"io"
)

// Total de pistas. Se numeran desde 1.
const Total = 3

//go:embed *.mp3 *.jpg
var archivos embed.FS

// Audio devuelve el mp3 de una muestra.
func Audio(n int16) (io.ReadSeeker, error) { return leer(n, "mp3") }

// Portada devuelve su imagen.
func Portada(n int16) (io.ReadSeeker, error) { return leer(n, "jpg") }

func leer(n int16, tipo string) (io.ReadSeeker, error) {
	b, err := archivos.ReadFile(fmt.Sprintf("%d.%s", n, tipo))
	return bytes.NewReader(b), err
}
