// Reconoce qué columna del archivo es cada dato, y arma las filas que se envían.
import type { Celda } from './hoja.ts'
import { aDecimal, redondear, separadorDeMiles } from './numeros.ts'
import type { FilaImportada } from './tipos.gen.ts'

export type Dato = keyof FilaImportada
/** decimales: el dato es un número. otros: cómo se llama en otros archivos. */
export const DATOS: { id: Dato; texto: string; decimales?: number; otros: string[] }[] = [
  { id: 'nombre', texto: 'Nombre', otros: ['producto', 'articulo', 'item', 'item name', 'name', 'product', 'descripcion', 'nome', 'produto', 'detalle'] },
  { id: 'sku', texto: 'SKU', otros: ['codigo', 'code', 'referencia', 'ref', 'codigo interno', 'codigo producto', 'clave', 'cod'] },
  { id: 'codigo', texto: 'Código de barras', otros: ['barras', 'codigo barras', 'barcode', 'ean', 'upc', 'gtin', 'codigo de barra', 'cod barras'] },
  { id: 'categoria', texto: 'Categoría', otros: ['category', 'rubro', 'familia', 'grupo', 'linea', 'category name', 'tipo'] },
  { id: 'unidad', texto: 'Unidad', otros: ['unit', 'unidad de medida', 'medida', 'um', 'unidade', 'usage unit'] },
  { id: 'precio', texto: 'Precio de venta', decimales: 2, otros: ['precio', 'price', 'rate', 'selling price', 'pvp', 'precio unitario', 'preco', 'venta', 'p venta', 'precio vta', 'precio publico'] },
  { id: 'costo', texto: 'Costo', decimales: 4, otros: ['cost', 'coste', 'purchase rate', 'cost price', 'precio de compra', 'precio compra', 'custo', 'p compra', 'p costo', 'costo unitario', 'purchase price'] },
  { id: 'existencia', texto: 'Existencia', decimales: 3, otros: ['stock', 'cantidad', 'existencias', 'stock on hand', 'quantity', 'qty', 'opening stock', 'inventario', 'saldo', 'estoque', 'quantidade', 'stock actual'] },
  { id: 'minimo', texto: 'Mínimo', decimales: 3, otros: ['stock minimo', 'existencia minima', 'reorder point', 'reorder level', 'punto de reorden', 'min', 'minima', 'estoque minimo'] },
]

const plano = (t: Celda) => String(t).normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim()

/** Fila de los títulos: la primera de las diez iniciales con un dato conocido. */
export function filaDeTitulos(filas: Celda[][]): number {
  const n = filas.slice(0, 10).findIndex((f) => reconocer(f).filter(Boolean).length >= Math.min(2, f.filter((c) => c !== '').length))
  return Math.max(0, n)
}

/** Qué dato es cada columna, o '' si no se usa. */
export function reconocer(titulos: Celda[]): (Dato | '')[] {
  const libres = new Set(DATOS.map((d) => d.id))
  const r: (Dato | '')[] = titulos.map(() => '')
  const tomar = (sirve: (t: string, d: (typeof DATOS)[number]) => boolean) => titulos.forEach((t, i) => {
    const d = r[i] ? undefined : DATOS.find((x) => libres.has(x.id) && sirve(plano(t), x))
    if (d) { r[i] = d.id; libres.delete(d.id) }
  })
  tomar((t, d) => t === plano(d.texto))
  // En orden de preferencia: «Código» es el SKU, salvo que ya haya uno.
  for (let k = 0; k < 20; k++) tomar((t, d) => t !== '' && t === d.otros[k])
  return r
}

/** Convierte las filas del archivo en lo que recibe el servidor. */
export function armar(filas: Celda[][], columnas: (Dato | '')[]): FilaImportada[] {
  const usadas = columnas.flatMap((id, i) => {
    const d = DATOS.find((x) => x.id === id)
    if (!d) return []
    const textos = d.decimales === undefined ? [] : filas.map((f) => f[i]).filter((c) => typeof c === 'string')
    return [{ i, d, miles: separadorDeMiles(textos) }]
  })
  return filas.map((f) => {
    const r: FilaImportada = {}
    for (const { i, d, miles } of usadas) {
      const c = f[i]
      if (c === undefined || c === '') continue
      if (d.decimales === undefined) { r[d.id] = String(c).slice(0, 300); continue }
      const n = typeof c === 'number' ? String(c) : aDecimal(c, miles)
      // Lo que no es un número se envía tal cual, para que el servidor lo señale.
      r[d.id] = n === null ? String(c).slice(0, 40) : redondear(Number(n), d.decimales)
    }
    return r
  })
}
