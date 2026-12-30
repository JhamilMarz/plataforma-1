package datos

import (
	"fmt"
	"time"

	"plataforma/modulos/crm/dominio"
	"plataforma/sdk"
)

// Ejemplos crea un negocio ficticio de cafeterías, con fechas alrededor de hoy
// para que el tablero, la agenda y los reportes se vean con vida.
func Ejemplos(tx sdk.Tx) error {
	yo := tx.UsuarioID()
	// El nombre se corrige solo cuando la persona abre el CRM.
	if err := Entrar(tx, sdk.Usuario{ID: yo, Nombre: "Tú"}); err != nil {
		return err
	}
	v := Vista{Todo: true, Yo: yo}
	personas := []string{yo}
	for _, p := range []struct{ nombre, meta string }{{"Lucía Fernández", "9000"}, {"Marco Quiroga", "7000"}} {
		id, err := sdk.Valor[string](tx, `INSERT INTO crm.integrante (usuario_id, nombre, meta) VALUES (uuidv7(), $1, $2::text::numeric) RETURNING usuario_id::text`, p.nombre, p.meta)
		if err != nil {
			return err
		}
		personas = append(personas, id)
	}
	if err := GuardarIntegrante(tx, yo, dominio.DatosIntegrante{Meta: "8000", Activo: true}); err != nil {
		return err
	}
	b, err := Base(tx)
	if err != nil {
		return err
	}

	hoy := time.Now().UTC()
	dia := func(n int) string { return hoy.AddDate(0, 0, n).Format(time.DateOnly) }

	var clientes []string
	for _, c := range []dominio.DatosContacto{
		{Nombre: "Ana Quispe", Empresa: "Café Altura", Cargo: "Dueña", Telefono: "+591 70000001", Correo: "ana@cafealtura.example", Origen: "Recomendación", Notas: "Prefiere que le escriban por la mañana."},
		{Nombre: "Bruno Costa", Empresa: "Padaria Sol", Cargo: "Compras", Telefono: "+55 11 90000 0002", Correo: "bruno@padariasol.example", Origen: "Sitio web"},
		{Nombre: "Carla Medina", Empresa: "Hotel Mirador", Cargo: "Administradora", Telefono: "+51 900 000 003", Correo: "carla@mirador.example", Origen: "WhatsApp"},
		{Nombre: "Diego Rojas", Empresa: "Oficinas Centro", Telefono: "+56 9 0000 0004", Origen: "Instagram"},
		{Nombre: "Elena Paz", Telefono: "+593 90 000 0005", Origen: "Visita al local"},
		{Nombre: "Fabián Luna", Empresa: "Restaurante Río", Cargo: "Chef", Telefono: "+54 9 11 0000 0006", Correo: "fabian@rio.example", Origen: "Recomendación"},
		{Nombre: "Gloria Rivas", Empresa: "Panadería La Espiga", Telefono: "+57 300 000 0007", Origen: "Facebook"},
	} {
		x, err := CrearContacto(tx, c)
		if err != nil {
			return err
		}
		clientes = append(clientes, x.ID)
	}

	var ventas []string
	for _, o := range []struct {
		titulo                  string
		cliente, persona, etapa int
		monto                   string
		cierre                  int
	}{
		{"Máquina de espresso de dos grupos", 0, 0, 2, "4200", 6},
		{"Café mensual para el desayuno", 2, 0, 3, "1850", 3},
		{"Molinos para tres sucursales", 1, 0, 1, "2700", 15},
		{"Capacitación de baristas", 5, 0, 0, "600", 20},
		{"Máquinas para oficina", 3, 1, 1, "3100", 12},
		{"Equipo completo para abrir local", 4, 1, 2, "7800", 9},
		{"Mantenimiento anual", 2, 2, 0, "950", 25},
	} {
		id, err := CrearOportunidad(tx, v, dominio.DatosOportunidad{Titulo: o.titulo, Cliente: dominio.Cliente{ContactoID: clientes[o.cliente]},
			Monto: o.monto, EtapaID: b.Etapas[o.etapa].ID, CierrePrevisto: dia(o.cierre), Responsable: personas[o.persona]})
		if err != nil {
			return err
		}
		ventas = append(ventas, id)
	}
	// Dos clientes escribieron y esperan respuesta.
	for venta, minutos := range map[int]int{3: 25, 6: 190} {
		if _, err := tx.Ejecutar(`UPDATE crm.oportunidad SET espera_desde = now() - make_interval(mins => $2) WHERE id = $1`, ventas[venta], minutos); err != nil {
			return err
		}
	}
	// Ventas ya cerradas en los últimos meses.
	for i, o := range []struct {
		persona, dias int
		monto, motivo string
	}{
		{0, 0, "2400", ""}, {1, 0, "3900", ""}, {2, 0, "1500", ""}, {0, 0, "1100", "Precio"},
		{0, 32, "5200", ""}, {1, 35, "4100", ""}, {2, 38, "900", "Dejó de responder"}, {1, 62, "6100", ""},
		{0, 66, "2800", ""}, {2, 70, "1300", "Eligió a otro"}, {0, 95, "4700", ""}, {1, 99, "2100", "Precio"}, {2, 125, "3600", ""}, {0, 150, "2900", ""},
	} {
		id, err := CrearOportunidad(tx, v, dominio.DatosOportunidad{Titulo: fmt.Sprintf("Pedido de café n.º %d", 120-i),
			Cliente: dominio.Cliente{ContactoID: clientes[i%6]}, Monto: o.monto, Responsable: personas[o.persona]})
		if err != nil {
			return err
		}
		if _, err := tx.Ejecutar(`UPDATE crm.oportunidad SET creado_en = now() - make_interval(days => $2) WHERE id = $1`, id, o.dias+9+i); err != nil {
			return err
		}
		c := dominio.Cierre{Estado: "ganada", Fecha: dia(-o.dias)}
		if o.motivo != "" {
			c.Estado, c.Motivo = "perdida", o.motivo
		}
		if err := CerrarOportunidad(tx, v, id, c); err != nil {
			return err
		}
	}

	// Una clienta que compraba y dejó de hacerlo.
	id, err := CrearOportunidad(tx, v, dominio.DatosOportunidad{Titulo: "Harina y levadura", Cliente: dominio.Cliente{ContactoID: clientes[6]}, Monto: "1900"})
	if err != nil {
		return err
	}
	if _, err := tx.Ejecutar(`UPDATE crm.oportunidad SET creado_en = now() - interval '130 days' WHERE id = $1`, id); err != nil {
		return err
	}
	if err := CerrarOportunidad(tx, v, id, dominio.Cierre{Estado: "ganada", Fecha: dia(-120)}); err != nil {
		return err
	}

	q, err := CrearCotizacion(tx, v, ventas[0], dominio.DatosCotizacion{Fecha: dia(-1), Vence: dia(14), Descuento: "5", Nota: "Incluye instalación y una visita de revisión al mes.",
		Lineas: []dominio.Linea{{Descripcion: "Máquina de espresso de dos grupos", Cantidad: "1", Precio: "3900"}, {Descripcion: "Molino de café", Cantidad: "1", Precio: "480"}, {Descripcion: "Filtro de agua", Cantidad: "2", Precio: "20.50"}}})
	if err != nil {
		return err
	}
	if err := ResponderCotizacion(tx, v, q, dominio.EstadoCotizacion{Estado: "enviada", Fecha: dia(0)}); err != nil {
		return err
	}

	var casos []string
	for _, c := range []struct {
		asunto, detalle, prioridad string
		cliente, persona           int
	}{
		{"La máquina pierde presión", "Desde ayer el espresso sale muy rápido.", "alta", 5, -1},
		{"Pide copia de su recibo", "", "baja", 1, -1},
		{"El molino llegó con otro color", "Pidió negro y llegó gris. Lo acepta con descuento.", "normal", 0, 0},
		{"Consulta sobre la garantía", "", "normal", 2, 1},
	} {
		d := dominio.DatosCaso{Asunto: c.asunto, Descripcion: c.detalle, Prioridad: c.prioridad, Cliente: dominio.Cliente{ContactoID: clientes[c.cliente]}}
		if c.persona >= 0 {
			d.Responsable = personas[c.persona]
		}
		id, err := CrearCaso(tx, v, d)
		if err != nil {
			return err
		}
		casos = append(casos, id)
	}
	if err := MoverCaso(tx, v, casos[2], "en_curso"); err != nil {
		return err
	}
	if err := MoverCaso(tx, v, casos[3], "resuelto"); err != nil {
		return err
	}

	var tareas []string
	for _, t := range []struct {
		titulo, tipo, hora string
		dias, persona      int
		vinculo            dominio.Vinculo
	}{
		{"Llamar para confirmar que vio la cotización", "llamada", "10:00", 0, 0, dominio.Vinculo{OportunidadID: ventas[0]}},
		{"Enviar fotos de los molinos", "mensaje", "", -1, 0, dominio.Vinculo{OportunidadID: ventas[2]}},
		{"Reunión para cerrar el contrato", "reunion", "15:30", 1, 0, dominio.Vinculo{OportunidadID: ventas[1]}},
		{"Proponer el descuento por el color", "llamada", "", 0, 0, dominio.Vinculo{CasoID: casos[2]}},
		{"Actualizar la lista de precios", "tarea", "", 4, 0, dominio.Vinculo{}},
		{"Visitar el local nuevo", "reunion", "09:00", 2, 1, dominio.Vinculo{OportunidadID: ventas[5]}},
		{"Preguntar cuántas personas son", "llamada", "", -2, 0, dominio.Vinculo{OportunidadID: ventas[1]}},
	} {
		id, err := CrearTarea(tx, v, dominio.DatosTarea{Titulo: t.titulo, Tipo: t.tipo, Vence: dia(t.dias), Hora: t.hora, Responsable: personas[t.persona], Vinculo: t.vinculo})
		if err != nil {
			return err
		}
		tareas = append(tareas, id)
	}
	if err := TerminarTarea(tx, v, tareas[6], dominio.Hecha{Hecha: true, Resultado: "Son 40 huéspedes por día. Quiere entrega los lunes."}); err != nil {
		return err
	}
	_, err = Anotar(tx, v, dominio.DatosSeguimiento{Tipo: "nota", Texto: "Conoce el producto: tuvo una máquina parecida en su otro local.", Vinculo: dominio.Vinculo{OportunidadID: ventas[0]}})
	return err
}
