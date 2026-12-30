import { simboloMoneda } from '@plataforma/ui'

const formatos = new Map<string, (v: number) => string>()
/** Escribe dinero en la moneda de la empresa: "Bs 1.234,50". */
export function dinero(empresa: { moneda: string }, v: string | number): string {
  let f = formatos.get(empresa.moneda)
  if (!f) {
    const simbolo = simboloMoneda(empresa.moneda)
    // El guaraní y los pesos de Chile y Colombia no usan centavos.
    const decimales = ['CLP', 'COP', 'PYG'].includes(empresa.moneda) ? 0 : 2
    const n = new Intl.NumberFormat('es', { useGrouping: 'always', minimumFractionDigits: decimales, maximumFractionDigits: decimales })
    f = (x) => `${simbolo}\u00a0${n.format(x)}`
    formatos.set(empresa.moneda, f)
  }
  return f(Number(v))
}
