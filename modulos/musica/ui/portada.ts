// Saca la portada que viene dentro de un mp3 y la achica. Se hace aquí y no en
// el servidor, para no gastar su memoria.

/** Busca la imagen en las etiquetas ID3v2 (APIC o PIC). null si no hay. */
export function buscarImagen(b: Uint8Array): Uint8Array<ArrayBuffer> | null {
  if (b[0] !== 0x49 || b[1] !== 0x44 || b[2] !== 0x33) return null
  const version = b[3]!
  const marcas = b[5]!
  const seguro = (d: Uint8Array, i: number) => (d[i]! << 21) | (d[i + 1]! << 14) | (d[i + 2]! << 7) | d[i + 3]!
  const entero = (d: Uint8Array, i: number) => ((d[i]! << 24) | (d[i + 1]! << 16) | (d[i + 2]! << 8) | d[i + 3]!) >>> 0
  if (version < 2 || version > 4) return null
  let d = b.subarray(10, 10 + seguro(b, 6))
  if (marcas & 0x80 && version < 4) d = sinRelleno(d)
  let i = 0
  if (marcas & 0x40 && version > 2) i = version === 4 ? seguro(d, 0) : entero(d, 0) + 4
  const cabecera = version === 2 ? 6 : 10
  while (i + cabecera <= d.length && d[i] !== 0) {
    const id = String.fromCharCode(...d.subarray(i, i + (version === 2 ? 3 : 4)))
    const largo = version === 2 ? (d[i + 3]! << 16) | (d[i + 4]! << 8) | d[i + 5]! : version === 3 ? entero(d, i + 4) : seguro(d, i + 4)
    const propias = version === 2 ? 0 : d[i + 9]!
    i += cabecera
    if (id === 'APIC' || id === 'PIC') {
      let x = d.subarray(i, i + largo)
      if (version === 4 && propias & 1) x = x.subarray(4)
      if (version === 4 && propias & 2) x = sinRelleno(x)
      return contenido(x, version)
    }
    i += largo
  }
  return null
}

/** Salta el tipo y la descripción que van antes de la imagen. */
function contenido(x: Uint8Array, version: number): Uint8Array<ArrayBuffer> | null {
  let i = 4
  if (version > 2) for (i = 1; i < x.length && x[i] !== 0; ) i++
  if (version > 2) i++
  i++ // tipo de imagen
  if (x[0] === 1 || x[0] === 2) {
    while (i + 1 < x.length && (x[i] !== 0 || x[i + 1] !== 0)) i += 2
    i += 2
  } else {
    while (i < x.length && x[i] !== 0) i++
    i++
  }
  return i < x.length ? x.slice(i) as Uint8Array<ArrayBuffer> : null
}

function sinRelleno(d: Uint8Array): Uint8Array {
  return d.filter((v, i) => !(v === 0 && d[i - 1] === 0xff))
}

const LADO = 480

/** Devuelve un JPEG de hasta 480 píxeles, o null si no es una imagen. */
export async function achicar(imagen: Blob): Promise<Blob | null> {
  const mapa = await createImageBitmap(imagen).catch(() => null)
  if (!mapa) return null
  const escala = Math.min(1, LADO / Math.max(mapa.width, mapa.height))
  const lienzo = document.createElement('canvas')
  lienzo.width = Math.max(1, Math.round(mapa.width * escala))
  lienzo.height = Math.max(1, Math.round(mapa.height * escala))
  const g = lienzo.getContext('2d')!
  g.imageSmoothingQuality = 'high'
  g.drawImage(mapa, 0, 0, lienzo.width, lienzo.height)
  mapa.close()
  return new Promise((listo) => lienzo.toBlob(listo, 'image/jpeg', 0.85))
}

/** La portada de un mp3, lista para subir. */
export async function portadaDe(mp3: File): Promise<Blob | null> {
  const cab = new Uint8Array(await mp3.slice(0, 10).arrayBuffer())
  if (cab.length < 10) return null
  const largo = 10 + ((cab[6]! << 21) | (cab[7]! << 14) | (cab[8]! << 7) | cab[9]!)
  const imagen = buscarImagen(new Uint8Array(await mp3.slice(0, Math.min(largo, 20 << 20)).arrayBuffer()))
  return imagen && achicar(new Blob([imagen]))
}
