import { dinero } from './dinero.ts'
import { cantidad } from './numeros.ts'
import type { Orden } from './tipos.gen.ts'

// Cómo se llama cada cosa en pantalla. Ventas y compras comparten pantallas:
// aquí están sus diferencias.
export type Tipo = 'venta' | 'compra'

export const TIPOS = {
  venta: {
    ruta: '/ventas', letra: 'V', titulo: 'Ventas', una: 'venta', nueva: 'Nueva venta',
    contacto: 'Cliente', contactos: '/clientes', sinContacto: 'Sin cliente',
    completar: 'Guardar y entregar', confirmar: 'Entregar después', borrador: 'Guardar como cotización',
    mover: 'Entregar', moverParte: 'Entregar una parte', hecho: 'Entregado', pendientes: 'Por entregar',
    estados: { borrador: 'Cotización', confirmada: 'Por entregar', parcial: 'Entrega parcial', completa: 'Entregada', anulada: 'Anulada' },
    vacio: 'Registra la primera. El producto sale del inventario al entregarla.',
    cobrar: 'Cobrar', debe: 'Falta cobrar', porpagar: 'Por cobrar', deben: 'Te deben',
    anular: 'Lo entregado vuelve al inventario y la venta deja de contar en los reportes.',
  },
  compra: {
    ruta: '/compras', letra: 'C', titulo: 'Compras', una: 'compra', nueva: 'Nueva compra',
    contacto: 'Proveedor', contactos: '/proveedores', sinContacto: 'Sin proveedor',
    completar: 'Guardar y recibir', confirmar: 'Recibir después', borrador: 'Guardar borrador',
    mover: 'Recibir', moverParte: 'Recibir una parte', hecho: 'Recibido', pendientes: 'Por recibir',
    estados: { borrador: 'Borrador', confirmada: 'Por recibir', parcial: 'Recibida en parte', completa: 'Recibida', anulada: 'Anulada' },
    vacio: 'Registra la primera. El producto entra al inventario al recibirla.',
    cobrar: 'Pagar', debe: 'Falta pagar', porpagar: 'Por pagar', deben: 'Les debes',
    anular: 'Lo recibido sale del inventario. No se puede si ya se vendió.',
  },
} as const

export const COLOR = { borrador: 'inactivo', confirmada: 'alerta', parcial: 'alerta', completa: 'bien', anulada: 'inactivo' } as const
export type EstadoOrden = keyof typeof COLOR

export const numeroDe = (tipo: Tipo, numero: number) => `${TIPOS[tipo].letra}-${String(numero).padStart(5, '0')}`

export const MOVIMIENTOS: Record<string, string> = {
  inicial: 'Existencia inicial', compra: 'Compra', venta: 'Venta', ajuste: 'Ajuste', traslado: 'Traslado',
  devolucion_venta: 'Devolución de cliente', devolucion_compra: 'Devolución a proveedor',
}
export const MOTIVOS = [
  { id: 'conteo', texto: 'Conteo' }, { id: 'danado', texto: 'Dañado' }, { id: 'perdido', texto: 'Perdido o robado' },
  { id: 'vencido', texto: 'Vencido' }, { id: 'uso_interno', texto: 'Uso interno' }, { id: 'otro', texto: 'Otro' },
]

// El primero es el más común en mostrador. Los demás no entran a la caja.
export const MEDIOS = [{ id: 'efectivo', texto: 'Efectivo' }, { id: 'qr', texto: 'QR o billetera' }, { id: 'tarjeta', texto: 'Tarjeta' }, { id: 'transferencia', texto: 'Transferencia' }]
export const medio = (id: string) => (id === 'saldo' ? 'Saldo a favor' : (MEDIOS.find((x) => x.id === id)?.texto ?? id))

const momentos = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hour12: false })
export const cuando = (instante: string) => momentos.format(new Date(instante))

/** Abre WhatsApp con el texto escrito. Sin código de país, la persona elige a quién. */
export const enlaceWhatsApp = (telefono: string, texto: string) => `https://wa.me/${telefono.startsWith('+') ? telefono.replace(/\D/g, '') : ''}?text=${encodeURIComponent(texto)}`

export function whatsapp(empresa: { nombre: string; moneda: string }, tipo: Tipo, o: Orden) {
  return enlaceWhatsApp(o.contacto_telefono, [
    `${empresa.nombre}: ${o.estado === 'borrador' ? 'cotización' : TIPOS[tipo].una} ${numeroDe(tipo, o.numero)}`,
    ...o.lineas.map((l) => `• ${cantidad(l.cantidad)} ${l.unidad} ${l.descripcion}: ${dinero(empresa, l.importe)}`),
    `Total: ${dinero(empresa, o.total)}`,
    ...(o.estado !== 'borrador' && Number(o.saldo) > 0 ? [`Falta pagar: ${dinero(empresa, o.saldo)}`] : []),
  ].join('\n'))
}
