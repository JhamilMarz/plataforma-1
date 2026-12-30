package conformidad

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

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
	for _, sql := range []string{`SELECT 1 FROM sdk.auditoria`, `SELECT 1 FROM sdk.migracion`, `DELETE FROM sdk.auditoria`, `UPDATE sdk.consumo SET registros = 0`,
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

// consumo lee lo que la plataforma contó de una empresa.
func (e *Entorno) consumo(empresa sdk.Empresa) sdk.Consumo {
	e.t.Helper()
	c, err := sdk.LeerConsumo(e.t.Context(), e.bd, empresa.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

func TestConsumoYTopes(t *testing.T) {
	// Cada petición agrega ?n filas auditadas, o corrige o borra una.
	ejecutar := func(sql string) sdk.Handler {
		return func(c *sdk.Ctx) error {
			return c.Tx(func(tx sdk.Tx) error {
				if _, err := tx.Ejecutar(sql, c.Consulta("n")); err != nil {
					return err
				}
				return errors.Join(tx.Auditar("cosa.cambiada", "", nil), tx.Auditar("cosa.cambiada", "", nil), c.Vacio())
			})
		}
	}
	e := Preparar(t, falso{sql: tablaBuena, rutas: func(r sdk.Router) {
		r.Post("/", "falso.ver", ejecutar(`INSERT INTO falso.cosa (nombre) SELECT 'x' FROM generate_series(1, $1::text::int)`))
		r.Put("/", "falso.ver", ejecutar(`UPDATE falso.cosa SET nombre = $1`))
		r.Delete("/", "falso.ver", ejecutar(`DELETE FROM falso.cosa WHERE id IN (SELECT id FROM falso.cosa LIMIT $1::text::int)`))
		r.Get("/", "falso.ver", func(c *sdk.Ctx) error {
			return c.Tx(func(tx sdk.Tx) error { return c.JSON(200, 1) })
		})
	}})
	a := e.ClienteTotal(EmpresaA)
	registros, movimientos := int64(10), int64(1000)
	a.acceso.Topes = sdk.Topes{Registros: &registros, Movimientos: &movimientos}
	espera := func(r, m int64) {
		t.Helper()
		if c := e.consumo(EmpresaA); c != (sdk.Consumo{Registros: r, Movimientos: m}) {
			t.Fatalf("consumo %+v, se esperaba %d y %d", c, r, m)
		}
	}
	// Seguidas y en la misma conexión: una no debe contar lo de la anterior.
	for range 3 {
		a.Pedir("POST", "/?n=3", nil).Exigir(204)
	}
	espera(9, 3)
	a.Pedir("GET", "/", nil).Exigir(200)
	espera(9, 3)
	a.Pedir("POST", "/?n=2", nil).Exigir(204) // 11: dentro del margen
	if r := a.Pedir("POST", "/?n=1", nil).Exigir(409); !strings.Contains(string(r.Cuerpo), "limite_plan") {
		t.Errorf("respuesta inesperada: %s", r.Cuerpo)
	}
	espera(11, 4)
	a.Pedir("PUT", "/?n=y", nil).Exigir(204) // corregir siempre se puede
	a.Pedir("DELETE", "/?n=5", nil).Exigir(204)
	espera(6, 6)
	movimientos = 5
	a.Pedir("POST", "/?n=1", nil).Exigir(409)
	espera(6, 6)
	e.ClienteTotal(EmpresaB).Pedir("POST", "/?n=20", nil).Exigir(204) // cada empresa lleva su cuenta

	// Un mes nuevo empieza de cero, y volver a migrar corrige una cuenta errada.
	if _, err := e.dueno.Exec(t.Context(), `UPDATE sdk.consumo SET mes = mes - interval '1 month', registros = 99`); err != nil {
		t.Fatal(err)
	}
	espera(99, 0)
	url := conBase(t, os.Getenv("BD_MIGRADOR_URL"), e.dueno.Config().ConnConfig.Database)
	if err := anfitrion.Migrar(t.Context(), url, e.mod); err != nil {
		t.Fatal(err)
	}
	espera(6, 0)
	a.Pedir("POST", "/?n=1", nil).Exigir(204)
	espera(7, 1)

	// Con el plan vencido solo se puede ver.
	a.acceso.VenceEn = time.Now().Add(-time.Minute)
	a.Pedir("GET", "/", nil).Exigir(200)
	if r := a.Pedir("DELETE", "/?n=1", nil).Exigir(403); !strings.Contains(string(r.Cuerpo), "plan_vencido") {
		t.Errorf("respuesta inesperada: %s", r.Cuerpo)
	}
}

func TestConsumoConPeticionesALaVez(t *testing.T) {
	e := Preparar(t, falso{sql: tablaBuena})
	var grupo sync.WaitGroup
	for range 40 {
		grupo.Go(func() {
			if err := e.EnTx(EmpresaA, func(tx sdk.Tx) error {
				_, err := tx.Ejecutar(`INSERT INTO falso.cosa (nombre) VALUES ('x'), ('y')`)
				return errors.Join(err, tx.Auditar("cosa.creada", "", nil))
			}); err != nil {
				t.Error(err)
			}
		})
	}
	grupo.Wait()
	if c := e.consumo(EmpresaA); c != (sdk.Consumo{Registros: 80, Movimientos: 40}) {
		t.Errorf("consumo %+v", c)
	}
}
