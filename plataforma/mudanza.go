package plataforma

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"plataforma/plataforma/keycloak"
)

// TraerCuentas copia a Keycloak las cuentas de Rauthy, con su contraseña. Lee
// la base de Rauthy y no la cambia, así que se puede volver atrás. Repetirlo
// solo trae las que faltan. Pasos en docs/despliegue.md
//
// Las passkeys no se pueden copiar: sinClave cuenta a quienes solo tienen una.
// Quien entra con Google no tiene cuenta aquí y no nota el cambio.
func (p *Plataforma) TraerCuentas(ctx context.Context, urlRauthy string) (traidas, sinClave int, err error) {
	destino, ok := p.cuentas.(*keycloak.Cuentas)
	if !ok {
		return 0, 0, errors.New("primero cambia IDENTIDAD a keycloak")
	}
	origen, err := pgx.Connect(ctx, urlRauthy)
	if err != nil {
		return 0, 0, errors.New("no se pudo abrir la base de Rauthy")
	}
	defer origen.Close(ctx)
	claves := map[string]string{} // id en Rauthy: huella de la contraseña
	filas, err := origen.Query(ctx, `SELECT id, coalesce(password, '') FROM users`)
	if err != nil {
		return 0, 0, err
	}
	var id, clave string
	if _, err := pgx.ForEachRow(filas, []any{&id, &clave}, func() error { claves[id] = clave; return nil }); err != nil {
		return 0, 0, err
	}

	type persona struct{ ID, Correo, Nombre, Sujeto string }
	filas, err = p.bd.Query(ctx, `SELECT u.id::text, u.correo, u.nombre, i.sujeto
		FROM plataforma.usuario u JOIN plataforma.identidad i ON i.usuario_id = u.id
		WHERE NOT EXISTS (SELECT FROM plataforma.identidad k WHERE k.usuario_id = u.id AND k.emisor = $1)
		ORDER BY u.id`, p.ingreso.emisor)
	if err != nil {
		return 0, 0, err
	}
	personas, err := pgx.CollectRows(filas, pgx.RowToStructByPos[persona])
	if err != nil {
		return 0, 0, err
	}
	for _, x := range personas {
		clave, esta := claves[x.Sujeto]
		switch {
		case !esta: // de Google
			continue
		case clave == "":
			sinClave++
			continue
		}
		cuenta, err := destino.Importar(ctx, x.Correo, x.Nombre, clave)
		if err == nil {
			_, err = p.bd.Exec(ctx, `INSERT INTO plataforma.identidad (emisor, sujeto, usuario_id) VALUES ($1, $2, $3)`, p.ingreso.emisor, cuenta, x.ID)
		}
		if err != nil {
			return traidas, sinClave, fmt.Errorf("se detuvo en la persona %s: %w", x.ID, err)
		}
		traidas++
	}
	return traidas, sinClave, nil
}
