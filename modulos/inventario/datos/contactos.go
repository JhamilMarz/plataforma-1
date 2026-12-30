package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

const (
	saldoContacto    = `coalesce((SELECT sum(o.saldo) FROM inventario.orden o WHERE o.contacto_id = contacto.id AND o.tipo = CASE contacto.tipo WHEN 'cliente' THEN 'venta' ELSE 'compra' END AND o.saldo <> 0), 0.00)`
	columnasContacto = `id::text, nombre, documento, telefono, correo, direccion, nota, ` + saldoContacto + `::text AS saldo`
	coincideContacto = `tipo = $1 AND busca LIKE ALL ($2::text[]) AND (NOT $3 OR id IN (
		SELECT contacto_id FROM inventario.orden WHERE tipo = CASE $1 WHEN 'cliente' THEN 'venta' ELSE 'compra' END AND saldo <> 0 GROUP BY 1 HAVING sum(saldo) > 0))`
)

// Contactos devuelve los clientes o proveedores, los más nuevos primero. Con
// deben, solo los que tienen algo por pagar.
func Contactos(tx sdk.Tx, cur sdk.Cursor, tipo, busca string, deben bool) ([]dominio.Contacto, error) {
	return sdk.Filas[dominio.Contacto](tx, `
		SELECT `+columnasContacto+` FROM inventario.contacto
		WHERE `+coincideContacto+` AND ($4::uuid IS NULL OR id < $4::uuid)
		ORDER BY id DESC LIMIT $5`, tipo, dominio.Patrones(busca), deben, cur.Despues, cur.Limite+1)
}

// ContarContactos dice cuántos hay con esa búsqueda.
func ContarContactos(tx sdk.Tx, tipo, busca string, deben bool) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM inventario.contacto WHERE `+coincideContacto, tipo, dominio.Patrones(busca), deben)
}

// Contacto devuelve uno.
func Contacto(tx sdk.Tx, tipo, id string) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `SELECT `+columnasContacto+` FROM inventario.contacto WHERE id = $1 AND tipo = $2`, id, tipo)
}

// CrearContacto agrega un cliente o proveedor.
func CrearContacto(tx sdk.Tx, tipo string, d dominio.DatosContacto) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `
		INSERT INTO inventario.contacto (tipo, nombre, documento, telefono, correo, direccion, nota)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+columnasContacto, tipo, d.Nombre, d.Documento, d.Telefono, d.Correo, d.Direccion, d.Nota)
}

// ActualizarContacto reemplaza sus datos.
func ActualizarContacto(tx sdk.Tx, tipo, id string, d dominio.DatosContacto) (dominio.Contacto, error) {
	return sdk.Fila[dominio.Contacto](tx, `
		UPDATE inventario.contacto SET nombre = $3, documento = $4, telefono = $5, correo = $6, direccion = $7, nota = $8
		WHERE id = $1 AND tipo = $2 RETURNING `+columnasContacto, id, tipo, d.Nombre, d.Documento, d.Telefono, d.Correo, d.Direccion, d.Nota)
}

// EliminarContacto borra uno que no se usó en ninguna venta ni compra.
func EliminarContacto(tx sdk.Tx, tipo, id string) error {
	n, err := tx.Ejecutar(`DELETE FROM inventario.contacto WHERE id = $1 AND tipo = $2`, id, tipo)
	if sdk.EsReferencia(err, "orden_contacto") {
		return sdk.ErrConflicto("Tiene ventas o compras registradas, así que no se puede eliminar.")
	}
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

func tipoContacto(orden string) string {
	return map[string]string{dominio.Venta: "cliente", dominio.Compra: "proveedor"}[orden]
}
