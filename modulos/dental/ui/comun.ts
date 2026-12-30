// Lo que comparten las pantallas: dinero, horas y textos.
import type { Ajustes, Cita, Hallazgo, Presupuesto } from './tipos.gen.ts'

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
  vencido: { texto: 'Vencido', tipo: 'inactivo' },
  aprobado: { texto: 'Aprobado', tipo: 'bien' },
  rechazado: { texto: 'Rechazado', tipo: 'inactivo' },
  cerrado: { texto: 'Cerrado', tipo: 'inactivo' },
}
export const estadoDe = (p: Pick<Presupuesto, 'estado' | 'vencido'>) => PRESUPUESTO[p.vencido ? 'vencido' : p.estado]!
/** Qué dientes mostrar según la edad, o los dos si ya hay marcas de ambos. */
export function denticionDe(edad: number | null | undefined, hallazgos: Hallazgo[]): string {
  const porEdad = edad == null || edad >= 13 ? 'permanente' : edad < 6 ? 'temporal' : 'mixta'
  return hallazgos.some((h) => (h.pieza > 50 ? porEdad === 'permanente' : porEdad === 'temporal')) ? 'mixta' : porEdad
}
/** Motivos más comunes, para elegir con un toque. */
export const PARA_CANCELAR = ['El paciente no puede', 'Enfermedad', 'Va a pedir otra fecha', 'El especialista no puede', 'Costo']
export const PARA_RECHAZAR = ['Precio', 'Lo va a pensar', 'Eligió otra clínica', 'No tiene tiempo', 'Miedo o dudas']

/** Minutos desde medianoche en la zona de la empresa. */
export function minutoEn(zona: string, ahora = new Date()): number {
  return deHora(new Intl.DateTimeFormat('es', { timeZone: zona, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(ahora))
}
export interface Turno { inicio: number; estado: 'libre' | 'especialista' | 'sillones' | 'paso' }
/** Los turnos de un día para una cita de esa duración, con lo que ya está
    ocupado. El servidor vuelve a comprobarlo al guardar. */
export function turnos(citas: Cita[], d: { especialista: string; minutos: number; abre: number; cierra: number; sillones: number; cita?: string; desde?: number }): Turno[] {
  const paso = d.minutos % 30 === 0 ? 30 : 15
  const activas = citas.filter((c) => c.id !== d.cita && c.estado !== 'cancelada' && c.estado !== 'no_asistio')
  const r: Turno[] = []
  for (let inicio = d.abre; inicio + d.minutos <= d.cierra; inicio += paso) {
    const juntas = activas.filter((c) => c.inicio < inicio + d.minutos && c.inicio + c.minutos > inicio)
    const llenos = d.sillones > 0 && [inicio, ...juntas.map((c) => c.inicio)].some((t) => t >= inicio && juntas.filter((c) => c.inicio <= t && c.inicio + c.minutos > t).length >= d.sillones)
    r.push({ inicio, estado: inicio < (d.desde ?? 0) ? 'paso' : juntas.some((c) => c.especialista_id === d.especialista) ? 'especialista' : llenos ? 'sillones' : 'libre' })
  }
  return r
}

const UNIDADES = ['', 'uno', 'dos', 'tres', 'cuatro', 'cinco', 'seis', 'siete', 'ocho', 'nueve', 'diez', 'once', 'doce', 'trece', 'catorce', 'quince', 'dieciséis', 'diecisiete', 'dieciocho', 'diecinueve',
  'veinte', 'veintiuno', 'veintidós', 'veintitrés', 'veinticuatro', 'veinticinco', 'veintiséis', 'veintisiete', 'veintiocho', 'veintinueve']
const DECENAS = ['', '', '', 'treinta', 'cuarenta', 'cincuenta', 'sesenta', 'setenta', 'ochenta', 'noventa']
const CIENTOS = ['', 'ciento', 'doscientos', 'trescientos', 'cuatrocientos', 'quinientos', 'seiscientos', 'setecientos', 'ochocientos', 'novecientos']
function hastaMil(n: number): string {
  if (n === 100) return 'cien'
  const resto = n % 100
  const menor = resto < 30 ? UNIDADES[resto]! : DECENAS[Math.floor(resto / 10)]! + (resto % 10 ? ` y ${UNIDADES[resto % 10]}` : '')
  return [CIENTOS[Math.floor(n / 100)], menor].filter(Boolean).join(' ')
}
const antesDe = (t: string) => t.replace(/veintiuno$/, 'veintiún').replace(/uno$/, 'un')
/** "1250.50" -> "Mil doscientos cincuenta con 50/100". Hasta 999 999 999. */
export function enPalabras(monto: string): string {
  const c = centavos(monto)
  const n = Math.floor(c / 100)
  const [millones, miles, resto] = [Math.floor(n / 1e6), Math.floor(n / 1000) % 1000, n % 1000]
  const t = [
    millones === 1 ? 'un millón' : millones ? `${antesDe(hastaMil(millones))} millones` : '',
    miles === 1 ? 'mil' : miles ? `${antesDe(hastaMil(miles))} mil` : '', hastaMil(resto),
  ].filter(Boolean).join(' ') || 'cero'
  return `${t[0]!.toUpperCase()}${t.slice(1)} con ${dos(c % 100)}/100`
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
