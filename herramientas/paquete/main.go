// Junta en un solo archivo lo que necesita una IA sin acceso al repositorio
// para crear un módulo: go run ./herramientas/paquete > paquete-modulo.md
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Lo que se incluye después de las instrucciones, en orden de lectura.
var partes = []string{
	"sdk/CONTRATO.md",
	"modulos/productos",
	"web/ui/contrato.ts",
	"web/ui/README.md",
	"web/catalogo/ejemplos",
	"web/estilos/tokens.css",
}

func main() {
	log.SetFlags(0)
	w := bufio.NewWriter(os.Stdout)
	b, err := os.ReadFile("docs/modulo-externo.md")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(w, "%s\n# Archivos de la plataforma\n\nSon de consulta. Solo `modulos/productos/` muestra lo que debes entregar.\n", b)
	for _, p := range partes {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			log.Printf("No existe %s, se omite.", p)
			continue
		}
		if err := filepath.WalkDir(p, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(ruta)
			if err != nil {
				return err
			}
			// Cuatro tildes, porque los .md ya tienen bloques con ```.
			fmt.Fprintf(w, "\n## %s\n~~~~%s\n%s\n~~~~\n", filepath.ToSlash(ruta), strings.TrimPrefix(filepath.Ext(ruta), "."), strings.TrimRight(string(b), "\n"))
			return nil
		}); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
}
