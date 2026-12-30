package conformidad

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Verificar ejecuta todas las pruebas que un módulo debe pasar para
// integrarse. Cada fallo dice qué corregir.
func Verificar(t *testing.T, m sdk.Modulo) {
	man, err := sdk.LeerManifiesto(m.Archivos())
	if err != nil {
		t.Fatal(err)
	}
	t.Run("codigo", func(t *testing.T) { verificarCodigo(t, raiz(t), man.ID) })

	e := Preparar(t, m)
	t.Run("esquema", func(t *testing.T) {
		for _, problema := range problemasEsquema(t, e) {
			t.Error(problema)
		}
	})
	if t.Failed() {
		return // lo demás supone un esquema correcto
	}
	if err := e.EnTx(EmpresaA, m.Ejemplos); err != nil {
		t.Fatalf("Ejemplos falló: %v", err)
	}
	for _, tb := range man.Tablas {
		if len(filas(t, e, EmpresaA, tb.Nombre)) == 0 {
			t.Fatalf("Ejemplos no llena la tabla %q, así que no se puede probar su aislamiento", tb.Nombre)
		}
	}
	t.Run("aislamiento", func(t *testing.T) { verificarAislamiento(t, e) })
	t.Run("permisos", func(t *testing.T) { verificarPermisos(t, e) })
	t.Run("api_entre_empresas", func(t *testing.T) { verificarAPIEntreEmpresas(t, e) })
	t.Run("traslado", func(t *testing.T) { verificarTraslado(t, e) })
}

const politica = `(tenant_id = sdk.tenant_actual())`

// problemasEsquema revisa el catálogo de PostgreSQL. Cada consulta devuelve
// los problemas encontrados.
func problemasEsquema(t *testing.T, e *Entorno) (problemas []string) {
	for _, sql := range []string{
		// Objetos fuera del esquema del módulo.
		`SELECT format('%s.%s: el módulo solo puede crear objetos en su esquema', n.nspname, c.relname)
		 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		 WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'sdk', $1) AND n.nspname NOT LIKE 'pg\_%'`,
		`SELECT format('sdk.%s: un módulo no puede crear objetos en sdk', c.relname)
		 FROM pg_class c WHERE c.relnamespace = 'sdk'::regnamespace AND c.relkind IN ('r','p','v','m','S','f')
		   AND c.relname NOT IN ('migracion', 'auditoria', 'consumo') AND $1 <> ''`,
		// Vistas: corren con los permisos de su dueño, que no está sujeto a RLS.
		`SELECT format('vista %s: agrégale WITH (security_invoker = true)', c.relname)
		 FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind = 'v'
		   AND NOT coalesce(c.reloptions && ARRAY['security_invoker=true', 'security_invoker=on', 'security_invoker=1'], false)`,
		`SELECT format('%s: no se permiten vistas materializadas ni tablas externas, porque no aplican RLS', c.relname)
		 FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('m', 'f')`,
		`SELECT format('función %s: no se permite SECURITY DEFINER, porque se salta RLS', p.proname)
		 FROM pg_proc p WHERE p.pronamespace = $1::regnamespace AND p.prosecdef`,
		// Tablas.
		`SELECT format('tabla %s: necesita «tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual()»', c.relname)
		 FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p') AND NOT EXISTS (
		   SELECT 1 FROM pg_attribute a JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		   WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND a.atttypid = 'uuid'::regtype AND a.attnotnull
		     AND pg_get_expr(d.adbin, d.adrelid) = 'sdk.tenant_actual()')`,
		`SELECT format('tabla %1$s: falta «SELECT sdk.aislar(''%2$s.%1$s'')» en la migración', c.relname, $1::text)
		 FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
		   AND NOT (c.relrowsecurity AND c.relforcerowsecurity
		     AND (SELECT count(*) = 1 AND bool_and(polcmd = '*' AND polroles = '{0}'
		            AND pg_get_expr(polqual, polrelid) = '` + politica + `'
		            AND pg_get_expr(polwithcheck, polrelid) = '` + politica + `')
		          FROM pg_policy WHERE polrelid = c.oid))`,
		// Claves: PostgreSQL las comprueba sin aplicar RLS.
		`SELECT format('índice único %s: debe incluir tenant_id', i.indexrelid::regclass)
		 FROM pg_index i JOIN pg_class c ON c.oid = i.indrelid
		 WHERE c.relnamespace = $1::regnamespace AND i.indisunique AND NOT EXISTS (
		   SELECT 1 FROM pg_attribute a WHERE a.attrelid = c.oid AND a.attname = 'tenant_id'
		     AND a.attnum = ANY ((i.indkey::int2[])[0:i.indnkeyatts - 1]))`,
		`SELECT format('clave foránea %s: debe unir tenant_id con tenant_id', k.conname)
		 FROM pg_constraint k WHERE k.connamespace = $1::regnamespace AND k.contype = 'f' AND NOT EXISTS (
		   SELECT 1 FROM generate_subscripts(k.conkey, 1) s
		   JOIN pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = k.conkey[s] AND a.attname = 'tenant_id'
		   JOIN pg_attribute b ON b.attrelid = k.confrelid AND b.attnum = k.confkey[s] AND b.attname = 'tenant_id')`,
		`SELECT format('clave foránea %s: no puede referenciar tablas de otro esquema', k.conname)
		 FROM pg_constraint k JOIN pg_class c ON c.oid = k.confrelid
		 WHERE k.connamespace = $1::regnamespace AND k.contype = 'f' AND c.relnamespace <> $1::regnamespace`,
	} {
		problemas = append(problemas, textos(t, e, sql, e.man.ID)...)
	}

	reales := textos(t, e, `SELECT relname::text FROM pg_class WHERE relnamespace = $1::regnamespace AND relkind IN ('r', 'p') AND NOT relispartition`, e.man.ID)
	var declaradas []string
	for _, tb := range e.man.Tablas {
		declaradas = append(declaradas, tb.Nombre)
		if !slices.Contains(reales, tb.Nombre) {
			problemas = append(problemas, fmt.Sprintf("tabla %s: está en modulo.yaml pero ninguna migración la crea", tb.Nombre))
		}
	}
	for _, r := range reales {
		if !slices.Contains(declaradas, r) {
			problemas = append(problemas, fmt.Sprintf("tabla %s: falta declararla en modulo.yaml, y por eso no se exportaría", r))
		}
	}
	return problemas
}

