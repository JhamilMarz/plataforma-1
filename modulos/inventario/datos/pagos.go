package datos

import (
	"plataforma/modulos/inventario/dominio"
	"plataforma/sdk"
)

// apunte es un pago por anotar. importe es positivo si paga la orden y
// negativo si es un reembolso, sea venta o compra.
type apunte struct {
	tipo, orden, medio, importe, fecha, quien string
	clave, corrige                            *string
}

// anotar es la única función que cambia lo pagado de una orden. Quien la llama
// ya bloqueó la orden.
func anotar(tx sdk.Tx, a apunte) error {
	var turno *string
	if a.medio != dominio.ASaldo {
		var err error
		if turno, err = turnoAbierto(tx); err != nil {
			return err
		}
	}
	if _, err := tx.Ejecutar(`
		INSERT INTO inventario.pago (fecha, medio, importe, orden_id, turno_id, corrige_id, clave, hecho_por, creado_por)
		VALUES ($1::text::date, $2, CASE WHEN $3 = 'compra' THEN -$4::text::numeric ELSE $4::text::numeric END, $5, $6::text::uuid, $7::text::uuid, $8::text::uuid, $9, $10)`,
		a.fecha, a.medio, a.tipo, a.importe, a.orden, turno, a.corrige, a.clave, a.quien, tx.UsuarioID()); err != nil {
		return err
	}
	_, err := tx.Ejecutar(`UPDATE inventario.orden SET pagado = pagado + $2::text::numeric WHERE id = $1`, a.orden, a.importe)
	return err
}

type cuenta struct {
	Estado, Saldo string
	Debe, AFavor  bool
	ConContacto   bool
}

func cuentaDe(tx sdk.Tx, tipo, id string) (cuenta, error) {
	return sdk.Fila[cuenta](tx, `
		SELECT estado, abs(saldo)::text AS saldo, saldo > 0 AS debe, saldo < 0 AS a_favor, contacto_id IS NOT NULL AS con_contacto
		FROM inventario.orden WHERE id = $1 AND tipo = $2 FOR UPDATE`, id, tipo)
}

