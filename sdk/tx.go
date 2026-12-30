package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Tx es una transacción limitada a la empresa actual. PostgreSQL solo
// muestra y acepta filas de esa empresa.
type Tx struct {
	ctx     context.Context
	pg      pgx.Tx
	modulo  string
	usuario *Usuario
	// auditados cuenta los cambios registrados: con alguno, es un movimiento.
	auditados *int
}

// Ejecutar corre una sentencia y devuelve la cantidad de filas afectadas.
func (t Tx) Ejecutar(sql string, args ...any) (int64, error) {
	r, err := t.pg.Exec(t.ctx, sql, args...)
	return r.RowsAffected(), err
}

// Auditar registra un cambio en la misma transacción. En detalle van nombres
// de campos o cantidades, nunca datos personales. Puede ser nil.
func (t Tx) Auditar(accion, objeto string, detalle map[string]any) error {
	if detalle == nil {
		detalle = map[string]any{}
	}
	d, err := json.Marshal(detalle)
	if err != nil {
		return err
	}
	_, err = t.pg.Exec(t.ctx,
		`INSERT INTO sdk.auditoria (usuario_id, modulo, accion, objeto, detalle) VALUES ($1, $2, $3, $4, $5::jsonb)`,
		t.usuario.ID, t.modulo, accion, objeto, string(d))
	*t.auditados++
	return err
}

// UsuarioID es el usuario que hace el cambio, para columnas como creado_por.
func (t Tx) UsuarioID() string { return t.usuario.ID }

// Filas devuelve todas las filas como []T. Las columnas se asocian por nombre
// (creado_en -> CreadoEn) y deben coincidir con los campos de T.
func Filas[T any](t Tx, sql string, args ...any) ([]T, error) {
	filas, err := t.pg.Query(t.ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	r, err := pgx.CollectRows(filas, pgx.RowToStructByName[T])
	if r == nil {
		r = []T{}
	}
	return r, err
}

// Fila devuelve una fila como T. Si no hay ninguna devuelve ErrNoEncontrado.
func Fila[T any](t Tx, sql string, args ...any) (T, error) {
	return una(t, pgx.RowToStructByName[T], sql, args)
}

// Valor devuelve la única columna de una fila, por ejemplo un count(*).
func Valor[T any](t Tx, sql string, args ...any) (T, error) {
	return una(t, pgx.RowTo[T], sql, args)
}

func una[T any](t Tx, f pgx.RowToFunc[T], sql string, args []any) (T, error) {
	var cero T
	filas, err := t.pg.Query(t.ctx, sql, args...)
	if err != nil {
		return cero, err
	}
	r, err := pgx.CollectOneRow(filas, f)
	if errors.Is(err, pgx.ErrNoRows) {
		return cero, ErrNoEncontrado()
	}
	return r, err
}

// EnTx abre una transacción con el rol del módulo y la empresa fijada, y la
// confirma si f no falla. La usa el anfitrión; los módulos usan Ctx.Tx.
func EnTx(ctx context.Context, bd Conexion, modulo string, empresa Empresa, u Usuario, f func(Tx) error) error {
	return enTx(ctx, bd, modulo, empresa, u, &Topes{}, f)
}

// enTx además cuenta lo que la transacción agrega y no deja pasar los topes.
// Con topes nil no cuenta nada, para las que solo leen.
func enTx(ctx context.Context, bd Conexion, modulo string, empresa Empresa, u Usuario, topes *Topes, f func(Tx) error) error {
	return pgx.BeginFunc(ctx, bd, func(pg pgx.Tx) error {
		antes, args := int64(0), []any{"mod_" + modulo, empresa.ID}
		cuenta := "0::bigint"
		if topes != nil {
			cuenta, args = fmt.Sprintf(filasNetas, "$3"), append(args, modulo)
		}
		if err := pg.QueryRow(ctx, `SELECT `+cuenta+` FROM (SELECT set_config('role', $1, true), set_config('plataforma.tenant_id', $2, true)) x`, args...).Scan(&antes); err != nil {
			return fmt.Errorf("fijar empresa: %w", err)
		}
		auditados := 0
		if err := f(Tx{ctx: ctx, pg: pg, modulo: modulo, usuario: &u, auditados: &auditados}); err != nil || topes == nil {
			return err
		}
		return contar(ctx, pg, modulo, empresa.ID, antes, auditados, *topes)
	})
}

// Conexion es el grupo de conexiones a PostgreSQL. Uso del anfitrión.
type Conexion interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}
