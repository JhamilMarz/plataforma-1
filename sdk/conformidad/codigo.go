package conformidad

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Paquetes estándar que un módulo no necesita y que saltan el contrato.
var prohibidos = []string{"C", "database/sql", "os", "os/exec", "os/signal", "plugin", "syscall", "unsafe"}

// Tamaño máximo de los archivos que lee la IA.
var maxLineas = map[string]int{"modulo.yaml": 60, "MODULO.md": 120}

var (
	reImportUI = regexp.MustCompile(`(?:\bfrom|\bimport)\s*\(?\s*['"]([^'"]+)['"]`)
	// Lo que en la interfaz abre la puerta a XSS o se salta el cliente común.
	reUIProhibido = regexp.MustCompile(`\{@html|\binnerHTML\b|\bfetch\s*\(|\bXMLHttpRequest\b|\blocalStorage\b|\bsessionStorage\b|\bdocument\.cookie\b|\beval\s*\(`)
	reColor       = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(?:rgb|hsl|oklch)a?\(`)
)

func verificarCodigo(t *testing.T, raiz, id string) {
	dir := filepath.Join(raiz, "modulos", id)
	if _, err := os.Stat(filepath.Join(dir, "modulo.yaml")); err != nil {
		t.Fatalf("la carpeta del módulo debe llamarse como su id: modulos/%s", id)
	}
	for archivo, max := range maxLineas {
		b, err := os.ReadFile(filepath.Join(dir, archivo))
		if err != nil {
			t.Error(err)
		} else if n := strings.Count(string(b), "\n"); n > max {
			t.Errorf("%s tiene %d líneas y el máximo es %d", archivo, n, max)
		}
	}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		for _, problema := range revisarArchivo(p, rel, id) {
			t.Errorf("%s: %s", rel, problema)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func revisarArchivo(p, rel, id string) []string {
	switch path.Ext(rel) {
	case ".go":
		return revisarGo(p, rel, id)
	case ".svelte", ".ts", ".js":
		return revisarUI(p, rel)
	}
	return nil
}

func revisarGo(p, rel, id string) (problemas []string) {
	f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
	if err != nil {
		return []string{err.Error()}
	}
	prueba := strings.HasSuffix(rel, "_test.go")
	for _, i := range f.Imports {
		imp, _ := strconv.Unquote(i.Path.Value)
		primero, _, _ := strings.Cut(imp, "/")
		propio := imp == "plataforma/modulos/"+id || strings.HasPrefix(imp, "plataforma/modulos/"+id+"/")
		estandar := primero != "plataforma" && !strings.Contains(primero, ".")
		switch {
		case prueba && (imp == "plataforma/sdk/conformidad" || estandar):
		case strings.HasPrefix(rel, "cmd/dev/") && imp == "plataforma/sdk/devkit":
		case strings.HasPrefix(rel, "dominio/") && (strings.HasPrefix(imp, "net/") || imp == "plataforma/sdk"):
			problemas = append(problemas, "dominio/ no puede importar "+imp+": ahí solo van reglas de negocio")
		case slices.Contains(prohibidos, imp):
			problemas = append(problemas, "no se permite importar "+imp)
		case propio || estandar || imp == "plataforma/sdk":
		default:
			problemas = append(problemas, "no se permite importar "+imp+": un módulo solo usa plataforma/sdk y su propia carpeta")
		}
	}
	return problemas
}

func revisarUI(p, rel string) (problemas []string) {
	b, err := os.ReadFile(p)
	if err != nil {
		return []string{err.Error()}
	}
	if !strings.HasPrefix(rel, "ui/") {
		problemas = append(problemas, "las pantallas van en ui/")
	}
	for _, m := range reImportUI.FindAllStringSubmatch(string(b), -1) {
		imp := m[1]
		relativo := strings.HasPrefix(imp, ".") && strings.HasPrefix(path.Join(path.Dir(rel), imp), "ui/")
		if strings.HasSuffix(rel, ".test.ts") && strings.HasPrefix(imp, "node:") {
			continue
		}
		if imp != "svelte" && !strings.HasPrefix(imp, "svelte/") && imp != "@plataforma/ui" && !relativo {
			problemas = append(problemas, "no se permite importar "+imp+": usa svelte, @plataforma/ui o archivos de ui/")
		}
	}
	if m := reUIProhibido.FindString(string(b)); m != "" {
		problemas = append(problemas, "no se permite "+m+": usa m.api y los componentes de @plataforma/ui")
	}
	if m := reColor.FindString(string(b)); m != "" {
		problemas = append(problemas, "color "+m+" escrito a mano: usa las variables de web/estilos/tokens.css")
	}
	return problemas
}
