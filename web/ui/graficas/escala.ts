export interface Serie { nombre: string; /** Uno por categoría. null deja un hueco. */ valores: (number | null)[] }

/** Color de una serie por su posición. Pasada la octava, gris: agrúpalas en "Otros". */
export const color = (i: number) => (i < 8 ? `var(--serie-${i + 1})` : 'var(--borde-control)')

/** Marcas redondas (1, 2, 2.5 o 5 por una potencia de 10) que cubren los datos. */
export function marcas(min: number, max: number, cuantas = 4): number[] {
  if (min === max) max = min + 1
  const bruto = (max - min) / cuantas
  const base = 10 ** Math.floor(Math.log10(bruto))
  const paso = base * [1, 2, 2.5, 5, 10].find((k) => k * base >= bruto * 0.999)!
  const desde = Math.floor(min / paso + 1e-9)
  const hasta = Math.ceil(max / paso - 1e-9)
  return Array.from({ length: hasta - desde + 1 }, (_, i) => Number(((desde + i) * paso).toPrecision(12)))
}

const compacto = new Intl.NumberFormat('es', { notation: 'compact', maximumFractionDigits: 1 })
const completo = new Intl.NumberFormat('es', { maximumFractionDigits: 2, useGrouping: 'always' })
export const corto = (n: number) => compacto.format(n)
/** 9.100 y no 9100: siempre separa los miles. */
export const entero = (n: number) => completo.format(n)
export type Formato = (n: number) => string
