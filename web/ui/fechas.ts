// Fechas sin hora, como texto AAAA-MM-DD. Así no cambian con la zona horaria.
const dos = (n: number) => String(n).padStart(2, '0')

export const aTexto = (d: Date) => `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}`
export const hoy = () => aTexto(new Date())
export const aFecha = (t: string) => {
  const [a, m, d] = t.split('-').map(Number)
  return new Date(a!, m! - 1, d)
}
export const sumarDias = (t: string, n: number) => {
  const d = aFecha(t)
  d.setDate(d.getDate() + n)
  return aTexto(d)
}
/** Conserva el día si existe: 31 de enero más un mes es 28 o 29 de febrero. */
export const sumarMeses = (t: string, n: number) => {
  const d = aFecha(t)
  const dia = d.getDate()
  d.setDate(1)
  d.setMonth(d.getMonth() + n)
  d.setDate(Math.min(dia, new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()))
  return aTexto(d)
}
/** Semanas de lunes a domingo que cubren el mes de t. */
export function semanas(t: string): string[][] {
  const primero = `${t.slice(0, 7)}-01`
  let dia = sumarDias(primero, -((aFecha(primero).getDay() + 6) % 7))
  const filas: string[][] = []
  do {
    filas.push(Array.from({ length: 7 }, (_, i) => sumarDias(dia, i)))
    dia = sumarDias(dia, 7)
  } while (dia.slice(0, 7) === t.slice(0, 7))
  return filas
}
const formatos = {
  corta: new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', year: 'numeric' }),
  larga: new Intl.DateTimeFormat('es', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }),
  mes: new Intl.DateTimeFormat('es', { month: 'long', year: 'numeric' }),
}
export const escribirFecha = (t: string, forma: keyof typeof formatos = 'corta') => (t ? formatos[forma].format(aFecha(t)) : '')
export const DIAS = ['lun', 'mar', 'mié', 'jue', 'vie', 'sáb', 'dom']
export const MESES = Array.from({ length: 12 }, (_, i) => new Intl.DateTimeFormat('es', { month: 'long' }).format(new Date(2026, i, 1)))
