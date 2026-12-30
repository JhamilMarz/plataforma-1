// Lee un Excel (.xlsx) o un CSV en el navegador. Así el servidor nunca abre el
// archivo: recibe las filas de a poco y no gasta memoria.

/** Un número de Excel llega como número, y lo demás como texto. */
export type Celda = string | number
export class ErrorHoja extends Error {}

const MAXIMO_COLUMNAS = 100

export async function leerHoja(archivo: Blob & { name?: string }, maximo: number): Promise<Celda[][]> {
  const inicio = new Uint8Array(await archivo.slice(0, 4).arrayBuffer())
  if (inicio[0] === 0x50 && inicio[1] === 0x4b) return leerExcel(archivo, maximo)
  if (inicio[0] === 0xd0 && inicio[1] === 0xcf) throw new ErrorHoja('Es un Excel antiguo o con contraseña. Ábrelo y guárdalo como .xlsx.')
  return leerCSV(await textoDe(archivo), maximo)
}

function comprobar(filas: number, maximo: number) {
  if (filas > maximo + 20) throw new ErrorHoja(`El archivo tiene más de ${maximo.toLocaleString('es')} filas. Divídelo en partes.`)
}

/** Excel en español suele guardar el CSV en Windows-1252 y no en UTF-8. */
async function textoDe(archivo: Blob) {
  const b = await archivo.arrayBuffer()
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(b)
  } catch {
    return new TextDecoder('windows-1252').decode(b)
  }
}

/** Número de cada fila en el archivo, para decir cuál tiene un error. */
export const numeroDeFila = new WeakMap<Celda[], number>()

export function leerCSV(texto: string, maximo = Infinity): Celda[][] {
  const primera = (texto.split(/\r?\n/, 1)[0] ?? '').replace(/"[^"]*"/g, '')
  const separador = [';', '\t', ','].map((s) => ({ s, n: primera.split(s).length })).sort((a, b) => b.n - a.n)[0]!.s
  const filas: string[][] = []
  let fila: string[] = []
  let leidas = 0
  let celda = ''
  let comillas = false
  const cerrarFila = () => {
    fila.push(celda.trim())
    leidas++
    if (fila.some(Boolean)) {
      const f = fila.slice(0, MAXIMO_COLUMNAS)
      numeroDeFila.set(f, leidas)
      filas.push(f)
    }
    comprobar(filas.length, maximo)
    fila = []
    celda = ''
  }
  for (let i = 0; i < texto.length; i++) {
    const c = texto[i]!
    if (comillas) {
      if (c !== '"') celda += c
      else if (texto[i + 1] === '"') { celda += c; i++ }
      else comillas = false
    } else if (c === '"' && !celda.trim()) { comillas = true; celda = '' }
    else if (c === separador) { fila.push(celda.trim()); celda = '' }
    else if (c === '\n') cerrarFila()
    else if (c !== '\r') celda += c
  }
  if (celda || fila.length) cerrarFila()
  return filas
}

// Un .xlsx es un ZIP con archivos XML.
interface Entrada { inicio: number; largo: number; comprimida: boolean }

async function indice(archivo: Blob): Promise<Map<string, Entrada>> {
  const desde = Math.max(0, archivo.size - 65_557)
  const cola = new DataView(await archivo.slice(desde).arrayBuffer())
  let fin = cola.byteLength - 22
  while (fin >= 0 && cola.getUint32(fin, true) !== 0x06054b50) fin--
  if (fin < 0) throw danado()
  const cuantas = cola.getUint16(fin + 10, true)
  const inicio = cola.getUint32(fin + 16, true)
  const d = new DataView(await archivo.slice(inicio, inicio + cola.getUint32(fin + 12, true)).arrayBuffer())
  const entradas = new Map<string, Entrada>()
  let i = 0
  for (let n = 0; n < cuantas; n++) {
    if (i + 46 > d.byteLength || d.getUint32(i, true) !== 0x02014b50) throw danado()
    const [nombre, extra, nota] = [d.getUint16(i + 28, true), d.getUint16(i + 30, true), d.getUint16(i + 32, true)]
    entradas.set(new TextDecoder().decode(new Uint8Array(d.buffer, i + 46, nombre)), {
      inicio: d.getUint32(i + 42, true), largo: d.getUint32(i + 20, true), comprimida: d.getUint16(i + 10, true) === 8,
    })
    i += 46 + nombre + extra + nota
  }
  return entradas
}
const danado = () => new ErrorHoja('El archivo está dañado o no es un Excel. Ábrelo y guárdalo otra vez como .xlsx.')

async function abrir(archivo: Blob, e: Entrada): Promise<ReadableStream<string>> {
  const cab = new DataView(await archivo.slice(e.inicio, e.inicio + 30).arrayBuffer())
  const desde = e.inicio + 30 + cab.getUint16(26, true) + cab.getUint16(28, true)
  const datos = archivo.slice(desde, desde + e.largo).stream()
  const claros = e.comprimida ? datos.pipeThrough(new DecompressionStream('deflate-raw')) : datos
  return claros.pipeThrough(new TextDecoderStream() as unknown as ReadableWritablePair<string, Uint8Array>)
}

