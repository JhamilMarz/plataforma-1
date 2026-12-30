// Descarga una tabla para Excel, armada en el navegador.

/** Un texto que empieza como fórmula podría ejecutarse al abrirlo en Excel. */
const celda = (v: string | number) => {
  const t = String(v)
  const seguro = typeof v === 'string' && /^[=+@\t\r]|^-(?![\d.,]+$)/.test(t) ? `'${t}` : t
  return /[";\n\r]/.test(seguro) ? `"${seguro.replaceAll('"', '""')}"` : seguro
}
/** Con punto y coma y marca UTF-8, que es como lo abre bien Excel en español. */
export const aCSV = (filas: (string | number)[][]) => '\ufeff' + filas.map((f) => f.map(celda).join(';')).join('\r\n')
/** Con coma decimal. */
export const paraExcel = (v: string) => v.replace('.', ',')

export function descargar(nombre: string, filas: (string | number)[][]) {
  const url = URL.createObjectURL(new Blob([aCSV(filas)], { type: 'text/csv' }))
  const a = document.createElement('a')
  a.href = url
  a.download = nombre
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}
