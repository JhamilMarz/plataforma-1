// Package datos contiene las consultas SQL del módulo.
package datos

import (
	"plataforma/modulos/productos/dominio"
	"plataforma/sdk"
)

const (
	columnas = `id::text, sku, nombre, precio::text, creado_en`
	// coincide busca $1 en el nombre o el sku. Vacío los acepta todos.
	coincide = `($1 = '' OR strpos(lower(nombre), lower($1)) > 0 OR strpos(lower(sku), lower($1)) > 0)`
)

// Listar devuelve los productos más nuevos primero. busca filtra por nombre
// o sku; vacío los devuelve todos.
func Listar(tx sdk.Tx, cur sdk.Cursor, busca string) ([]dominio.Producto, error) {
	return sdk.Filas[dominio.Producto](tx, `
		SELECT `+columnas+` FROM productos.producto
		WHERE `+coincide+` AND ($2::uuid IS NULL OR id < $2::uuid)
		ORDER BY id DESC LIMIT $3`, busca, cur.Despues, cur.Limite+1)
}

// Contar dice cuántos productos hay con esa búsqueda.
func Contar(tx sdk.Tx, busca string) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM productos.producto WHERE `+coincide, busca)
}

// Obtener devuelve un producto.
func Obtener(tx sdk.Tx, id string) (dominio.Producto, error) {
	return sdk.Fila[dominio.Producto](tx, `SELECT `+columnas+` FROM productos.producto WHERE id = $1`, id)
}

// Insertar crea un producto.
func Insertar(tx sdk.Tx, d dominio.DatosProducto) (dominio.Producto, error) {
	p, err := sdk.Fila[dominio.Producto](tx, `
		INSERT INTO productos.producto (sku, nombre, precio, creado_por)
		VALUES ($1, $2, $3::text::numeric, $4) RETURNING `+columnas, d.SKU, d.Nombre, d.Precio, tx.UsuarioID())
	return p, traducir(err)
}

// Actualizar reemplaza los datos de un producto.
func Actualizar(tx sdk.Tx, id string, d dominio.DatosProducto) (dominio.Producto, error) {
	p, err := sdk.Fila[dominio.Producto](tx, `
		UPDATE productos.producto SET sku = $2, nombre = $3, precio = $4::text::numeric
		WHERE id = $1 RETURNING `+columnas, id, d.SKU, d.Nombre, d.Precio)
	return p, traducir(err)
}

// Eliminar borra un producto.
func Eliminar(tx sdk.Tx, id string) error {
	n, err := tx.Ejecutar(`DELETE FROM productos.producto WHERE id = $1`, id)
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}

func traducir(err error) error {
	if sdk.EsDuplicado(err, "producto_sku") {
		return sdk.ErrDatos(map[string]string{"sku": "Ya existe un producto con este SKU."})
	}
	return err
}

// Ejemplos crea datos ficticios para desarrollo y pruebas.
func Ejemplos(tx sdk.Tx) error {
	for _, d := range []dominio.DatosProducto{
		{SKU: "CAF-250", Nombre: "Café molido 250 g", Precio: "38.50"},
		{SKU: "TE-020", Nombre: "Té de coca, 20 bolsitas", Precio: "12.00"},
		{SKU: "QUI-500", Nombre: "Quinua real 500 g", Precio: "24.90"},
	} {
		if _, err := Insertar(tx, d); err != nil {
			return err
		}
	}
	return nil
}
