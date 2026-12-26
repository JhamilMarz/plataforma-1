package anfitrion

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
)

// linea es una fila exportada. El archivo tiene una por línea.
type linea struct {
	Tabla string          `json:"tabla"`
	Fila  json.RawMessage `json:"fila"`
}

type filaJSON struct{ Fila string }

// Exportar escribe todas las filas que una empresa tiene en un módulo. La
// empresa debe estar en solo lectura, para que las tablas sean coherentes.
func Exportar(ctx context.Context, bd *pgxpool.Pool, man sdk.Manifiesto, e sdk.Empresa, w io.Writer) error {
	b := bufio.NewWriter(w)
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	err := sdk.EnTx(ctx, bd, man.ID, e, sdk.Usuario{}, func(tx sdk.Tx) error {
		for _, t := range man.Tablas {
			filas, err := sdk.Filas[filaJSON](tx, fmt.Sprintf(`SELECT to_jsonb(t)::text AS fila FROM %s.%s t ORDER BY 1`, man.ID, t.Nombre))
			if err != nil {
				return err
			}
			for _, f := range filas {
				if err := enc.Encode(linea{t.Nombre, json.RawMessage(f.Fila)}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return errors.Join(err, b.Flush())
}

// Importar carga lo que escribió Exportar, todo o nada.
func Importar(ctx context.Context, bd *pgxpool.Pool, man sdk.Manifiesto, e sdk.Empresa, r io.Reader) error {
	return sdk.EnTx(ctx, bd, man.ID, e, sdk.Usuario{}, func(tx sdk.Tx) error {
		insertar := map[string]string{}
		for _, t := range man.Tablas {
			// Las columnas generadas se vuelven a calcular solas.
			cols, err := sdk.Valor[string](tx, `
				SELECT string_agg(quote_ident(attname), ', ' ORDER BY attnum) FROM pg_attribute
				WHERE attrelid = $1::text::regclass AND attnum > 0 AND NOT attisdropped AND attgenerated = ''`,
				man.ID+"."+t.Nombre)
			if err != nil {
				return err
			}
			insertar[t.Nombre] = fmt.Sprintf(
				`INSERT INTO %[1]s.%[2]s (%[3]s) OVERRIDING SYSTEM VALUE SELECT %[3]s FROM jsonb_populate_record(NULL::%[1]s.%[2]s, $1::jsonb)`,
				man.ID, t.Nombre, cols)
		}
		dec := json.NewDecoder(r)
		for {
			var l linea
			if err := dec.Decode(&l); errors.Is(err, io.EOF) {
				return nil
			} else if err != nil {
				return err
			}
			sql, ok := insertar[l.Tabla]
			if !ok {
				return fmt.Errorf("la tabla %q no está en modulo.yaml", l.Tabla)
			}
			if _, err := tx.Ejecutar(sql, string(l.Fila)); err != nil {
				return fmt.Errorf("importar %s: %w", l.Tabla, err)
			}
		}
	})
}