func textos(t *testing.T, e *Entorno, sql string, args ...any) []string {
	t.Helper()
	r, err := e.dueno.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	s, err := pgx.CollectRows(r, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("%v en: %s", err, sql)
	}
	return s
}

// filas devuelve lo que una empresa ve en una tabla, como JSON.
func filas(t *testing.T, e *Entorno, emp sdk.Empresa, tabla string) []string {
	t.Helper()
	type f struct{ Fila string }
	var r []string
	err := e.EnTx(emp, func(tx sdk.Tx) error {
		fs, err := sdk.Filas[f](tx, fmt.Sprintf(`SELECT to_jsonb(t)::text AS fila FROM %s.%s t ORDER BY 1`, e.man.ID, tabla))
		for _, x := range fs {
			r = append(r, x.Fila)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func verificarAislamiento(t *testing.T, e *Entorno) {
	for _, tb := range e.man.Tablas {
		antes := filas(t, e, EmpresaA, tb.Nombre)
		tabla := e.man.ID + "." + tb.Nombre
		for _, emp := range []sdk.Empresa{EmpresaB, {}} { // otra empresa, y ninguna
			quien := "la empresa B"
			if emp.ID == "" {
				quien = "una transacción sin empresa"
			}
			if n := len(filas(t, e, emp, tb.Nombre)); n > 0 {
				t.Errorf("%s ve %d filas de la empresa A en %s", quien, n, tabla)
			}
			for _, sql := range []string{"UPDATE " + tabla + " SET tenant_id = tenant_id", "DELETE FROM " + tabla} {
				err := e.EnTx(emp, func(tx sdk.Tx) error {
					if n, err := tx.Ejecutar(sql); err != nil || n > 0 {
						return fmt.Errorf("afectó %d filas de la empresa A: %w", n, err)
					}
					return nil
				})
				if err != nil {
					t.Errorf("%s: %q: %v", quien, sql, err)
				}
			}
			err := e.EnTx(emp, func(tx sdk.Tx) error {
				_, err := tx.Ejecutar(fmt.Sprintf(`INSERT INTO %[1]s OVERRIDING SYSTEM VALUE SELECT * FROM jsonb_populate_record(NULL::%[1]s, $1::jsonb)`, tabla), antes[0])
				return err
			})
			var pg *pgconn.PgError
			// 42501 es el rechazo de RLS; 428C9, columnas generadas, que no se pueden copiar así.
			if !errors.As(err, &pg) || (pg.Code != "42501" && pg.Code != "428C9") {
				t.Errorf("%s pudo escribir una fila de la empresa A en %s (error: %v)", quien, tabla, err)
			}
		}
		if !slices.Equal(antes, filas(t, e, EmpresaA, tb.Nombre)) {
			t.Errorf("otra empresa cambió datos de la empresa A en %s", tabla)
		}
	}
}

var reParam = regexp.MustCompile(`\{[^}]+\}`)

func verificarPermisos(t *testing.T, e *Entorno) {
	rutas := e.servidor.Rutas(e.man.ID)
	if len(rutas) == 0 {
		t.Fatal("el módulo no registra ninguna ruta")
	}
	usados := map[string]bool{}
	for _, r := range rutas {
		usados[r.Permiso] = true
		url := reParam.ReplaceAllString(r.Ruta, "00000000-0000-7000-8000-000000000000")
		exigir := func(caso string, c Cliente, estado int) {
			t.Helper()
			if got := c.Pedir(r.Metodo, url, nil).Estado; got != estado {
				t.Errorf("%s %s %s: respondió %d, se esperaba %d", r.Metodo, r.Ruta, caso, got, estado)
			}
		}
		anonimo := e.ClienteTotal(EmpresaA)
		anonimo.acceso = nil
		exigir("sin sesión", anonimo, 401)

		var otros []string
		for p := range e.man.Permisos {
			if p != r.Permiso {
				otros = append(otros, p)
			}
		}
		exigir("con todos los permisos menos "+r.Permiso, e.Cliente(EmpresaA, otros...), 403)

		ajeno := e.ClienteTotal(EmpresaB)
		ajeno.slug = EmpresaA.Slug
		exigir("desde otra empresa", ajeno, 403)

		inactivo := e.ClienteTotal(EmpresaA)
		inactivo.acceso.Modulos = nil
		exigir("con el módulo inactivo", inactivo, 403)
	}
	for p := range e.man.Permisos {
		if !usados[p] {
			t.Logf("aviso: ninguna ruta exige %q; solo sirve si el código lo consulta con c.Puede", p)
		}
	}
}

// verificarAPIEntreEmpresas pide con la empresa B cada id que existe en la A.
func verificarAPIEntreEmpresas(t *testing.T, e *Entorno) {
	var ids []string
	for _, tb := range e.man.Tablas {
		for _, f := range filas(t, e, EmpresaA, tb.Nombre) {
			ids = append(ids, reID.FindAllString(f, -1)...)
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	b := e.ClienteTotal(EmpresaB)
	for _, r := range e.servidor.Rutas(e.man.ID) {
		if r.Metodo != "GET" && r.Metodo != "DELETE" {
			continue // las que reciben cuerpo quedan cubiertas por «aislamiento»
		}
		if !strings.Contains(r.Ruta, "{") {
			continue
		}
		for _, id := range ids {
			resp := b.Pedir(r.Metodo, reParam.ReplaceAllString(r.Ruta, id), nil)
			if resp.Estado != 404 {
				t.Errorf("%s %s con un id de otra empresa: respondió %d, se esperaba 404", r.Metodo, r.Ruta, resp.Estado)
				break
			}
		}
	}
}

var reID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// verificarTraslado exporta la empresa A a otra base y compara.
func verificarTraslado(t *testing.T, e *Entorno) {
	var ida, vuelta bytes.Buffer
	if err := anfitrion.Exportar(t.Context(), e.bd, e.man, EmpresaA, &ida); err != nil {
		t.Fatalf("exportar: %v", err)
	}
	_, nueva := crearBase(t, e.mod)
	if err := anfitrion.Importar(t.Context(), nueva, e.man, EmpresaA, bytes.NewReader(ida.Bytes())); err != nil {
		t.Fatalf("importar (¿una tabla está antes de la que referencia en modulo.yaml?): %v", err)
	}
	if err := anfitrion.Exportar(t.Context(), nueva, e.man, EmpresaA, &vuelta); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ida.Bytes(), vuelta.Bytes()) {
		t.Error("los datos cambiaron al exportar e importar la empresa")
	}
}
