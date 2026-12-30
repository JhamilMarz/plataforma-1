package dominio

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// MaximoArticulos protege el servidor. El límite de cada plan lo pone la plataforma.
	MaximoArticulos = 100_000
	// MaximoFilas es cuántos productos se importan en una petición.
	MaximoFilas = 500
	// MaximoImagen en bytes. La pantalla la achica antes de subirla.
	MaximoImagen = 300 << 10
)

// Articulo es un producto, como se ve en la lista.
type Articulo struct {
	ID         string  `json:"id"`
	SKU        string  `json:"sku"`
	Nombre     string  `json:"nombre"`
	Codigo     string  `json:"codigo"`
	Categoria  string  `json:"categoria"`
	Unidad     string  `json:"unidad"`
	Precio     string  `json:"precio"`
	Costo      *string `json:"costo"` // null sin permiso para verlo
	Minimo     string  `json:"minimo"`
	Existencia string  `json:"existencia"`
	Activo     bool    `json:"activo"`
	Imagen     *string `json:"imagen"`
	Variante   string  `json:"variante"`
}

// Ficha es todo lo que se ve de un producto.
type Ficha struct {
	Articulo   Articulo     `json:"articulo"`
	Almacenes  []Existencia `json:"almacenes"`
	PorSalir   string       `json:"por_salir"`  // vendido y sin entregar
	PorLlegar  string       `json:"por_llegar"` // comprado y sin recibir
	Disponible string       `json:"disponible"` // existencia menos por_salir
	Variantes  []Variante   `json:"variantes"`  // las otras tallas o colores
}

// Existencia es cuánto hay en un almacén.
type Existencia struct {
	AlmacenID string `json:"almacen_id"`
	Almacen   string `json:"almacen"`
	Cantidad  string `json:"cantidad"`
	Activo    bool   `json:"activo"`
}

// Variante es otra talla o color del mismo producto.
type Variante struct {
	ID         string `json:"id"`
	Variante   string `json:"variante"`
	Existencia string `json:"existencia"`
	Unidad     string `json:"unidad"`
	Precio     string `json:"precio"`
}

// Encontrado es un resultado al buscar un producto para una venta o compra.
type Encontrado struct {
	ID         string  `json:"id"`
	SKU        string  `json:"sku"`
	Nombre     string  `json:"nombre"`
	Codigo     string  `json:"codigo"`
	Unidad     string  `json:"unidad"`
	Precio     string  `json:"precio"`
	Costo      *string `json:"costo"`
	Existencia string  `json:"existencia"`
	Disponible string  `json:"disponible"`
	Imagen     *string `json:"imagen"`
}

// Sugerencia es un producto por reponer y cuánto comprar.
type Sugerencia struct {
	Encontrado `tstype:",extends"`
	PorLlegar  string `json:"por_llegar"`
	Comprar    string `json:"comprar"`
}

// DatosArticulo es lo que la persona ingresa. Existencia solo vale al crear.
type DatosArticulo struct {
	SKU        string `json:"sku"`
	Nombre     string `json:"nombre"`
	Codigo     string `json:"codigo"`
	Categoria  string `json:"categoria"`
	Unidad     string `json:"unidad"`
	Precio     string `json:"precio"`
	Costo      string `json:"costo"`
	Minimo     string `json:"minimo"`
	Existencia string `json:"existencia"`
	Activo     bool   `json:"activo"`
	// Fecha de la existencia inicial. Solo vale al crear.
	Fecha string `json:"fecha"`
	// Variantes son tallas o colores: "S / Rojo", "M / Rojo". Al crear hacen un
	// producto por cada una, con sus propias existencias. Al modificar no valen.
	Variantes []DatosVariante `json:"variantes"`
}

// DatosVariante es una talla o color por crear, con lo que ya hay de ella.
type DatosVariante struct {
	Nombre     string `json:"nombre"`
	Existencia string `json:"existencia"`
}

// MaximoVariantes que se crean a la vez.
const MaximoVariantes = 100

