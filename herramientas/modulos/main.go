// Registra los módulos de modulos/ en la plataforma. Las carpetas que empiezan
// con _ se omiten.
//
//	go run ./herramientas/modulos              escribe los registros
//	go run ./herramientas/modulos -comprobar   falla si están desactualizados
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const aviso = "// Generado por make modulos. No se edita.\n"

func main() {
	log.SetFlags(0)
	comprobar := flag.Bool("comprobar", false, "no escribe: falla si algo está desactualizado")
	flag.Parse()
	manifiestos, err := filepath.Glob("modulos/[a-z]*/modulo.yaml")
	if err != nil {
		log.Fatal(err)
	}
	var imp, lista, ts strings.Builder
	for _, m := range manifiestos {
		id := filepath.Base(filepath.Dir(m))
		fmt.Fprintf(&imp, "\t%q\n", "plataforma/modulos/"+id)
		fmt.Fprintf(&lista, "%s.Nuevo(), ", id)
		fmt.Fprintf(&ts, "  %[1]s: () => import('../../modulos/%[1]s/ui/index.ts'),\n", id)
	}
	gen, err := format.Source([]byte(aviso + "package main\n\nimport (\n" + imp.String() + "\t\"plataforma/sdk\"\n)\n\nfunc modulos() []sdk.Modulo { return []sdk.Modulo{" + strings.TrimSuffix(lista.String(), ", ") + "} }\n"))
	if err != nil {
		log.Fatal(err)
	}
	for destino, b := range map[string][]byte{
		"cmd/plataforma/modulos.gen.go": gen,
		"web/plataforma/modulos.gen.ts": []byte(aviso + "import type { Registro } from '../marco/rutas.ts'\n\n// Cada módulo se descarga solo cuando alguien lo abre.\nexport const modulos: Registro = {\n" + ts.String() + "}\n"),
	} {
		if !*comprobar {
			err = os.WriteFile(destino, b, 0o644)
		} else if actual, e := os.ReadFile(destino); e != nil || !bytes.Equal(actual, b) {
			err = fmt.Errorf("%s está desactualizado: ejecuta «make modulos»", destino)
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}
