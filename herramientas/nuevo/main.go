// Crea un módulo a partir de modulos/_plantilla: go run ./herramientas/nuevo dental
package main

import (
	"fmt"
	"go/format"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var reID = regexp.MustCompile(`^[a-z][a-z0-9_]{1,30}$`)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 || !reID.MatchString(os.Args[1]) {
		log.Fatal("uso: make nuevo MOD=<id>, con minúsculas, números y _")
	}
	if err := crear(os.Args[1]); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Creado modulos/%[1]s. Empieza por describir el negocio en modulos/%[1]s/MODULO.md\n", os.Args[1])
}

func crear(id string) error {
	origen, destino := filepath.Join("modulos", "_plantilla"), filepath.Join("modulos", id)
	if _, err := os.Stat(destino); err == nil {
		return fmt.Errorf("%s ya existe", destino)
	}
	nombre := strings.ToUpper(id[:1]) + strings.ReplaceAll(id[1:], "_", " ")
	r := strings.NewReplacer("plantilla", id, "Plantilla", nombre)
	return filepath.WalkDir(origen, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(origen, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(destino, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		b = []byte(r.Replace(string(b)))
		if filepath.Ext(p) == ".go" { // el orden de los import depende del nombre
			if b, err = format.Source(b); err != nil {
				return err
			}
		}
		return os.WriteFile(filepath.Join(destino, rel), b, 0o644)
	})
}