/** Recorre el XML por partes que terminan en cierre, sin tenerlo entero. */
async function* trozos(archivo: Blob, e: Entrada, cierre: RegExp): AsyncGenerator<string> {
  const lector = (await abrir(archivo, e)).getReader()
  let resto = ''
  try {
    for (;;) {
      const { value, done } = await lector.read()
      if (done) break
      const partes = (resto + value).split(cierre)
      resto = partes.pop()!
      yield* partes
    }
  } finally {
    lector.cancel().catch(() => {})
  }
  yield resto
}

async function completo(archivo: Blob, e: Entrada | undefined) {
  if (!e) return ''
  let t = ''
  for await (const p of trozos(archivo, e, /(?!)/)) t += p
  return t
}

const ENTIDADES: Record<string, string> = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'" }
const claro = (t: string) => t.replace(/&(#x?[\da-f]+|\w+);/gi, (todo, n: string) =>
  n[0] === '#' ? String.fromCodePoint(n[1]?.toLowerCase() === 'x' ? parseInt(n.slice(2), 16) : Number(n.slice(1))) : (ENTIDADES[n] ?? todo))
/** Une los <t> de un texto, sin la guía fonética que agrega el japonés. */
const textos = (xml: string) => [...xml.replace(/<(\w+:)?rPh\b[\s\S]*?<\/(\w+:)?rPh>/g, '').matchAll(/<(?:\w+:)?t(?:\s[^>]*)?>([\s\S]*?)<\/(?:\w+:)?t>/g)].map((x) => claro(x[1]!)).join('')
const atributo = (xml: string, nombre: string) => new RegExp(`(?:^|\\s)${nombre}="([^"]*)"`).exec(xml)?.[1]

/** "C12" es la columna 2. */
const columna = (r: string) => [...r.replace(/\d+$/, '')].reduce((n, l) => n * 26 + l.charCodeAt(0) - 64, 0) - 1

async function leerExcel(archivo: Blob, maximo: number): Promise<Celda[][]> {
  try {
    const entradas = await indice(archivo)
    const hoja = entradas.get(await primeraHoja(archivo, entradas))
    if (!hoja) throw danado()
    const comunes: string[] = []
    const e = entradas.get('xl/sharedStrings.xml')
    if (e) for await (const t of trozos(archivo, e, /<\/(?:\w+:)?si>|<(?:\w+:)?si\s*\/>/)) comunes.push(textos(t))

    const filas: Celda[][] = []
    let leidas = 0
    for await (const t of trozos(archivo, hoja, /<\/(?:\w+:)?row>/)) {
      const fila: Celda[] = []
      let sigue = 0
      for (const [, abre = '', dentro = ''] of t.matchAll(/<(?:\w+:)?c((?:\s[^>]*?)?)(?:\/>|>([\s\S]*?)<\/(?:\w+:)?c>)/g)) {
        const r = atributo(abre, 'r')
        const donde = r ? columna(r) : sigue
        sigue = donde + 1
        if (donde >= MAXIMO_COLUMNAS) continue
        fila[donde] = valor(atributo(abre, 't'), dentro, comunes)
      }
      const llena = Array.from(fila, (c) => c ?? '')
      // Las filas vacías pueden no estar escritas en el archivo.
      const abre = [...t.matchAll(/<(?:\w+:)?row\s([^>]*)>/g)].at(-1)?.[1]
      leidas = Number(atributo(abre ?? '', 'r')) || leidas + 1
      if (llena.some((c) => c !== '')) {
        numeroDeFila.set(llena, leidas)
        filas.push(llena)
      }
      comprobar(filas.length, maximo)
    }
    return filas
  } catch (e) {
    throw e instanceof ErrorHoja ? e : danado()
  }
}

function valor(tipo: string | undefined, xml: string, comunes: string[]): Celda {
  if (tipo === 'inlineStr') return textos(xml).trim()
  const v = /<(?:\w+:)?v(?:\s[^>]*)?>([\s\S]*?)<\/(?:\w+:)?v>/.exec(xml)?.[1]
  if (v === undefined || tipo === 'e') return ''
  if (tipo === 's') return (comunes[Number(v)] ?? '').trim()
  if (tipo === 'str') return claro(v).trim()
  const n = Number(v)
  return tipo === 'b' || Number.isNaN(n) ? claro(v).trim() : n
}

async function primeraHoja(archivo: Blob, entradas: Map<string, Entrada>) {
  const libro = await completo(archivo, entradas.get('xl/workbook.xml'))
  const id = /<(?:\w+:)?sheet\s[^>]*?\b\w+:id="([^"]+)"/.exec(libro)?.[1]
  const relaciones = await completo(archivo, entradas.get('xl/_rels/workbook.xml.rels'))
  const destino = [...relaciones.matchAll(/<(?:\w+:)?Relationship\s([^>]*)>/g)].find((x) => atributo(x[1]!, 'Id') === id)
  const ruta = destino && atributo(destino[1]!, 'Target')
  if (!ruta) return 'xl/worksheets/sheet1.xml'
  return ruta.startsWith('/') ? ruta.slice(1) : `xl/${ruta}`
}
