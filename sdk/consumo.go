package sdk

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Topes es lo máximo que permite el plan de la empresa. nil es sin límite. Uso
// del anfitrión: un módulo no los consulta, recibe el error al llegar a uno.
type Topes struct {
	Registros   *int64 // filas guardadas, entre todos los módulos
	Movimientos *int64 // transacciones auditadas en el mes
	Espacio     *int64 // bytes en archivos
}

// Consumo es lo que usa una empresa.
type Consumo struct{ Registros, Movimientos int64 }

// MesActual es el mes al que se cargan los movimientos, en SQL.
const MesActual = `date_trunc('month', now() AT TIME ZONE 'UTC')::date`

// Quien se pasa por poco puede terminar lo que está haciendo.
func conMargen(tope int64) int64 { return tope + tope/10 }

// ErrLimite indica que la empresa llegó a un límite de su plan. Uso del anfitrión.
func ErrLimite(que string, tope int64) error {
	return &Error{Estado: 409, Codigo: "limite_plan",
		Mensaje: fmt.Sprintf("Tu empresa llegó al límite de su plan: %s %s. Puedes seguir viendo tus datos. Para agregar más, quien administra la empresa puede pedir un plan mayor.", conPuntos(tope), que)}
}

func conPuntos(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// filasNetas son las que esta conexión agregó menos las que borró en las tablas
// del módulo $3. PostgreSQL ya lleva la cuenta, también de las que se borran en
// cascada. Incluye transacciones anteriores que aún no informó, así que se lee
// al empezar y al terminar.
const filasNetas = `(SELECT coalesce(sum(pg_stat_get_xact_tuples_inserted(c.oid) - pg_stat_get_xact_tuples_deleted(c.oid)), 0)::bigint
	FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = %s AND c.relkind = 'r')`

// contar suma lo que hizo la transacción al consumo de la empresa. Va al final,
// porque desde aquí las demás escrituras de esa empresa en ese módulo esperan.
func contar(ctx context.Context, pg pgx.Tx, modulo, tenant string, antes int64, auditados int, topes Topes) error {
	var netas int64
	// Los módulos no pueden escribir en sdk.consumo: se vuelve al rol de la aplicación.
	if err := pg.QueryRow(ctx, `SELECT `+fmt.Sprintf(filasNetas, "$1")+` FROM (SELECT set_config('role', 'none', true)) x`, modulo).Scan(&netas); err != nil {
		return fmt.Errorf("contar consumo: %w", err)
	}
	netas -= antes
	movimiento := min(auditados, 1)
	if netas == 0 && movimiento == 0 {
		return nil
	}
	if _, err := pg.Exec(ctx, `
		INSERT INTO sdk.consumo AS c (tenant_id, modulo, registros, mes, movimientos) VALUES ($1, $2, greatest($3::bigint, 0), `+MesActual+`, $4)
		ON CONFLICT (tenant_id, modulo) DO UPDATE SET registros = greatest(c.registros + $3, 0), mes = excluded.mes,
		  movimientos = excluded.movimientos + CASE WHEN c.mes = excluded.mes THEN c.movimientos ELSE 0 END`,
		tenant, modulo, netas, movimiento); err != nil {
		return fmt.Errorf("contar consumo: %w", err)
	}
	// Corregir y borrar siempre se puede: solo agregar tiene límite.
	if netas <= 0 || (topes.Registros == nil && topes.Movimientos == nil) {
		return nil
	}
	c, err := LeerConsumo(ctx, pg, tenant)
	if err != nil {
		return err
	}
	if t := topes.Registros; t != nil && c.Registros > conMargen(*t) {
		return ErrLimite("registros guardados", *t)
	}
	if t := topes.Movimientos; t != nil && c.Movimientos > conMargen(*t) {
		return ErrLimite("movimientos al mes", *t)
	}
	return nil
}

// LeerConsumo suma lo que usa una empresa en todos sus módulos. Uso del anfitrión.
func LeerConsumo(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, tenant string) (c Consumo, err error) {
	err = q.QueryRow(ctx, `SELECT coalesce(sum(registros), 0)::bigint, coalesce(sum(movimientos) FILTER (WHERE mes = `+MesActual+`), 0)::bigint
		FROM sdk.consumo WHERE tenant_id = $1`, tenant).Scan(&c.Registros, &c.Movimientos)
	return c, err
}