func usada(tx sdk.Tx, clave string) (bool, error) {
	return sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM inventario.pago WHERE clave = $1)`, clave)
}

func noMasQue(tx sdk.Tx, importe, tope, campo string) error {
	pasa, err := sdk.Valor[bool](tx, `SELECT $1::text::numeric > $2::text::numeric`, importe, tope)
	if err == nil && pasa {
		err = sdk.ErrDatos(map[string]string{campo: "Es más de lo que falta pagar: " + tope + "."})
	}
	return err
}

// cobrarAlGuardar anota los pagos que vienen con la orden.
func cobrarAlGuardar(tx sdk.Tx, tipo, id string, d dominio.DatosOrden, quien string) error {
	for _, p := range d.Pagos {
		c, err := cuentaDe(tx, tipo, id)
		if err != nil {
			return err
		}
		if p.Importe == "" {
			if !c.Debe {
				continue // un total en cero no necesita pago
			}
			p.Importe = c.Saldo
		}
		if !c.Debe {
			c.Saldo = "0.00"
		}
		if err := noMasQue(tx, p.Importe, c.Saldo, "pagos"); err != nil {
			return err
		}
		if err := anotar(tx, apunte{tipo: tipo, orden: id, medio: p.Medio, importe: p.Importe, fecha: d.Fecha, quien: quien}); err != nil {
			return err
		}
	}
	return nil
}

// reembolsar devuelve lo que quedó a favor en la orden. Sin medio queda a favor.
func reembolsar(tx sdk.Tx, tipo, id string, p dominio.Paso, quien string) error {
	c, err := cuentaDe(tx, tipo, id)
	if err != nil {
		return err
	}
	if c.AFavor && p.Reembolso != "" {
		return anotar(tx, apunte{tipo: tipo, orden: id, medio: p.Reembolso, importe: "-" + c.Saldo, fecha: p.Fecha, quien: quien})
	}
	if c.ConContacto || (!c.Debe && !c.AFavor) {
		return nil
	}
	quienes := map[string][2]string{dominio.Venta: {"un cliente", "vender"}, dominio.Compra: {"un proveedor", "comprar"}}[tipo]
	if c.AFavor {
		return sdk.ErrDatos(map[string]string{"reembolso": "Elige cómo vuelve el dinero. Sin " + quienes[0][3:] + " no puede quedar a favor."})
	}
	return sdk.ErrDatos(map[string]string{"contacto_id": "Elige " + quienes[0] + " para " + quienes[1] + " a crédito, o registra el pago completo."})
}

// Pagar anota un pago de una orden. Si la orden tiene dinero a favor y puede
// reembolsar, lo devuelve.
func Pagar(tx sdk.Tx, tipo, id string, d dominio.DatosPago, puedeReembolsar bool, quien string) error {
	c, err := cuentaDe(tx, tipo, id)
	if err != nil {
		return err
	}
	if ya, err := usada(tx, d.Clave); err != nil || ya {
		return err
	}
	a := apunte{tipo: tipo, orden: id, medio: d.Medio, importe: d.Importe, fecha: d.Fecha, quien: quien, clave: &d.Clave}
	if a.importe == "" {
		a.importe = c.Saldo
	}
	switch {
	case c.Debe:
		err = noMasQue(tx, a.importe, c.Saldo, "importe")
	case c.AFavor && puedeReembolsar:
		err = noMasQue(tx, a.importe, c.Saldo, "importe")
		a.importe = "-" + a.importe
	default:
		err = sdk.ErrConflicto("No tiene nada por pagar.")
	}
	if err != nil {
		return err
	}
	return anotar(tx, a)
}

// AnularPago lo deshace con otro contrario, para que quede el rastro.
func AnularPago(tx sdk.Tx, tipo, orden, pago, fecha, quien string) error {
	if _, err := cuentaDe(tx, tipo, orden); err != nil {
		return err
	}
	type fila struct {
		Medio, Importe string
		Corrige, Hecho bool
	}
	p, err := sdk.Fila[fila](tx, `
		SELECT medio, (CASE WHEN $3 = 'compra' THEN importe ELSE -importe END)::text AS importe, corrige_id IS NOT NULL AS corrige,
		  EXISTS (SELECT 1 FROM inventario.pago x WHERE x.corrige_id = p.id) AS hecho
		FROM inventario.pago p WHERE id = $1 AND orden_id = $2`, pago, orden, tipo)
	if err != nil {
		return err
	}
	if p.Corrige || p.Hecho || p.Medio == dominio.ASaldo {
		return sdk.ErrConflicto("Este pago ya no se puede anular.")
	}
	return anotar(tx, apunte{tipo: tipo, orden: orden, medio: p.Medio, importe: p.Importe, fecha: fecha, quien: quien, corrige: &pago})
}

// cuentas bloquea a un cliente o proveedor y sus órdenes con saldo.
func cuentas(tx sdk.Tx, tipo, contacto string) error {
	n, err := tx.Ejecutar(`SELECT 1 FROM inventario.contacto WHERE id = $1 AND tipo = $2 FOR NO KEY UPDATE`, contacto, tipoContacto(tipo))
	if err == nil && n == 0 {
		return sdk.ErrNoEncontrado()
	}
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`SELECT 1 FROM inventario.orden WHERE tipo = $1 AND contacto_id = $2 AND saldo <> 0 ORDER BY id FOR UPDATE`, tipo, contacto)
	return err
}

// cruzar paga lo que falta con lo que la misma persona tenía a favor en otras
// órdenes. No entra ni sale dinero.
func cruzar(tx sdk.Tx, tipo, contacto, fecha, quien string) error {
	type par struct{ Debe, Favor, Importe string }
	ps, err := sdk.Filas[par](tx, `
		WITH s AS (SELECT id, saldo, sum(abs(saldo)) OVER (PARTITION BY saldo > 0 ORDER BY id) AS hasta
		  FROM inventario.orden WHERE tipo = $1 AND contacto_id = $2 AND saldo <> 0)
		SELECT d.id::text AS debe, f.id::text AS favor, (least(d.hasta, f.hasta) - greatest(d.hasta - d.saldo, f.hasta + f.saldo))::text AS importe
		FROM s d JOIN s f ON d.saldo > 0 AND f.saldo < 0 AND least(d.hasta, f.hasta) > greatest(d.hasta - d.saldo, f.hasta + f.saldo)
		ORDER BY d.id, f.id`, tipo, contacto)
	if err != nil {
		return err
	}
	for _, p := range ps {
		for _, a := range []apunte{{orden: p.Favor, importe: "-" + p.Importe}, {orden: p.Debe, importe: p.Importe}} {
			a.tipo, a.medio, a.fecha, a.quien = tipo, dominio.ASaldo, fecha, quien
			if err := anotar(tx, a); err != nil {
				return err
			}
		}
	}
	return nil
}

// Abonar reparte un pago entre lo que alguien debe, empezando por lo más antiguo.
func Abonar(tx sdk.Tx, tipo, contacto string, d dominio.DatosPago, quien string) error {
	if err := cuentas(tx, tipo, contacto); err != nil {
		return err
	}
	if ya, err := usada(tx, d.Clave); err != nil || ya {
		return err
	}
	if err := cruzar(tx, tipo, contacto, d.Fecha, quien); err != nil {
		return err
	}
	debe, err := sdk.Valor[string](tx, `SELECT greatest(coalesce(sum(saldo), 0), 0.00)::text FROM inventario.orden WHERE tipo = $1 AND contacto_id = $2 AND saldo <> 0`, tipo, contacto)
	if err != nil {
		return err
	}
	if dominio.EsCero(debe) {
		return sdk.ErrConflicto("No tiene nada por pagar.")
	}
	if d.Importe == "" {
		d.Importe = debe
	}
	if err := noMasQue(tx, d.Importe, debe, "importe"); err != nil {
		return err
	}
	type parte struct{ ID, Importe string }
	ps, err := sdk.Filas[parte](tx, `
		SELECT id::text, (least(hasta, $3::text::numeric) - (hasta - saldo))::text AS importe
		FROM (SELECT id, saldo, sum(saldo) OVER (ORDER BY id) AS hasta FROM inventario.orden WHERE tipo = $1 AND contacto_id = $2 AND saldo > 0) x
		WHERE hasta - saldo < $3::text::numeric ORDER BY id`, tipo, contacto, d.Importe)
	if err != nil {
		return err
	}
	for _, p := range ps {
		if err := anotar(tx, apunte{tipo: tipo, orden: p.ID, medio: d.Medio, importe: p.Importe, fecha: d.Fecha, quien: quien, clave: &d.Clave}); err != nil {
			return err
		}
	}
	return nil
}

// SaldoAnterior anota lo que alguien ya debía antes de usar el sistema, como
// una orden sin productos. No cuenta como venta en los reportes.
func SaldoAnterior(tx sdk.Tx, tipo, contacto string, d dominio.DatosSaldo, quien string) error {
	if err := cuentas(tx, tipo, contacto); err != nil {
		return err
	}
	ya, err := sdk.Valor[bool](tx, `SELECT EXISTS (SELECT 1 FROM inventario.orden WHERE clave = $1)`, d.Clave)
	if err != nil || ya {
		return err
	}
	almacen, err := asegurarPrincipal(tx)
	if err != nil {
		return err
	}
	numero, err := siguiente(tx, tipo, 1)
	if err != nil {
		return err
	}
	_, err = tx.Ejecutar(`
		INSERT INTO inventario.orden (tipo, numero, estado, contacto_id, almacen_id, fecha, nota, subtotal, clave, hecho_por, creado_por)
		VALUES ($1, $2, 'completa', $3, $4, $5::text::date, 'Saldo anterior', $6::text::numeric, $7, $8, $9)`,
		tipo, numero, contacto, almacen, d.Fecha, d.Importe, d.Clave, quien, tx.UsuarioID())
	return err
}

func pagosDe(tx sdk.Tx, tipo, orden string) ([]dominio.Pago, error) {
	return sdk.Filas[dominio.Pago](tx, `
		SELECT p.id::text, (CASE WHEN $2 = 'compra' THEN -p.importe ELSE p.importe END)::text AS importe, p.medio, p.fecha::text,
		  EXISTS (SELECT 1 FROM inventario.pago x WHERE x.corrige_id = p.id) AS corregido, p.corrige_id IS NOT NULL AS corrige, p.hecho_por, p.creado_en
		FROM inventario.pago p WHERE p.orden_id = $1 ORDER BY p.id`, orden, tipo)
}

// ReporteDinero es lo que entró y salió. Los reembolsos restan de su lado.
func ReporteDinero(tx sdk.Tx, desde, hasta string) (dominio.ReporteDinero, error) {
	var r dominio.ReporteDinero
	const dentro = ` FROM inventario.pago p WHERE p.medio <> 'saldo' AND p.fecha BETWEEN $1::text::date AND $2::text::date`
	type totales struct{ Entro, Salio string }
	t, err := sdk.Fila[totales](tx, `
		SELECT coalesce(sum(importe) FILTER (WHERE entra), 0.00)::text AS entro, coalesce(-sum(importe) FILTER (WHERE NOT entra), 0.00)::text AS salio
		FROM (SELECT p.importe, CASE WHEN p.orden_id IS NULL THEN p.importe > 0
		  ELSE (SELECT o.tipo = 'venta' FROM inventario.orden o WHERE o.id = p.orden_id) END AS entra`+dentro+`) x`, desde, hasta)
	if err != nil {
		return r, err
	}
	r.Entro, r.Salio = t.Entro, t.Salio
	if r.Medios, err = sdk.Filas[dominio.MedioTotal](tx, `SELECT p.medio AS nombre, sum(p.importe)::text AS importe`+dentro+` GROUP BY 1 ORDER BY 1`, desde, hasta); err != nil {
		return r, err
	}
	r.Motivos, err = sdk.Filas[dominio.MedioTotal](tx, `
		SELECT min(p.motivo) AS nombre, sum(p.importe)::text AS importe`+dentro+` AND p.orden_id IS NULL
		GROUP BY inventario.plano(p.motivo), p.importe > 0 ORDER BY sum(p.importe) LIMIT 100`, desde, hasta)
	return r, err
}
