// Lee una lista de clientes exportada de Excel, Google o del teléfono. Sin
// componentes, para poder probarlo.
import type { DatosContacto } from './tipos.gen.ts'

/** Excel en español guarda en Windows-1252 si no se elige UTF-8. */
export function decodificar(datos: ArrayBuffer) {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(datos)
  } catch {
    return new TextDecoder('windows-1252').decode(datos)
  }
}

/** Celdas de un CSV separado por coma, punto y coma o tabulación. */
export function leerCsv(texto: string): string[][] {
  const t = texto.replace(/^\uFEFF/, '').replace(/^sep=(.)\r?\n/i, '')
  const primera = (t.split('\n', 1)[0] ?? '').replace(/"[^"]*"/g, '')
  const separador = [';', '\t', ','].reduce((a, b) => (primera.split(b).length > primera.split(a).length ? b : a))
  const filas: string[][] = []
  let fila: string[] = []
  let celda = ''
  let citada = false
  for (let i = 0; i < t.length; i++) {
    const c = t[i]!
    if (citada) {
      if (c !== '"') celda += c
      else if (t[i + 1] === '"') { celda += c; i++ }
      else citada = false
    } else if (c === '"' && celda === '') citada = true
    else if (c === separador) { fila.push(celda); celda = '' }
    else if (c === '\n') { filas.push([...fila, celda]); fila = []; celda = '' }
    else if (c !== '\r') celda += c
  }
  if (celda || fila.length) filas.push([...fila, celda])
  return filas
}

const TITULOS = {
  nombre: /^(nombres?|nombre completo|name|full name|display name|first name|cliente|contacto|razon social)$/,
  apellido: /^(apellidos?|last name|surname)$/,
  telefono: /telefono|celular|movil|whatsapp|phone|^tel\.?$/,
  correo: /correo|e-?mail/,
  empresa: /^(empresa|compania|company|organi[sz]ation( name)?|organizacion|negocio)$/,
  cargo: /^(cargo|puesto|job title|organi[sz]ation title)$/,
  notas: /^(notas?|notes?|observacion(es)?|comentarios?)$/,
} as const
type Columna = keyof typeof TITULOS
const ORDEN: Columna[] = ['nombre', 'telefono', 'correo', 'empresa']
const llano = (v: string) => v.trim().toLowerCase().normalize('NFD').replace(/\p{M}/gu, '')

export interface Lectura {
  contactos: DatosContacto[]
  /** En qué fila del archivo está cada uno, contada como en Excel. */
  filas: number[]
  /** Falso si no se reconoció la fila de títulos y se usó el orden. */
  conTitulos: boolean
}

/** Reconoce las columnas por su título. Sin títulos supone nombre, teléfono, correo y empresa. */
export function interpretar(celdas: string[][]): Lectura {
  const lugar: Partial<Record<Columna, number>> = {}
  celdas[0]?.forEach((v, i) => {
    const t = llano(v)
    if (/label|type|tipo/.test(t)) return
    for (const c of Object.keys(TITULOS) as Columna[]) if (lugar[c] === undefined && TITULOS[c].test(t)) return void (lugar[c] = i)
  })
  const conTitulos = Object.keys(lugar).length > 0
  if (!conTitulos) ORDEN.forEach((c, i) => (lugar[c] = i))

  const r: Lectura = { contactos: [], filas: [], conTitulos }
  celdas.forEach((fila, i) => {
    if (conTitulos && i === 0) return
    // Google junta varios teléfonos en una celda con " ::: ".
    const de = (c: Columna) => (lugar[c] === undefined ? '' : (fila[lugar[c]] ?? '').split(' ::: ')[0]!.trim())
    const [empresa, telefono, correo] = [de('empresa'), de('telefono'), de('correo')]
    const nombre = [de('nombre'), de('apellido')].filter(Boolean).join(' ') || empresa || telefono || correo
    if (!nombre) return
    r.contactos.push({ nombre, empresa, telefono: telefono.replace(/[.\u00a0/]/g, ' ').replace(/^00/, '+'), correo, cargo: de('cargo'), origen: '', notas: de('notas') })
    r.filas.push(i + 1)
  })
  return r
}
