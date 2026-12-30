// Reglas para crearFormulario. Cada una da un mensaje, o '' si el valor sirve.
// Un campo vacío solo lo rechaza requerido(): las demás lo dejan pasar.
// El servidor valida siempre; esto evita esperar para ver un error.
export type Regla = (valor: unknown, todos: Record<string, unknown>) => string

const vacio = (v: unknown) => v == null || v === false || (typeof v === 'string' ? !v.trim() : Array.isArray(v) && v.length === 0)
const regla = (sirve: (v: string) => boolean, mensaje: string): Regla => (v) => (vacio(v) || sirve(String(v).trim()) ? '' : mensaje)
const NUMERO = /^-?\d+(\.\d+)?$/

export const requerido = (mensaje = 'Completa este dato.'): Regla => (v) => (vacio(v) ? mensaje : '')
export const correo = (mensaje = 'Escribe un correo válido, como ana@ejemplo.com.') => regla((v) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v), mensaje)
export const largo = (min: number, max: number) =>
  regla((v) => [...v].length >= min && [...v].length <= max, min > 0 ? `Debe tener entre ${min} y ${max} caracteres.` : `Usa hasta ${max} caracteres.`)
export const patron = (exp: RegExp, mensaje: string) => regla((v) => exp.test(v), mensaje)
/** Número con punto decimal. El dinero viaja como texto: "12.50". */
export const numero = ({ min = -Infinity, max = Infinity, decimales = 2 } = {}): Regla => (v) => {
  if (vacio(v)) return ''
  const t = String(v).trim()
  if (!NUMERO.test(t)) return 'Escribe un número, como 12.50.'
  if ((t.split('.')[1]?.length ?? 0) > decimales) return decimales ? `Usa hasta ${decimales} decimales.` : 'Escribe un número entero.'
  if (Number(t) < min) return `El mínimo es ${min}.`
  return Number(t) > max ? `El máximo es ${max}.` : ''
}
/** Fechas AAAA-MM-DD, que se ordenan como texto. */
export const entreFechas = (min: string, max: string, mensaje = 'La fecha está fuera del rango permitido.') => regla((v) => (!min || v >= min) && (!max || v <= max), mensaje)
export const igualA = (campo: string, mensaje: string): Regla => (v, todos) => (v === todos[campo] ? '' : mensaje)

export type Reglas<T> = { [C in keyof T]?: Regla[] }

/** El primer mensaje de cada campo que falla. */
export function validar<T extends Record<string, unknown>>(valores: T, reglas: Reglas<T>): Record<string, string> {
  const errores: Record<string, string> = {}
  for (const [campo, lista] of Object.entries(reglas) as [string, Regla[]][]) {
    for (const r of lista) {
      const mensaje = r(valores[campo], valores)
      if (mensaje) { errores[campo] = mensaje; break }
    }
  }
  return errores
}
