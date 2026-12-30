package datos

import (
	"fmt"

	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

const columnas = `a.id::text, a.sku, a.nombre, a.codigo, a.categoria, a.unidad, a.precio::text, trim_scale(a.costo)::text AS costo,
	trim_scale(a.minimo)::text AS minimo, trim_scale(a.existencia)::text AS existencia, a.activo, a.imagen::text, a.variante`

// Filtro de la lista de productos.
type Filtro struct {
	Busca, Categoria string
	// Vista es "" (activos), "reponer", "agotados" o "inactivos".
	Vista string
}

// donde usa $1, los patrones, y $2, la categoría. Cada vista se escribe aparte
// para que PostgreSQL pueda usar su índice.
func (f Filtro) donde() string {
	vista := map[string]string{
		"reponer":   `a.activo AND a.minimo > 0 AND a.existencia <= a.minimo`,
		"agotados":  `a.activo AND a.existencia = 0`,
		"inactivos": `NOT a.activo`,
	}[f.Vista]
	if vista == "" {
		vista = `a.activo`
	}
	return vista + ` AND a.busca LIKE ALL ($1::text[]) AND ($2 = '' OR a.categoria = $2)`
}

// Listar devuelve los productos más nuevos primero.
func Listar(tx sdk.Tx, cur sdk.Cursor, f Filtro) ([]dominio.Articulo, error) {
	return sdk.Filas[dominio.Articulo](tx, `
		SELECT `+columnas+` FROM inventario.articulo a
		WHERE `+f.donde()+` AND ($3::uuid IS NULL OR a.id < $3::uuid)
		ORDER BY a.id DESC LIMIT $4`, dominio.Patrones(f.Busca), f.Categoria, cur.Despues, cur.Limite+1)
}

// Contar dice cuántos productos tiene la lista.
func Contar(tx sdk.Tx, f Filtro) (int, error) {
	return sdk.Valor[int](tx, `SELECT count(*) FROM inventario.articulo a WHERE `+f.donde(), dominio.Patrones(f.Busca), f.Categoria)
}

// Categorias devuelve las que ya se usan.
func Categorias(tx sdk.Tx) ([]string, error) {
	type fila struct{ Categoria string }
	fs, err := sdk.Filas[fila](tx, `SELECT DISTINCT categoria FROM inventario.articulo WHERE categoria <> '' ORDER BY 1 LIMIT 500`)
	cs := []string{}
	for _, f := range fs {
		cs = append(cs, f.Categoria)
	}
	return cs, err
}

// Pendiente de entregar o de recibir de un producto a.
func pendiente(tipo string) string {
	return `coalesce((SELECT sum(l.cantidad - l.hecho) FROM inventario.orden_linea l JOIN inventario.orden o ON o.id = l.orden_id
		WHERE l.articulo_id = a.id AND l.hecho < l.cantidad AND o.tipo = '` + tipo + `' AND o.estado IN ('confirmada', 'parcial')), 0)`
}

const encontrado = `a.id::text, a.sku, a.nombre, a.codigo, a.unidad, a.precio::text, trim_scale(a.costo)::text AS costo, trim_scale(a.existencia)::text AS existencia, a.imagen::text`

// Buscar es para elegir un producto. Un SKU o código de barras exacto va
// primero, para que funcione con un lector.
// Sin texto devuelve lo más vendido del último mes, y completa con lo más nuevo.
func Buscar(tx sdk.Tx, texto string) ([]dominio.Encontrado, error) {
	if texto == "" {
		return sdk.Filas[dominio.Encontrado](tx, `
			WITH v AS (SELECT articulo_id, count(*) AS veces FROM inventario.movimiento
			  WHERE tipo IN ('venta', 'devolucion_venta') AND fecha > current_date - 30 GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 20),
			a AS (
			  (SELECT v.veces, x.* FROM v JOIN inventario.articulo x ON x.id = v.articulo_id WHERE x.activo)
			  UNION ALL
			  (SELECT 0, * FROM inventario.articulo WHERE activo AND id NOT IN (SELECT articulo_id FROM v) ORDER BY id DESC LIMIT 20))
			SELECT `+encontrado+`, trim_scale(a.existencia - `+pendiente("venta")+`)::text AS disponible
			FROM a ORDER BY a.veces DESC, a.id DESC LIMIT 20`)
	}
	return sdk.Filas[dominio.Encontrado](tx, `
		WITH a AS (
		  (SELECT 0 AS orden, * FROM inventario.articulo WHERE activo AND $2 <> '' AND (sku = upper($2) OR codigo = $2) LIMIT 2)
		  UNION ALL
		  (SELECT 1, * FROM inventario.articulo WHERE activo AND NOT ($2 <> '' AND (sku = upper($2) OR codigo = $2))
		     AND busca LIKE ALL ($1::text[]) ORDER BY id DESC LIMIT 20)
		)
		SELECT `+encontrado+`, trim_scale(a.existencia - `+pendiente("venta")+`)::text AS disponible
		FROM a ORDER BY a.orden, a.nombre LIMIT 20`, dominio.Patrones(texto), texto)
}

// PorReponer devuelve hasta 200 productos bajo su mínimo y cuánto comprar para
// llegar al doble, contando lo que ya viene y lo que ya está vendido.
func PorReponer(tx sdk.Tx) ([]dominio.Sugerencia, error) {
	return sdk.Filas[dominio.Sugerencia](tx, `
		SELECT id, sku, nombre, codigo, unidad, precio, costo, existencia, imagen, disponible, por_llegar, trim_scale(greatest(meta - disponible::numeric - por_llegar::numeric, 0))::text AS comprar FROM (
		  SELECT `+encontrado+`, trim_scale(a.existencia - `+pendiente("venta")+`)::text AS disponible,
		    trim_scale(`+pendiente("compra")+`)::text AS por_llegar, a.minimo * 2 AS meta
		  FROM inventario.articulo a WHERE a.activo AND a.minimo > 0 AND a.existencia <= a.minimo
		  ORDER BY a.id DESC LIMIT 200) x ORDER BY nombre`)
}

// Obtener devuelve la ficha de un producto.
func Obtener(tx sdk.Tx, id string) (dominio.Ficha, error) {
	var f dominio.Ficha
	var err error
	if f.Articulo, err = sdk.Fila[dominio.Articulo](tx, `SELECT `+columnas+` FROM inventario.articulo a WHERE a.id = $1`, id); err != nil {
		return f, err
	}
	if f.Variantes, err = sdk.Filas[dominio.Variante](tx, `
		SELECT v.id::text, v.variante, trim_scale(v.existencia)::text AS existencia, v.unidad, v.precio::text
		FROM inventario.articulo a JOIN inventario.articulo v ON v.grupo_id = a.grupo_id AND v.id <> a.id
		WHERE a.id = $1 ORDER BY v.id LIMIT 500`, id); err != nil {
		return f, err
	}
	type pendientes struct{ PorSalir, PorLlegar, Disponible string }
	p, err := sdk.Fila[pendientes](tx, `
		SELECT trim_scale(s)::text AS por_salir, trim_scale(l)::text AS por_llegar, trim_scale(e - s)::text AS disponible
		FROM (SELECT `+pendiente("venta")+` AS s, `+pendiente("compra")+` AS l, a.existencia AS e FROM inventario.articulo a WHERE a.id = $1) x`, id)
	if err != nil {
		return f, err
	}
	f.PorSalir, f.PorLlegar, f.Disponible = p.PorSalir, p.PorLlegar, p.Disponible
	f.Almacenes, err = sdk.Filas[dominio.Existencia](tx, `
		SELECT w.id::text AS almacen_id, w.nombre AS almacen, trim_scale(coalesce(e.cantidad, 0))::text AS cantidad, w.activo
		FROM inventario.almacen w LEFT JOIN inventario.existencia e ON e.almacen_id = w.id AND e.articulo_id = $1
		WHERE w.activo OR e.cantidad > 0 ORDER BY w.principal DESC, lower(w.nombre)`, id)
	return f, err
}

// siguiente reserva n números de una serie y devuelve el último.
func siguiente(tx sdk.Tx, serie string, n int) (int, error) {
	return sdk.Valor[int](tx, `
		INSERT INTO inventario.numeracion AS s (serie, ultimo) VALUES ($1, $2)
		ON CONFLICT (tenant_id, serie) DO UPDATE SET ultimo = s.ultimo + excluded.ultimo RETURNING ultimo`, serie, n)
}

// skusLibres numera productos sin SKU: P-00001, P-00002...
func skusLibres(tx sdk.Tx, n int) ([]string, error) {
	type fila struct{ SKU string }
	var libres []string
	for len(libres) < n {
		faltan := n - len(libres)
		ultimo, err := siguiente(tx, "articulo", faltan)
		if err != nil {
			return nil, err
		}
		var propuestos []string
		for i := ultimo - faltan + 1; i <= ultimo; i++ {
			propuestos = append(propuestos, fmt.Sprintf("P-%05d", i))
		}
		fs, err := sdk.Filas[fila](tx, `
			SELECT s AS sku FROM unnest($1::text[]) s WHERE NOT EXISTS (SELECT 1 FROM inventario.articulo a WHERE a.sku = s) ORDER BY 1`, propuestos)
		if err != nil {
			return nil, err
		}
		for _, f := range fs {
			libres = append(libres, f.SKU)
		}
	}
	return libres, nil
}

func comprobarMaximo(tx sdk.Tx, nuevos int) error {
	n, err := sdk.Valor[int](tx, `SELECT count(*) FROM inventario.articulo`)
	if err == nil && n+nuevos > dominio.MaximoArticulos {
		err = sdk.ErrConflicto("Llegaste al máximo de 100.000 productos. Elimina los que no uses para agregar más.")
	}
	return err
}

// Crear agrega un producto, con lo que ya hay de él en el almacén principal.
func Crear(tx sdk.Tx, d dominio.DatosArticulo, fecha, quien string) (string, error) {
	if err := comprobarMaximo(tx, 1); err != nil {
		return "", err
	}
	if d.SKU == "" {
		s, err := skusLibres(tx, 1)
		if err != nil {
			return "", err
		}
		d.SKU = s[0]
	}
	id, err := sdk.Valor[string](tx, `
		INSERT INTO inventario.articulo (sku, nombre, codigo, categoria, unidad, precio, costo, minimo, activo, creado_por)
		VALUES ($1, $2, $3, $4, $5, $6::text::numeric, $7::text::numeric, $8::text::numeric, $9, $10) RETURNING id::text`,
		d.SKU, d.Nombre, d.Codigo, d.Categoria, d.Unidad, d.Precio, d.Costo, d.Minimo, d.Activo, tx.UsuarioID())
	if err != nil {
		return "", traducir(err)
	}
	return id, iniciales(tx, []inicial{{id, d.Existencia, d.Costo}}, fecha, quien)
}

// CrearVariantes agrega un producto por cada talla o color, y devuelve el
// primero. El SKU de cada uno es el del grupo con un número.
func CrearVariantes(tx sdk.Tx, d dominio.DatosArticulo, fecha, quien string) (string, error) {
	n := len(d.Variantes)
	if err := comprobarMaximo(tx, n); err != nil {
		return "", err
	}
	if d.SKU == "" {
		s, err := skusLibres(tx, 1)
		if err != nil {
			return "", err
		}
		d.SKU = s[0]
	}
	var nombres []string
	for _, v := range d.Variantes {
		nombres = append(nombres, v.Nombre)
	}
	type fila struct{ ID string }
	fs, err := sdk.Filas[fila](tx, `
		WITH g AS (SELECT uuidv7() AS id), n AS (
		  INSERT INTO inventario.articulo (sku, nombre, variante, grupo_id, categoria, unidad, precio, costo, minimo, activo, creado_por)
		  SELECT $1 || '-' || v.n, $2 || ' / ' || v.nombre, v.nombre, g.id, $3, $4, $5::text::numeric, $6::text::numeric, $7::text::numeric, $8, $9
		  FROM g, unnest($10::text[]) WITH ORDINALITY AS v(nombre, n) ORDER BY v.n RETURNING id)
		SELECT id::text FROM n ORDER BY id`,
		d.SKU, d.Nombre, d.Categoria, d.Unidad, d.Precio, d.Costo, d.Minimo, d.Activo, tx.UsuarioID(), nombres)
	if err != nil {
		return "", traducir(err)
	}
	var is []inicial
	for i, f := range fs {
		is = append(is, inicial{f.ID, d.Variantes[i].Existencia, d.Costo})
	}
	return fs[0].ID, iniciales(tx, is, fecha, quien)
}

type inicial struct{ articulo, cantidad, costo string }

func iniciales(tx sdk.Tx, is []inicial, fecha, quien string) error {
	almacen, err := asegurarPrincipal(tx)
	if err != nil {
		return err
	}
	var cs []cambio
	for _, i := range is {
		if !dominio.EsCero(i.cantidad) {
			cs = append(cs, cambio{articulo: i.articulo, almacen: almacen, cantidad: i.cantidad, costo: &i.costo})
		}
	}
	return mover(tx, origen{tipo: "inicial", fecha: fecha, quien: quien}, cs)
}

// Actualizar cambia los datos de un producto, no sus existencias. Con costo nil
// lo deja igual.
func Actualizar(tx sdk.Tx, id string, d dominio.DatosArticulo, costo *string) error {
	n, err := tx.Ejecutar(`
		UPDATE inventario.articulo SET sku = coalesce(nullif($2, ''), sku), nombre = $3, codigo = $4, categoria = $5, unidad = $6,
		  precio = $7::text::numeric, costo = coalesce($8::text::numeric, costo), minimo = $9::text::numeric, activo = $10
		WHERE id = $1`, id, d.SKU, d.Nombre, d.Codigo, d.Categoria, d.Unidad, d.Precio, costo, d.Minimo, d.Activo)
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	return traducir(err)
}

// Eliminar borra un producto que nunca se usó. Devuelve su imagen, si tenía.
func Eliminar(tx sdk.Tx, id string) (*string, error) {
	if err := bloquear(tx, []string{id}); err != nil {
		return nil, err
	}
	type estado struct {
		Imagen *string
		Usado  bool
	}
	e, err := sdk.Fila[estado](tx, `
		SELECT a.imagen::text, EXISTS (SELECT 1 FROM inventario.movimiento WHERE articulo_id = a.id AND tipo <> 'inicial')
		  OR EXISTS (SELECT 1 FROM inventario.orden_linea WHERE articulo_id = a.id) AS usado
		FROM inventario.articulo a WHERE a.id = $1`, id)
	if err != nil {
		return nil, err
	}
	if e.Usado {
		return nil, sdk.ErrConflicto("Este producto ya tiene ventas, compras o ajustes. Desactívalo para que deje de aparecer sin perder su historial.")
	}
	for _, sql := range []string{
		`DELETE FROM inventario.movimiento WHERE articulo_id = $1`,
		`DELETE FROM inventario.existencia WHERE articulo_id = $1`,
		`DELETE FROM inventario.articulo WHERE id = $1`,
	} {
		if _, err := tx.Ejecutar(sql, id); err != nil {
			return nil, err
		}
	}
	return e.Imagen, nil
}

// CambiarImagen guarda la nueva, o la quita con nil, y devuelve la anterior.
func CambiarImagen(tx sdk.Tx, id string, imagen *string, bytes int64) (*string, error) {
	anterior, err := sdk.Valor[*string](tx, `SELECT imagen::text FROM inventario.articulo WHERE id = $1 FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	_, err = tx.Ejecutar(`UPDATE inventario.articulo SET imagen = $2::text::uuid, imagen_bytes = $3 WHERE id = $1`, id, imagen, bytes)
	return anterior, err
}

// PorSKU busca los productos de una lista de SKU o códigos de barras.
func PorSKU(tx sdk.Tx, skus []string) ([]dominio.PorSKU, error) {
	return sdk.Filas[dominio.PorSKU](tx, `
		SELECT DISTINCT ON (b.sku) b.sku, a.id::text, a.imagen IS NOT NULL AS tiene_imagen
		FROM unnest($1::text[]) AS b(sku)
		JOIN inventario.articulo a ON a.sku = upper(b.sku) OR (a.codigo = b.sku AND a.codigo <> '')
		ORDER BY b.sku, (a.sku = upper(b.sku)) DESC`, skus)
}

func traducir(err error) error {
	if sdk.EsDuplicado(err, "articulo_sku") {
		return sdk.ErrDatos(map[string]string{"sku": "Ya existe un producto con este SKU."})
	}
	if sdk.EsDuplicado(err, "articulo_codigo") {
		return sdk.ErrDatos(map[string]string{"codigo": "Otro producto ya usa este código de barras."})
	}
	return err
}
