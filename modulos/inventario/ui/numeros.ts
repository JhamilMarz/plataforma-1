// Números como los escribe la gente: "1.234,50", "1,234.50" o "12,5". Al
// servidor viajan siempre como "1234.50".

/** Convierte a "1234.50", o null si no es un número. miles es el separador de
    miles, cuando se sabe por el resto del archivo. */
export function aDecimal(texto: string, miles?: '.' | ','): string | null {
  let t = texto.replace(/[\s\u00a0'’]/g, '').replace(/^(-?)[^\d.,-]+/, '$1').replace(/[^\d.,]+$/, '')
  if (!/^-?[\d.,]*\d[\d.,]*$/.test(t)) return null
  const punto = t.lastIndexOf('.')
  const coma = t.lastIndexOf(',')
  if (!miles && punto >= 0 && coma >= 0) miles = punto > coma ? ',' : '.'
  if (!miles && (t.match(/\./g)?.length ?? 0) > 1) miles = '.'
  if (!miles && (t.match(/,/g)?.length ?? 0) > 1) miles = ','
  if (miles) t = t.replaceAll(miles, '')
  t = t.replace(',', '.')
  return /^-?(\d+(\.\d*)?|\.\d+)$/.test(t) ? t.replace(/^(-?)\./, '$10.').replace(/\.$/, '') : null
}

/** Mira una columna completa para saber si 1.500 es mil quinientos o uno y medio. */
export function separadorDeMiles(valores: string[]): '.' | ',' | undefined {
  let dudoso: '.' | ',' | undefined
  for (const v of valores) {
    const seps = v.match(/[.,]/g)
    if (!seps) continue
    const ultimo = seps.at(-1) as '.' | ','
    const otro = ultimo === '.' ? ',' : '.'
    if (seps.includes(otro)) return otro
    if (seps.length > 1) return ultimo
    // Un solo separador: con tres cifras detrás puede ser cualquiera de los dos.
    if (/^\D*[1-9]\d{0,2}[.,]\d{3}\D*$/.test(v)) dudoso ??= ultimo
    else return otro
  }
  return dudoso
}

/** Redondea sin pasar por notación científica: (12.3456, 2) es "12.35". */
export const redondear = (n: number, decimales: number) => {
  const t = (Math.round((n + Number.EPSILON) * 10 ** decimales) / 10 ** decimales).toFixed(decimales)
  return t.includes('.') ? t.replace(/\.?0+$/, '') : t
}

const cantidades = new Intl.NumberFormat('es', { maximumFractionDigits: 3, useGrouping: 'always' })
export const cantidad = (v: string | number) => cantidades.format(Number(v))

const monedas = new Map<string, Intl.NumberFormat>()
/** Escribe dinero en la moneda de la empresa. Sin moneda, solo el número. */
export function dinero(empresa: object, v: string | number): string {
  const moneda = 'moneda' in empresa && typeof empresa.moneda === 'string' ? empresa.moneda : ''
  let f = monedas.get(moneda)
  if (!f) {
    const comun = { useGrouping: 'always' } as const
    f = moneda
      ? new Intl.NumberFormat('es', { ...comun, style: 'currency', currency: moneda, currencyDisplay: 'narrowSymbol' })
      : new Intl.NumberFormat('es', { ...comun, minimumFractionDigits: 2, maximumFractionDigits: 2 })
    monedas.set(moneda, f)
  }
  return f.format(Number(v))
}

/** Regla de crearFormulario que acepta coma o punto decimal. */
export const decimal = (decimales: number) => (v: unknown) => {
  const t = String(v ?? '').trim()
  if (!t) return ''
  const n = aDecimal(t)
  if (n === null) return 'Escribe un número, como 12,50.'
  if (n.startsWith('-')) return 'No puede ser negativo.'
  return (n.split('.')[1]?.length ?? 0) > decimales ? `Usa hasta ${decimales} decimales.` : ''
}

/** Un decimal del servidor, para un campo que la persona va a editar. */
export const editable = (v: string) => v.replace('.', ',')

/** Lo que se envía de un campo que ya pasó la regla decimal. */
export const enviar = (v: string) => aDecimal(v) ?? v.trim()

/** Importe de una línea en centavos enteros, igual que lo redondea el servidor. */
export function centavos(cant: string, precio: string): number {
  const a = partes(aDecimal(cant) ?? '0')
  const b = partes(aDecimal(precio) ?? '0')
  // cantidad × precio, con enteros para no perder exactitud.
  const n = a.n * b.n
  const d = 10n ** BigInt(a.d + b.d)
  return Number((n * 100n * 2n + d) / (d * 2n))
}
function partes(t: string) {
  const [e = '0', f = ''] = t.split('.')
  return { n: BigInt(e + f), d: f.length }
}
