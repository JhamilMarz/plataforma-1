// Package muestras trae una imagen dibujada para este proyecto, para probar los
// archivos de un paciente sin subir nada. No es de una persona real.
package muestras

import (
	"bytes"
	_ "embed"
	"io"
)

//go:embed radiografia.png
var radiografia []byte

// Tamano de la imagen, en bytes.
var Tamano = int64(len(radiografia))

// Imagen devuelve el PNG.
func Imagen() io.ReadSeeker { return bytes.NewReader(radiografia) }
