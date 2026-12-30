package dominio

// Resumen es la pantalla de inicio. Un dato null es de algo que la persona no
// puede ver.
type Resumen struct {
	Articulos   int          `json:"articulos"`
	PorReponer  int          `json:"por_reponer"`
	Agotados    int          `json:"agotados"`
	PorEntregar *int         `json:"por_entregar"`
	PorRecibir  *int         `json:"por_recibir"`
	PorCobrar   *string      `json:"por_cobrar"`
	PorPagar    *string      `json:"por_pagar"`
	Dinero      *DineroMes   `json:"dinero"`
	Dias        []VentasDia  `json:"dias"`
	MasVendidos []MasVendido `json:"mas_vendidos"`
}

// DineroMes compara el mes hasta hoy con los mismos días del mes pasado.
type DineroMes struct {
	Valor         string `json:"valor"` // existencias por su costo
	Ventas        string `json:"ventas"`
	VentasAntes   string `json:"ventas_antes"`
	Ganancia      string `json:"ganancia"`
	GananciaAntes string `json:"ganancia_antes"`
}

// VentasDia es lo vendido en una fecha.
type VentasDia struct {
	Fecha  string `json:"fecha"`
	Ventas string `json:"ventas"`
}

// MasVendido en los últimos 30 días.
type MasVendido struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Importe string `json:"importe"`
}

// ReporteVentas es lo entregado entre dos fechas, menos las devoluciones.
type ReporteVentas struct {
	Ventas    string          `json:"ventas"`
	Costo     string          `json:"costo"`
	Ganancia  string          `json:"ganancia"`
	Articulos []VentaArticulo `json:"articulos"`
}

// ReporteDinero es lo que entró y salió entre dos fechas.
type ReporteDinero struct {
	Entro   string       `json:"entro"`
	Salio   string       `json:"salio"`
	Medios  []MedioTotal `json:"medios"`
	Motivos []MedioTotal `json:"motivos"` // retiros e ingresos de caja
}

// VentaArticulo es lo vendido de un producto.
type VentaArticulo struct {
	ID       string `json:"id"`
	SKU      string `json:"sku"`
	Nombre   string `json:"nombre"`
	Unidad   string `json:"unidad"`
	Cantidad string `json:"cantidad"`
	Ventas   string `json:"ventas"`
	Costo    string `json:"costo"`
	Ganancia string `json:"ganancia"`
}

// ValorCategoria es lo que hay en existencias, por categoría.
type ValorCategoria struct {
	Categoria string `json:"categoria"`
	Articulos int    `json:"articulos"`
	Costo     string `json:"costo"`
	Venta     string `json:"venta"`
}
