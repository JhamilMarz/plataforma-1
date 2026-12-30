// Descargar CSV, imprimir y achicar fotos, todo en el navegador.

/** Un texto que empieza como fórmula podría ejecutarse al abrirlo en Excel. */
const celda = (v: string | number) => {
  const t = String(v)
  const seguro = typeof v === 'string' && /^[=+@\t\r]|^-(?![\d.,]+$)/.test(t) ? `'${t}` : t
  return /[";\n\r]/.test(seguro) ? `"${seguro.replaceAll('"', '""')}"` : seguro
}
/** Con punto y coma y marca UTF-8, que es como lo abre bien Excel en español. */
export const aCSV = (filas: (string | number)[][]) => '\ufeff' + filas.map((f) => f.map(celda).join(';')).join('\r\n')

export function descargar(nombre: string, filas: (string | number)[][]) {
  const url = URL.createObjectURL(new Blob([aCSV(filas)], { type: 'text/csv' }))
  const a = document.createElement('a')
  a.href = url
  a.download = nombre
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

/** Número para una celda: con coma decimal, que es lo que espera Excel en español. */
export const paraExcel = (v: string | null | undefined) => (v ?? '').replace('.', ',')

/** Imprime solo un elemento, en una hoja limpia. Desde ahí se guarda en PDF. */
export function imprimir(elemento: HTMLElement, titulo: string) {
  const marco = document.createElement('iframe')
  marco.style.cssText = 'position:fixed;width:0;height:0;border:0'
  document.body.append(marco)
  const d = marco.contentDocument!
  d.title = titulo
  d.body.append(d.importNode(elemento, true))
  for (const e of d.querySelectorAll<HTMLElement>('*')) {
    if (e.hidden) e.hidden = false
  }
  d.body.style.cssText = 'margin:0;font:13px/1.5 system-ui,sans-serif'
  for (const t of d.querySelectorAll('table')) t.style.cssText = 'width:100%;border-collapse:collapse;margin:16px 0'
  for (const c of d.querySelectorAll<HTMLElement>('th,td')) {
    c.style.cssText = `padding:6px 4px;border-bottom:1px solid;text-align:${c.dataset.numero === undefined ? 'left' : 'right'}`
  }
  const ventana = marco.contentWindow!
  ventana.onafterprint = () => setTimeout(() => marco.remove())
  ventana.focus()
  ventana.print()
}

const LADO = 480
/** Un JPEG de hasta 480 píxeles, unos 30 KB. null si no es una imagen. */
export async function achicar(imagen: Blob): Promise<Blob | null> {
  const mapa = await createImageBitmap(imagen).catch(() => null)
  if (!mapa) return null
  const escala = Math.min(1, LADO / Math.max(mapa.width, mapa.height))
  const lienzo = document.createElement('canvas')
  lienzo.width = Math.max(1, Math.round(mapa.width * escala))
  lienzo.height = Math.max(1, Math.round(mapa.height * escala))
  const g = lienzo.getContext('2d')!
  g.fillStyle = 'white' // un PNG transparente quedaría negro
  g.fillRect(0, 0, lienzo.width, lienzo.height)
  g.imageSmoothingQuality = 'high'
  g.drawImage(mapa, 0, 0, lienzo.width, lienzo.height)
  mapa.close()
  return new Promise((listo) => lienzo.toBlob(listo, 'image/jpeg', 0.78))
}
