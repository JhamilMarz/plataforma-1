// Genera ui/tipos.gen.ts de un módulo a partir de su paquete dominio, para
// que las pantallas y la API no se desalineen.
//
//	go run ./herramientas/tipos <modulo>              escribe el archivo
//	go run ./herramientas/tipos -comprobar <modulo>   falla si está desactualizado
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gzuidhof/tygo/tygo"
)

func main() {
	log.SetFlags(0)
	comprobar := flag.Bool("comprobar", false, "no escribe: falla si el archivo está desactualizado")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("uso: go run ./herramientas/tipos [-comprobar] <modulo>")
	}
	if err := generar(flag.Arg(0), *comprobar); err != nil {
		log.Fatal(err)
	}
}

func generar(mod string, comprobar bool) error {
	destino := filepath.Join("modulos", mod, "ui", "tipos.gen.ts")
	tmp, err := os.MkdirTemp("", "tipos")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	nuevo := filepath.Join(tmp, "tipos.gen.ts")
	err = tygo.New(&tygo.Config{Packages: []*tygo.PackageConfig{{
		Path:         "plataforma/modulos/" + mod + "/dominio",
		OutputPath:   nuevo,
		Indent:       "  ",
		FallbackType: "unknown",
		TypeMappings: map[string]string{"time.Time": "string"},
	}}}).Generate()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(nuevo)
	if err != nil {
		return err
	}
	if comprobar {
		if actual, err := os.ReadFile(destino); err != nil || !bytes.Equal(actual, b) {
			return fmt.Errorf("%s está desactualizado: ejecuta «make tipos MOD=%s»", destino, mod)
		}
		return nil
	}
	return os.WriteFile(destino, b, 0o644)
}
