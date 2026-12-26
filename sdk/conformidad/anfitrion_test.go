package conformidad

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

func TestRutaSinPermisoDeclaradoNoArranca(t *testing.T) {
	e := Preparar(t, falso{sql: tablaBuena})
	for _, permiso := range []string{"", "falso.borrar"} {
		m := falso{sql: tablaBuena, rutas: func(r sdk.Router) { r.Get("/", permiso, nil) }}
		if _, err := anfitrion.Nuevo(t.Context(), e.bd, identidadFija{}, anfitrion.Opciones{}, m); err == nil {
			t.Errorf("arrancó con una ruta que exige %q", permiso)
		}
	}
}

func TestRolQueSaltaRLSNoArranca(t *testing.T) {
	e := Preparar(t, falso{sql: tablaBuena})
	if _, err := anfitrion.Nuevo(t.Context(), e.dueno, identidadFija{}, anfitrion.Opciones{}); err == nil {
		t.Error("arrancó con un rol que se salta RLS")
	}
}

func TestErroresYTransacciones(t *testing.T) {
	insertar := func(tx sdk.Tx) error {
		_, err := tx.Ejecutar(`INSERT INTO falso.cosa (nombre) VALUES ('x')`)
		return err
	}
	e := Preparar(t, falso{sql: tablaBuena, rutas: func(r sdk.Router) {
		// Responde dentro de la transacción y luego falla: nada debe salir.
		r.Post("/falla", "falso.ver", func(c *sdk.Ctx) error {
			return c.Tx(func(tx sdk.Tx) error {
				return errors.Join(insertar(tx), c.JSON(201, "creado"), errors.New("secreto interno"))
			})
		})
		r.Get("/panico", "falso.ver", func(*sdk.Ctx) error { panic("secreto interno") })
		r.Get("/mudo", "falso.ver", func(*sdk.Ctx) error { return nil })
		r.Get("/contar", "falso.ver", func(c *sdk.Ctx) error {
			return c.Tx(func(tx sdk.Tx) error {
				n, err := sdk.Valor[int](tx, `SELECT count(*) FROM falso.cosa`)
				return errors.Join(err, c.JSON(200, n))
			})
		})
	}})
	c := e.ClienteTotal(EmpresaA)
	for ruta, metodo := range map[string]string{"/falla": "POST", "/panico": "GET", "/mudo": "GET"} {
		if r := c.Pedir(metodo, ruta, nil).Exigir(500); strings.Contains(string(r.Cuerpo), "secreto") {
			t.Errorf("%s muestra detalles internos: %s", ruta, r.Cuerpo)
		}
	}
	if r := c.Pedir("GET", "/contar", nil).Exigir(200); string(r.Cuerpo) != "0" {
		t.Errorf("quedaron %s filas de una transacción fallida", r.Cuerpo)
	}
	c.Pedir("GET", "//contar", nil).Exigir(404)
	c.Pedir("GET", "/../falso/contar", nil).Exigir(404)
}

func TestModuloNoLeeOtrosEsquemas(t *testing.T) {
	e := Preparar(t, falso{sql: tablaBuena})
	for _, sql := range []string{`SELECT 1 FROM sdk.auditoria`, `SELECT 1 FROM sdk.migracion`, `DELETE FROM sdk.auditoria`,
		`TRUNCATE falso.cosa`, `CREATE TABLE falso.nueva (id int)`, `ALTER TABLE falso.cosa DISABLE ROW LEVEL SECURITY`} {
		if err := e.EnTx(EmpresaA, func(tx sdk.Tx) error { _, err := tx.Ejecutar(sql); return err }); err == nil {
			t.Errorf("el módulo pudo ejecutar %q", sql)
		}
	}
}

// Una conexión reutilizada no conserva la empresa ni el rol anterior.
func TestEmpresaNoPasaALaSiguienteTransaccion(t *testing.T) {
	e := Preparar(t, falso{sql: tablaBuena})
	cfg := e.bd.Config()
	cfg.MaxConns = 1
	una, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer una.Close()
	if err := sdk.EnTx(t.Context(), una, "falso", EmpresaA, usuario, func(sdk.Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var libre bool
	if err := una.QueryRow(t.Context(), `SELECT coalesce(current_setting('plataforma.tenant_id', true), '') = '' AND current_user = 'plataforma_app'`).Scan(&libre); err != nil || !libre {
		t.Errorf("la conexión conservó la empresa o el rol: %v", err)
	}
}

func TestMigracionModificadaSeRechaza(t *testing.T) {
	Preparar(t, falso{sql: tablaBuena}) // carga .env.test
	dueno, _ := crearBase(t, falso{sql: tablaBuena})
	url := conBase(t, os.Getenv("BD_MIGRADOR_URL"), dueno.Config().ConnConfig.Database)
	if err := anfitrion.Migrar(t.Context(), url, falso{sql: tablaBuena}); err != nil {
		t.Errorf("volver a migrar debe ser inofensivo: %v", err)
	}
	if err := anfitrion.Migrar(t.Context(), url, falso{sql: tablaBuena + "-- cambio"}); err == nil {
		t.Error("aceptó una migración ya aplicada con otro contenido")
	}
}
