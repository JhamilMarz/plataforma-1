// La cola de reproducción, sin pantalla ni audio. Cada función devuelve otra
// cola: no modifica la que recibe.

export interface Cola {
  actual: string | null
  /** Las canciones de donde se eligió (un álbum, una lista), en su orden. */
  origen: string[]
  /** El mismo contenido en el orden en que suena. Con aleatorio, mezclado. */
  orden: string[]
  /** Lugar en `orden` de la última que sonó desde ahí. */
  pos: number
  /** Agregadas a mano: suenan antes que el resto. */
  manual: string[]
}

export type Repetir = 'no' | 'todas' | 'una'
type Azar = () => number

export const vacia: Cola = { actual: null, origen: [], orden: [], pos: -1, manual: [] }

export function mezclar(ids: string[], azar: Azar = Math.random): string[] {
  const r = [...ids]
  for (let i = r.length - 1; i > 0; i--) {
    const j = Math.floor(azar() * (i + 1))
    ;[r[i], r[j]] = [r[j]!, r[i]!]
  }
  return r
}

/** Empieza por la elegida o, sin elegir, por la primera (al azar si es aleatorio). */
export function empezar(ids: string[], elegida: string | null, aleatorio: boolean, azar?: Azar): Cola {
  if (ids.length === 0) return vacia
  if (!aleatorio) {
    const pos = Math.max(0, elegida ? ids.indexOf(elegida) : 0)
    return { actual: ids[pos]!, origen: ids, orden: ids, pos, manual: [] }
  }
  const primera = elegida ?? mezclar(ids, azar)[0]!
  return { actual: primera, origen: ids, orden: [primera, ...mezclar(ids.filter((x) => x !== primera), azar)], pos: 0, manual: [] }
}

/** La que sigue, o null si se terminó. `solo` es que la anterior acabó sola:
    únicamente ahí cuenta repetir una. */
export function siguiente(c: Cola, repetir: Repetir, aleatorio: boolean, solo: boolean, azar?: Azar): Cola | null {
  if (!c.actual) return null
  if (solo && repetir === 'una') return c
  if (c.manual.length > 0) return { ...c, actual: c.manual[0]!, manual: c.manual.slice(1) }
  if (c.pos + 1 < c.orden.length) return { ...c, pos: c.pos + 1, actual: c.orden[c.pos + 1]! }
  if (repetir === 'no' || c.origen.length === 0) return null
  return { ...empezar(c.origen, null, aleatorio, azar) }
}

/** La anterior. Desde una agregada a mano, vuelve a la que sonaba antes. */
export function anterior(c: Cola): Cola {
  if (c.pos < 0) return c
  const pos = c.actual === c.orden[c.pos] ? Math.max(0, c.pos - 1) : c.pos
  return { ...c, pos, actual: c.orden[pos]! }
}

/** Enciende o apaga el orden aleatorio sin cortar la que suena. */
export function cambiarOrden(c: Cola, aleatorio: boolean, azar?: Azar): Cola {
  const ultima = c.orden[c.pos]
  if (ultima === undefined) return c
  if (!aleatorio) return { ...c, orden: c.origen, pos: Math.max(0, c.origen.indexOf(ultima)) }
  return { ...c, orden: [ultima, ...mezclar(c.origen.filter((x) => x !== ultima), azar)], pos: 0 }
}

/** Todo lo que falta sonar, en orden. */
export const proximas = (c: Cola): string[] => [...c.manual, ...c.orden.slice(c.pos + 1)]

/** Reemplaza lo que falta. Las primeras `manuales` son las agregadas a mano. */
function conProximas(c: Cola, ids: string[], manuales: number): Cola {
  return { ...c, manual: ids.slice(0, manuales), orden: [...c.orden.slice(0, c.pos + 1), ...ids.slice(manuales)] }
}

export function agregar(c: Cola, ids: string[], enseguida: boolean): Cola {
  if (!c.actual) return empezar(ids, null, false)
  return { ...c, manual: enseguida ? [...ids, ...c.manual] : [...c.manual, ...ids] }
}

export function quitar(c: Cola, i: number): Cola {
  const manuales = c.manual.length - (i < c.manual.length ? 1 : 0)
  return conProximas(c, proximas(c).toSpliced(i, 1), manuales)
}

export function mover(c: Cola, desde: number, hasta: number): Cola {
  const ids = proximas(c)
  if (desde === hasta || !(desde in ids) || !(hasta in ids)) return c
  let manuales = c.manual.length
  if (desde < manuales && hasta >= manuales) manuales--
  else if (desde >= manuales && hasta < manuales) manuales++
  return conProximas(c, ids.toSpliced(desde, 1).toSpliced(hasta, 0, ids[desde]!), manuales)
}

/** Salta a una de las que faltan. Las de antes se descartan. */
export function saltar(c: Cola, i: number): Cola {
  if (i < c.manual.length) return { ...c, actual: c.manual[i]!, manual: c.manual.slice(i + 1) }
  const pos = c.pos + 1 + i - c.manual.length
  return pos < c.orden.length ? { ...c, manual: [], pos, actual: c.orden[pos]! } : c
}

/** Quita de lo que falta las canciones que ya no existen. */
export function depurar(c: Cola, existe: (id: string) => boolean): Cola {
  const antes = c.orden.slice(0, c.pos + 1).filter(existe)
  return { ...c, origen: c.origen.filter(existe), orden: [...antes, ...c.orden.slice(c.pos + 1).filter(existe)], pos: antes.length - 1, manual: c.manual.filter(existe) }
}