// Normalizar limpia los datos y devuelve los errores por campo. Lo único
// obligatorio es el nombre: sin SKU se numera solo.
func (d DatosArticulo) Normalizar() (DatosArticulo, map[string]string) {
	d.SKU = strings.ToUpper(limpio(d.SKU))
	d.Nombre = limpio(d.Nombre)
	d.Codigo = limpio(d.Codigo)
	d.Categoria = limpio(d.Categoria)
	d.Unidad = siVacio(limpio(d.Unidad), "u")
	d.Precio = siVacio(d.Precio, "0")
	d.Costo = siVacio(d.Costo, "0")
	d.Minimo = siVacio(d.Minimo, "0")
	d.Existencia = siVacio(d.Existencia, "0")

	e := errores{}
	e.si(d.Nombre == "", "nombre", "Escribe el nombre del producto.")
	e.largo(d.Nombre, "nombre", 200)
	e.largo(d.SKU, "sku", 40)
	e.largo(d.Codigo, "codigo", 60)
	e.largo(d.Categoria, "categoria", 80)
	e.largo(d.Unidad, "unidad", 20)
	e.dinero(d.Precio, "precio")
	e.costo(d.Costo, "costo")
	e.cantidad(d.Minimo, "minimo")
	e.cantidad(d.Existencia, "existencia")
	e.si(len(d.Variantes) > MaximoVariantes, "variantes", fmt.Sprintf("Crea hasta %d a la vez.", MaximoVariantes))
	e.si(len(d.Variantes) > 0 && d.Codigo != "", "codigo", "Cada talla o color lleva su propio código. Agrégalo después en su ficha.")
	vistas := map[string]bool{}
	variantes := slices.Clone(d.Variantes)
	for i, v := range variantes {
		v.Nombre, v.Existencia = limpio(v.Nombre), siVacio(v.Existencia, "0")
		campo := fmt.Sprintf("variantes.%d", i)
		e.si(v.Nombre == "", campo, "Escribe la talla o el color.")
		e.largo(v.Nombre, campo, 80)
		e.si(utf8.RuneCountInString(d.Nombre+" / "+v.Nombre) > 200, campo, "El nombre completo es demasiado largo.")
		e.si(vistas[strings.ToLower(v.Nombre)], campo, "Esta combinación está repetida.")
		e.cantidad(v.Existencia, campo)
		vistas[strings.ToLower(v.Nombre)] = true
		variantes[i] = v
	}
	d.Variantes = variantes
	return d, e
}

// FilaImportada es una fila del Excel. Un campo null no venía en el archivo, y
// en un producto que ya existe no se toca.
type FilaImportada struct {
	SKU        *string `json:"sku"`
	Nombre     *string `json:"nombre"`
	Codigo     *string `json:"codigo"`
	Categoria  *string `json:"categoria"`
	Unidad     *string `json:"unidad"`
	Precio     *string `json:"precio"`
	Costo      *string `json:"costo"`
	Minimo     *string `json:"minimo"`
	Existencia *string `json:"existencia"`
}

// Importacion es una parte del archivo.
type Importacion struct {
	Filas []FilaImportada `json:"filas"`
	// Actualizar cambia los productos que ya existen. Si no, se dejan igual.
	Actualizar bool   `json:"actualizar"`
	Fecha      string `json:"fecha"`
}

// Normalizar limpia la fila como si fuera un producto nuevo. Sin SKU usa el
// código de barras.
func (f FilaImportada) Normalizar() (DatosArticulo, map[string]string) {
	de := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	d := DatosArticulo{SKU: de(f.SKU), Nombre: de(f.Nombre), Codigo: de(f.Codigo), Categoria: de(f.Categoria), Unidad: de(f.Unidad),
		Precio: de(f.Precio), Costo: de(f.Costo), Minimo: de(f.Minimo), Existencia: de(f.Existencia), Activo: true}
	if strings.TrimSpace(d.SKU) == "" {
		d.SKU = d.Codigo
	}
	return d.Normalizar()
}

// ErrorFila dice por qué no entró una fila. Fila cuenta desde 0 en la parte enviada.
type ErrorFila struct {
	Fila    int    `json:"fila"`
	Mensaje string `json:"mensaje"`
}

// ResultadoImportacion de una parte.
type ResultadoImportacion struct {
	Creados      int         `json:"creados"`
	Actualizados int         `json:"actualizados"`
	Omitidos     int         `json:"omitidos"`
	Errores      []ErrorFila `json:"errores"`
}

// PorSKU relaciona un SKU con su producto, para subir muchas imágenes.
type PorSKU struct {
	SKU         string `json:"sku"`
	ID          string `json:"id"`
	TieneImagen bool   `json:"tiene_imagen"`
}

// Almacen es un lugar donde hay productos: tienda, depósito o sucursal.
type Almacen struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Principal bool   `json:"principal"`
	Activo    bool   `json:"activo"`
}

// DatosAlmacen es lo que la persona ingresa.
type DatosAlmacen struct {
	Nombre    string `json:"nombre"`
	Principal bool   `json:"principal"`
	Activo    bool   `json:"activo"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosAlmacen) Normalizar() (DatosAlmacen, map[string]string) {
	d.Nombre = limpio(d.Nombre)
	e := errores{}
	e.si(d.Nombre == "", "nombre", "Escribe el nombre del almacén.")
	e.largo(d.Nombre, "nombre", 80)
	e.si(d.Principal && !d.Activo, "activo", "El almacén principal no se puede desactivar.")
	return d, e
}
