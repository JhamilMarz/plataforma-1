// Cómo se escriben las cosas en pantalla. Sin componentes, para poder probarlo.
const numeros = new Intl.NumberFormat('es', { maximumFractionDigits: 2, useGrouping: 'always' })
const enteros = new Intl.NumberFormat('es', { maximumFractionDigits: 0, useGrouping: 'always' })
const exactos = new Intl.NumberFormat('es', { minimumFractionDigits: 2, maximumFractionDigits: 2, useGrouping: 'always' })

/** "1250.50" es "$ 1.250,5". */
export const dinero = (monto: string | number, moneda: string) => `${moneda} ${numeros.format(Number(monto))}`
/** Sin decimales, para indicadores y tarjetas. */
export const redondo = (monto: string | number, moneda: string) => `${moneda} ${enteros.format(Number(monto))}`
/** Siempre con dos decimales, para cotizaciones. */
export const exacto = (monto: string | number) => exactos.format(Number(monto))

/** Porcentaje entero de una parte. null si no hay con qué comparar. */
export const porcentaje = (parte: number, total: number) => (total > 0 ? Math.round((parte / total) * 100) : null)
/** Cuánto cambió, en porcentaje. undefined si antes no había nada. */
export const cambio = (ahora: number, antes: number) => (antes > 0 ? Math.round(((ahora - antes) / antes) * 1000) / 10 : undefined)

/** Dirección de WhatsApp. A un teléfono sin código de país se le pone el de la
    empresa. Sin ninguno de los dos no se puede saber a quién escribir. */
export function whatsapp(telefono: string, texto = '', codigo = '') {
  const con = telefono.trim().startsWith('+')
  const cifras = telefono.replace(/\D/g, '')
  if (!cifras || (!con && !codigo)) return ''
  return `https://wa.me/${con ? cifras : codigo.slice(1) + cifras.replace(/^0+/, '')}${texto ? `?text=${encodeURIComponent(texto)}` : ''}`
}

/** Completa {cliente}, {venta}… de un mensaje listo. null si pide un dato que
    no hay, como la venta en la ficha de un cliente. */
export function completar(texto: string, datos: Record<string, string>) {
  let falta = false
  const listo = texto.replace(/\{(\w+)\}/g, (todo, k: string) => {
    if (!(k in datos)) return todo
    if (!datos[k]) falta = true
    return datos[k]!
  })
  return falta ? null : listo
}

/** Cuánto pasó: "5 min", "3 h", "2 días". */
export function lapso(minutos: number) {
  const m = Math.max(0, Math.floor(minutos))
  if (m < 60) return m < 1 ? 'menos de 1 min' : `${m} min`
  if (m < 48 * 60) return `${Math.floor(m / 60)} h`
  return `${Math.floor(m / 1440)} días`
}
export const espero = (desde: string) => lapso((Date.now() - Date.parse(desde)) / 60_000)

/** Días entre dos fechas AAAA-MM-DD. Positivo si b es después. */
export const diasEntre = (a: string, b: string) => Math.round((Date.parse(b) - Date.parse(a)) / 86_400_000)
/** El día de una fecha con hora, en la zona de la persona. */
export function diaDe(momento: string) {
  const d = new Date(momento)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}
/** "hoy", "mañana", "hace 3 días". Vacío si está a más de una semana. */
export function cercano(fecha: string, hoy: string) {
  const n = diasEntre(hoy, fecha)
  if (Math.abs(n) > 7) return ''
  return n === 0 ? 'hoy' : n === 1 ? 'mañana' : n === -1 ? 'ayer' : n > 0 ? `en ${n} días` : `hace ${-n} días`
}

/** "12,5" y "12.5" en centésimos, o null si no es un número válido. */
function centesimos(v: string) {
  const m = /^(\d{1,10})(?:[.,](\d{1,2}))?$/.exec(v.trim())
  return m ? BigInt(m[1]! + (m[2] ?? '').padEnd(2, '0')) : null
}
const escribir = (c: bigint) => `${c / 100n}.${String(c % 100n).padStart(2, '0')}`

/** Las mismas cuentas del servidor, para verlas mientras se escribe. */
export function sumar(lineas: { cantidad: string; precio: string }[], descuento: string) {
  const importes = lineas.map((l) => {
    const [c, p] = [centesimos(l.cantidad), centesimos(l.precio)]
    return c === null || p === null ? 0n : (c * p + 50n) / 100n
  })
  const subtotal = importes.reduce((t, x) => t + x, 0n)
  const d = centesimos(descuento || '0') ?? 0n
  const total = (subtotal * (10_000n - (d > 10_000n ? 10_000n : d)) + 5_000n) / 10_000n
  return { importes: importes.map(escribir), subtotal: escribir(subtotal), total: escribir(total) }
}

export const numeroLargo = (n: number) => String(n).padStart(4, '0')

export const TIPOS_TAREA = [{ id: 'llamada', texto: 'Llamada' }, { id: 'mensaje', texto: 'Mensaje' }, { id: 'reunion', texto: 'Reunión' }, { id: 'tarea', texto: 'Otra tarea' }]
export const PRIORIDADES = [{ id: 'baja', texto: 'Baja' }, { id: 'normal', texto: 'Normal' }, { id: 'alta', texto: 'Alta' }]
export const ESTADOS_CASO: Record<string, { texto: string; tipo: 'bien' | 'alerta' | 'inactivo' }> = {
  nuevo: { texto: 'Nuevo', tipo: 'alerta' },
  en_curso: { texto: 'En curso', tipo: 'bien' },
  esperando: { texto: 'Espera al cliente', tipo: 'inactivo' },
  resuelto: { texto: 'Resuelto', tipo: 'inactivo' },
}
export const ESTADOS_COTIZACION: Record<string, { texto: string; tipo: 'bien' | 'alerta' | 'inactivo' }> = {
  borrador: { texto: 'Borrador', tipo: 'inactivo' },
  enviada: { texto: 'Enviada', tipo: 'alerta' },
  aceptada: { texto: 'Aceptada', tipo: 'bien' },
  rechazada: { texto: 'Rechazada', tipo: 'inactivo' },
}

/** Rangos de los reportes, con sus dos fechas incluidas. */
export function periodo(cual: string, hoy: string): { desde: string; hasta: string } {
  const [a, m] = hoy.split('-').map(Number) as [number, number]
  const primero = (meses: number) => new Date(Date.UTC(a, m - 1 + meses, 1)).toISOString().slice(0, 10)
  const ultimo = (meses: number) => new Date(Date.UTC(a, m + meses, 0)).toISOString().slice(0, 10)
  if (cual === 'pasado') return { desde: primero(-1), hasta: ultimo(-1) }
  if (cual === 'trimestre') return { desde: primero(-2), hasta: ultimo(0) }
  if (cual === 'anio') return { desde: `${a}-01-01`, hasta: `${a}-12-31` }
  return { desde: primero(0), hasta: ultimo(0) }
}
const mesCorto = new Intl.DateTimeFormat('es', { month: 'short', timeZone: 'UTC' })
/** "2026-03" es "mar". */
export const nombreMes = (mes: string) => mesCorto.format(new Date(`${mes}-01T00:00:00Z`)).replace('.', '')
