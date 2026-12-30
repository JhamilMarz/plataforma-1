// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// Almacenes los devuelve todos, con el principal primero.
func Almacenes(tx sdk.Tx) ([]dominio.Almacen, error) {
	return sdk.Filas[dominio.Almacen](tx, `
		SELECT id::text, nombre, principal, activo FROM inventario.almacen
		ORDER BY principal DESC, activo DESC, lower(nombre)`)
}

// asegurarPrincipal devuelve el almacén principal, y lo crea la primera vez que
// hace falta. Así una empresa empieza sin configurar nada.
func asegurarPrincipal(tx sdk.Tx) (string, error) {
	if _, err := tx.Ejecutar(`
		INSERT INTO inventario.almacen (nombre, principal)
		SELECT 'Principal', true WHERE NOT EXISTS (SELECT 1 FROM inventario.almacen WHERE principal)
		ON CONFLICT DO NOTHING`); err != nil {
		return "", err
	}
	return sdk.Valor[string](tx, `SELECT id::text FROM inventario.almacen WHERE principal`)
}

// almacenActivo comprueba el almacén elegido. Vacío es el principal.
func almacenActivo(tx sdk.Tx, id, campo string) (string, error) {
	if id == "" {
		return asegurarPrincipal(tx)
	}
	hay, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM inventario.almacen WHERE id = $1 AND activo)`, id)
	if err == nil && !hay {
		err = sdk.ErrDatos(map[string]string{campo: "Este almacén no existe o está desactivado."})
	}
	return id, err
}

// GuardarAlmacen crea uno, o modifica el de ese id.
func GuardarAlmacen(tx sdk.Tx, id string, d dominio.DatosAlmacen) (string, error) {
	// El primero que se crea a mano no reemplaza al principal que ya se usa.
	principal, err := asegurarPrincipal(tx)
	if err != nil {
		return "", err
	}
	if id == principal && !d.Principal {
		return "", sdk.ErrConflicto("Para cambiar el almacén principal, marca otro como principal.")
	}
	if id != "" && !d.Activo {
		quedan, err := sdk.Valor[bool](tx, `
			SELECT EXISTS (SELECT 1 FROM inventario.existencia WHERE almacen_id = $1 AND cantidad > 0)
			    OR EXISTS (SELECT 1 FROM inventario.orden WHERE almacen_id = $1 AND estado IN ('confirmada', 'parcial'))`, id)
		if err != nil {
			return "", err
		}
		if quedan {
			return "", sdk.ErrConflicto("Este almacén tiene productos o pedidos pendientes. Trasládalos o complétalos antes de desactivarlo.")
		}
	}
	if d.Principal {
		if _, err := tx.Ejecutar(`UPDATE inventario.almacen SET principal = false WHERE principal`); err != nil {
			return "", err
		}
	}
	if id == "" {
		id, err = sdk.Valor[string](tx, `INSERT INTO inventario.almacen (nombre, principal, activo) VALUES ($1, $2, $3) RETURNING id::text`, d.Nombre, d.Principal, d.Activo)
	} else {
		id, err = sdk.Valor[string](tx, `UPDATE inventario.almacen SET nombre = $2, principal = $3, activo = $4 WHERE id = $1 RETURNING id::text`, id, d.Nombre, d.Principal, d.Activo)
	}
	if sdk.EsDuplicado(err, "almacen_nombre") {
		return "", sdk.ErrDatos(map[string]string{"nombre": "Ya existe un almacén con este nombre."})
	}
	return id, err
}
