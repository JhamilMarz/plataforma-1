package conformidad

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"plataforma/sdk"
)

// falso es un módulo mínimo con la migración que se quiera probar.
type falso struct {
	sql   string
	rutas func(sdk.Router)
}

const yamlFalso = `id: falso
nombre: Falso
version: 0.1.0
sdk: 1
permisos: {falso.ver: Ver}
tablas: [{nombre: cosa, datos_sensibles: false}]
`

func (f falso) Archivos() fs.FS {
	return fstest.MapFS{"modulo.yaml": {Data: []byte(yamlFalso)}, "datos/migraciones/0001_x.sql": {Data: []byte(f.sql)}}
}
func (f falso) Rutas(r sdk.Router) {
	if f.rutas != nil {
		f.rutas(r)
	}
}
func (f falso) Ejemplos(tx sdk.Tx) error { return nil }

const tablaBuena = `CREATE TABLE falso.cosa (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(), id uuid NOT NULL DEFAULT uuidv7(),
  nombre text, padre uuid, PRIMARY KEY (tenant_id, id));
SELECT sdk.aislar('falso.cosa');
`

// Si la verificación dejara pasar uno de estos descuidos, habría una fuga.
func TestEsquemaDetectaDescuidos(t *testing.T) {
	for nombre, c := range map[string]struct{ sql, espera string }{
		"correcta":            {tablaBuena, ""},
		"sin tenant_id":       {`CREATE TABLE falso.cosa (id uuid PRIMARY KEY)`, "necesita «tenant_id"},
		"sin aislar":          {strings.Replace(tablaBuena, "SELECT sdk.aislar('falso.cosa');", "", 1), "falta «SELECT sdk.aislar('falso.cosa')»"},
		"sin forzar":          {tablaBuena + `ALTER TABLE falso.cosa NO FORCE ROW LEVEL SECURITY`, "falta «SELECT sdk.aislar"},
		"política extra":      {tablaBuena + `CREATE POLICY todo ON falso.cosa USING (true)`, "falta «SELECT sdk.aislar"},
		"único global":        {tablaBuena + `CREATE UNIQUE INDEX cosa_nombre ON falso.cosa (nombre)`, "índice único falso.cosa_nombre"},
		"único con INCLUDE":   {tablaBuena + `CREATE UNIQUE INDEX cosa_nombre ON falso.cosa (nombre) INCLUDE (tenant_id)`, "índice único falso.cosa_nombre"},
		"foránea sin tenant":  {tablaBuena + `CREATE TABLE falso.otra (tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(), id uuid NOT NULL, a uuid, PRIMARY KEY (tenant_id, id), CONSTRAINT mala FOREIGN KEY (a, id) REFERENCES falso.cosa (tenant_id, id)); SELECT sdk.aislar('falso.otra')`, "clave foránea mala"},
		"vista insegura":      {tablaBuena + `CREATE VIEW falso.v AS SELECT * FROM falso.cosa`, "vista v"},
		"vista segura":        {tablaBuena + `CREATE VIEW falso.v WITH (security_invoker = true) AS SELECT * FROM falso.cosa`, ""},
		"vista materializada": {tablaBuena + `CREATE MATERIALIZED VIEW falso.v AS SELECT * FROM falso.cosa`, "vistas materializadas"},
		"security definer":    {tablaBuena + `CREATE FUNCTION falso.f() RETURNS bigint LANGUAGE sql SECURITY DEFINER AS 'SELECT count(*) FROM falso.cosa'`, "función f"},
		"otro esquema":        {tablaBuena + `CREATE TABLE sdk.intruso (id int)`, "no puede crear objetos en sdk"},
		"sin declarar":        {tablaBuena + strings.ReplaceAll(tablaBuena, "cosa", "oculta"), "tabla oculta: falta declararla"},
	} {
		t.Run(nombre, func(t *testing.T) {
			got := strings.Join(problemasEsquema(t, Preparar(t, falso{sql: c.sql})), "\n")
			if (c.espera == "") != (got == "") || !strings.Contains(got, c.espera) {
				t.Errorf("se esperaba %q, se obtuvo %q", c.espera, got)
			}
		})
	}
}

func TestCodigoDetectaDescuidos(t *testing.T) {
	for _, c := range []struct{ rel, contenido, espera string }{
		{"api/a.go", "package a\nimport (\"fmt\"; \"plataforma/sdk\"; \"plataforma/modulos/falso/datos\")", ""},
		{"api/a.go", "package a\nimport \"plataforma/modulos/productos\"", "plataforma/modulos/productos"},
		{"api/a.go", "package a\nimport \"plataforma/modulos/falso2\"", "plataforma/modulos/falso2"},
		{"api/a.go", "package a\nimport \"plataforma/sdk/anfitrion\"", "anfitrion"},
		{"api/a.go", "package a\nimport \"plataforma/sdk/devkit\"", "devkit"},
		{"api/a.go", "package a\nimport \"github.com/jackc/pgx/v5\"", "pgx"},
		{"api/a.go", "package a\nimport \"os/exec\"", "os/exec"},
		{"dominio/a.go", "package a\nimport \"plataforma/sdk\"", "dominio/"},
		{"ui/A.svelte", `<script lang="ts">import { Boton } from '@plataforma/ui'; import x from './x'</script>`, ""},
		{"ui/A.svelte", `<script>import x from '../../otro/ui/x'</script>`, "../../otro/ui/x"},
		{"ui/A.svelte", `<script>import x from 'lodash'</script>`, "lodash"},
		{"ui/x.test.ts", `import { test } from 'node:test'`, ""},
		{"ui/x.ts", `import fs from 'node:fs'`, "node:fs"},
		{"ui/A.svelte", `{@html texto}`, "{@html"},
		{"ui/A.svelte", `<style>p { color: #ff0000 }</style>`, "#ff0000"},
	} {
		p := filepath.Join(t.TempDir(), "x"+filepath.Ext(c.rel))
		if err := os.WriteFile(p, []byte(c.contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		got := strings.Join(revisarArchivo(p, c.rel, "falso"), "\n")
		if (c.espera == "") != (got == "") || !strings.Contains(got, c.espera) {
			t.Errorf("%s con %q: se esperaba %q, se obtuvo %q", c.rel, c.contenido, c.espera, got)
		}
	}
}

// La IA lee estos archivos en cada módulo nuevo: deben seguir cortos.
func TestGuiasCortas(t *testing.T) {
	for archivo, max := range map[string]int{"AGENTS.md": 80, "sdk/CONTRATO.md": 250} {
		b, err := os.ReadFile(filepath.Join(raiz(t), archivo))
		if err != nil {
			t.Error(err)
		} else if n := strings.Count(string(b), "\n"); n > max {
			t.Errorf("%s tiene %d líneas y el máximo es %d", archivo, n, max)
		}
	}
}
