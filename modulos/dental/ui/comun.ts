// Lo que comparten las pantallas: base del consultorio, dinero, horas y textos.
import type { ContextoModulo } from '@plataforma/ui'
import type { Ajustes, Base } from './tipos.gen.ts'

// La base cambia poco: se pide una vez y se guarda cinco minutos por empresa.
const DURA = 5 * 60_000
let guardada: { empresa: string; hasta: number; base: Promise<Base> } | null = null

export function pedirBase(m: Pick<ContextoModulo, 'api' | 'empresa'>): Promise<Base> {
  if (guardada?.empresa === m.empresa.id && guardada.hasta > Date.now()) return guardada.base
  const base = m.api.get<Base>('/base')
  guardada = { empresa: m.empresa.id, hasta: Date.now() + DURA, base }
  base.catch(() => (guardada = null))
  return base
}
/** Después de cambiar ajustes, especialistas o tratamientos. */
export const olvidarBase = () => { guardada = null }

/** Suma en centavos, para no perder exactitud. */
export const centavos = (monto: string) => Math.round(Number(monto || 0) * 100)
export const deCentavos = (n: number) => (n / 100).toFixed(2)
const formato = new Intl.NumberFormat('es', { minimumFractionDigits: 2, maximumFractionDigits: 2, useGrouping: 'always' })
/** "Bs 1.250,50". Recibe el texto "1250.50". */
export const dinero = (monto: string | number, moneda: string) => `${moneda} ${formato.format(Number(monto))}`
/** Importe con descuento, redondeado igual que en el servidor. */
export const conDescuento = (precio: string, descuento: string) => Math.floor((centavos(precio) * (10_000 - centavos(descuento)) + 5000) / 10_000)

const dos = (n: number) => String(n).padStart(2, '0')
/** 510 -> "08:30". */
export const hora = (minutos: number) => `${dos(Math.floor(minutos / 60))}:${dos(minutos % 60)}`
export const deHora = (t: string) => {
  const [h, m] = t.split(':').map(Number)
  return (h ?? 0) * 60 + (m ?? 0)
}
/** Lunes de la semana de una fecha AAAA-MM-DD, y los seis días siguientes. */
export function semanaDe(fecha: string, sumarDias: (f: string, n: number) => string): string[] {
  const dia = new Date(`${fecha}T12:00:00Z`).getUTCDay()
  const lunes = sumarDias(fecha, -((dia + 6) % 7))
  return Array.from({ length: 7 }, (_, i) => sumarDias(lunes, i))
}

export const ESTADOS: Record<string, { texto: string; tipo: 'bien' | 'alerta' | 'inactivo' }> = {
  programada: { texto: 'Programada', tipo: 'inactivo' },
  confirmada: { texto: 'Confirmada', tipo: 'bien' },
  en_sala: { texto: 'En sala', tipo: 'alerta' },
  atendida: { texto: 'Atendida', tipo: 'bien' },
  no_asistio: { texto: 'No asistió', tipo: 'inactivo' },
  cancelada: { texto: 'Cancelada', tipo: 'inactivo' },
}
export const PRESUPUESTO: Record<string, { texto: string; tipo: 'bien' | 'alerta' | 'inactivo' }> = {
  borrador: { texto: 'Por responder', tipo: 'alerta' },
  aprobado: { texto: 'Aprobado', tipo: 'bien' },
  rechazado: { texto: 'Rechazado', tipo: 'inactivo' },
  cerrado: { texto: 'Cerrado', tipo: 'inactivo' },
}
export const METODOS = [
  { id: 'efectivo', texto: 'Efectivo' }, { id: 'qr', texto: 'QR' }, { id: 'transferencia', texto: 'Transferencia' }, { id: 'tarjeta', texto: 'Tarjeta' },
]
export const TIPOS: Record<string, string> = { pago: 'Pago', devolucion: 'Devolución', ingreso: 'Otro ingreso', gasto: 'Gasto' }
export const CLASES = [
  { id: 'radiografia', texto: 'Radiografía' }, { id: 'foto', texto: 'Foto' }, { id: 'documento', texto: 'Documento' }, { id: 'consentimiento', texto: 'Consentimiento' },
]
export const texto = (lista: { id: string; texto: string }[], id: string) => lista.find((x) => x.id === id)?.texto ?? id
export const entra = (tipo: string) => tipo === 'pago' || tipo === 'ingreso'

/** Abre WhatsApp con el mensaje escrito. La persona decide si lo envía. */
export function whatsapp(telefono: string, a: Pick<Ajustes, 'codigo_pais'>, mensaje: string): string {
  let n = telefono.replace(/\D/g, '')
  if (!n) return ''
  // Con "+" ya trae el código de país.
  if (!telefono.trim().startsWith('+')) n = a.codigo_pais + n.replace(/^0+/, '')
  return `https://wa.me/${n}?text=${encodeURIComponent(mensaje)}`
}
