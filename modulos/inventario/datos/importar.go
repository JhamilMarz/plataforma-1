package datos

import (
	"encoding/json"
	"slices"
	"strings"

	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// filaLista es una fila revisada. Un campo nil no se cambia en un producto que
// ya existe.
type filaLista struct {
	n     int
	datos dominio.DatosArticulo

	ID        string  `json:"id"`
	Nombre    *string `json:"nombre"`
	Codigo    *string `json:"codigo"`
	Categoria *string `json:"categoria"`
	Unidad    *string `json:"unidad"`
	Precio    *string `json:"precio"`
	Costo     *string `json:"costo"`
	Minimo    *string `json:"minimo"`
}

// Importar crea o actualiza una parte del archivo. Una fila con errores se
// informa y no detiene a las demás. Repetir una parte no duplica productos: se
// reconocen por SKU, por código de barras o, si no traen ninguno, por nombre.
func Importar(tx sdk.Tx, d dominio.Importacion, quien string) (dominio.ResultadoImportacion, error) {
	r := dominio.ResultadoImportacion{Errores: []dominio.ErrorFila{}}
	falla := func(n int, mensaje string) {
		r.Errores = append(r.Errores, dominio.ErrorFila{Fila: n, Mensaje: mensaje})
	}

	var filas []*filaLista
	vistos, codigos := map[string]bool{}, map[string]bool{}
	for n, f := range d.Filas {
		a, errs := f.Normalizar()
		// Al actualizar, el nombre puede faltar: se comprueba después.
		sinNombre := errs["nombre"] != "" && a.Nombre == "" && a.SKU != ""
		if sinNombre {
			delete(errs, "nombre")
		}
		if len(errs) > 0 {
			falla(n, primero(errs))
			continue
		}
		clave := "sku:" + a.SKU
		if a.SKU == "" {
			clave = "nombre:" + strings.ToLower(a.Nombre)
		}
		if vistos[clave] || (a.Codigo != "" && codigos[a.Codigo]) {
			falla(n, "Está repetido en el archivo.")
			continue
		}
		vistos[clave] = true
		codigos[a.Codigo] = true
		filas = append(filas, &filaLista{n: n, datos: a,
			Nombre: siVino(f.Nombre, a.Nombre), Codigo: siVino(f.Codigo, a.Codigo), Categoria: siVino(f.Categoria, a.Categoria), Unidad: siVino(f.Unidad, a.Unidad),
			Precio: siVino(f.Precio, a.Precio), Costo: siVino(f.Costo, a.Costo), Minimo: siVino(f.Minimo, a.Minimo)})
	}
	if err := reconocer(tx, filas); err != nil {
		return r, err
	}
	filas, err := sinCodigoAjeno(tx, filas, falla)
	if err != nil {
		return r, err
	}
	var nuevas, cambios []*filaLista
	sinSKU := 0
	for _, f := range filas {
		switch {
		case f.ID != "" && d.Actualizar:
			cambios = append(cambios, f)
		case f.ID != "":
			r.Omitidos++
		case f.datos.Nombre == "":
			falla(f.n, "Escribe el nombre del producto.")
		default:
			nuevas = append(nuevas, f)
			if f.datos.SKU == "" {
				sinSKU++
			}
		}
	}
	if err := crearVarios(tx, nuevas, sinSKU, d.Fecha, quien); err != nil {
		return r, err
	}
	if err := cambiarVarios(tx, cambios); err != nil {
		return r, err
	}
	r.Creados, r.Actualizados = len(nuevas), len(cambios)
	slices.SortFunc(r.Errores, func(a, b dominio.ErrorFila) int { return a.Fila - b.Fila })
	return r, nil
}

func siVino(p *string, limpio string) *string {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	return &limpio
}

func primero(errs map[string]string) string {
	for _, c := range []string{"nombre", "sku", "codigo", "categoria", "unidad", "precio", "costo", "minimo", "existencia"} {
		if errs[c] != "" {
			return map[string]string{"sku": "SKU: ", "codigo": "Código de barras: ", "categoria": "Categoría: ", "unidad": "Unidad: ",
				"precio": "Precio: ", "costo": "Costo: ", "minimo": "Mínimo: ", "existencia": "Existencia: "}[c] + errs[c]
		}
	}
	return "La fila no es válida."
}

type encontradoPor struct{ Clave, ID string }

// reconocer pone el ID a las filas de productos que ya existen.
func reconocer(tx sdk.Tx, filas []*filaLista) error {
	var skus, nombres []string
	for _, f := range filas {
		if f.datos.SKU != "" {
			skus = append(skus, f.datos.SKU)
		} else {
			nombres = append(nombres, strings.ToLower(f.datos.Nombre))
		}
	}
	por := map[string]string{}
	for _, c := range []struct {
		prefijo, sql string
		claves       []string
	}{
		{"s:", `SELECT sku AS clave, id::text FROM inventario.articulo WHERE sku = ANY ($1::text[])`, skus},
		{"n:", `SELECT DISTINCT ON (1) lower(nombre) AS clave, id::text FROM inventario.articulo WHERE lower(nombre) = ANY ($1::text[]) ORDER BY 1, id`, nombres},
	} {
		if len(c.claves) == 0 {
			continue
		}
		es, err := sdk.Filas[encontradoPor](tx, c.sql, c.claves)
		if err != nil {
			return err
		}
		for _, e := range es {
			por[c.prefijo+e.Clave] = e.ID
		}
	}
	for _, f := range filas {
		if f.datos.SKU != "" {
			f.ID = por["s:"+f.datos.SKU]
		} else {
			f.ID = por["n:"+strings.ToLower(f.datos.Nombre)]
		}
	}
	return nil
}

// sinCodigoAjeno quita las filas cuyo código de barras ya es de otro producto.
func sinCodigoAjeno(tx sdk.Tx, filas []*filaLista, falla func(int, string)) ([]*filaLista, error) {
	var codigos []string
	for _, f := range filas {
		if f.datos.Codigo != "" {
			codigos = append(codigos, f.datos.Codigo)
		}
	}
	if len(codigos) == 0 {
		return filas, nil
	}
	es, err := sdk.Filas[encontradoPor](tx, `SELECT codigo AS clave, id::text FROM inventario.articulo WHERE codigo <> '' AND codigo = ANY ($1::text[])`, codigos)
	if err != nil {
		return nil, err
	}
	dueno := map[string]string{}
	for _, e := range es {
		dueno[e.Clave] = e.ID
	}
	return slices.DeleteFunc(filas, func(f *filaLista) bool {
		id := dueno[f.datos.Codigo]
		if id == "" || id == f.ID {
			return false
		}
		falla(f.n, "Otro producto ya usa este código de barras.")
		return true
	}), nil
}

func crearVarios(tx sdk.Tx, filas []*filaLista, sinSKU int, fecha, quien string) error {
	if len(filas) == 0 {
		return nil
	}
	if err := comprobarMaximo(tx, len(filas)); err != nil {
		return err
	}
	libres, err := skusLibres(tx, sinSKU)
	if err != nil {
		return err
	}
	porSKU := map[string]dominio.DatosArticulo{}
	var ds []dominio.DatosArticulo
	for _, f := range filas {
		if f.datos.SKU == "" {
			f.datos.SKU, libres = libres[0], libres[1:]
		}
		porSKU[f.datos.SKU] = f.datos
		ds = append(ds, f.datos)
	}
	j, err := json.Marshal(ds)
	if err != nil {
		return err
	}
	es, err := sdk.Filas[encontradoPor](tx, `
		INSERT INTO inventario.articulo (sku, nombre, codigo, categoria, unidad, precio, costo, minimo, creado_por)
		SELECT sku, nombre, codigo, categoria, unidad, precio, costo, minimo, $2
		FROM jsonb_to_recordset($1::text::jsonb) AS x(sku text, nombre text, codigo text, categoria text, unidad text, precio numeric, costo numeric, minimo numeric)
		RETURNING sku AS clave, id::text`, string(j), tx.UsuarioID())
	if err != nil {
		return traducir(err)
	}
	var is []inicial
	for _, e := range es {
		d := porSKU[e.Clave]
		is = append(is, inicial{e.ID, d.Existencia, d.Costo})
	}
	return iniciales(tx, is, fecha, quien)
}

func cambiarVarios(tx sdk.Tx, filas []*filaLista) error {
	if len(filas) == 0 {
		return nil
	}
	ids := []string{}
	for _, f := range filas {
		ids = append(ids, f.ID)
	}
	if err := bloquear(tx, ids); err != nil {
		return err
	}
	j, err := json.Marshal(filas)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`
		UPDATE inventario.articulo a SET nombre = coalesce(x.nombre, a.nombre), codigo = coalesce(x.codigo, a.codigo),
		  categoria = coalesce(x.categoria, a.categoria), unidad = coalesce(x.unidad, a.unidad), precio = coalesce(x.precio, a.precio),
		  costo = coalesce(x.costo, a.costo), minimo = coalesce(x.minimo, a.minimo)
		FROM jsonb_to_recordset($1::text::jsonb) AS x(id uuid, nombre text, codigo text, categoria text, unidad text, precio numeric, costo numeric, minimo numeric)
		WHERE a.id = x.id`, string(j))
	return traducir(err)
}
