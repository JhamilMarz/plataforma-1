/** Un límite null es sin límite. Corresponde a limites. */
export interface Limites { personas: number | null; registros: number | null; movimientos: number | null; espacio_mb: number | null }
export interface Plan extends Limites { id: string; nombre: string; detalle: string; dias: number | null }
export interface Medida { id: keyof Limites; usado: number; limite: number | null }

/** Desde este porcentaje conviene avisar. */
export const AVISO = 80

export const medidas: { id: keyof Limites; texto: string; corto: string }[] = [
  { id: 'personas', texto: 'Personas', corto: 'personas' },
  { id: 'registros', texto: 'Registros guardados', corto: 'registros' },
  { id: 'movimientos', texto: 'Movimientos de este mes', corto: 'movimientos al mes' },
  { id: 'espacio_mb', texto: 'Espacio en archivos', corto: 'en archivos' },
]

const numero = new Intl.NumberFormat('es', { maximumFractionDigits: 1, useGrouping: 'always' })

export function cantidad(id: keyof Limites, n: number): string {
  if (id !== 'espacio_mb') return numero.format(n)
  return n >= 1000 ? `${numero.format(n / 1000)} GB` : `${numero.format(n)} MB`
}

export const porcentaje = (m: Medida) => (m.limite === null ? 0 : Math.floor((m.usado * 100) / m.limite))
export const mayor = (uso: Medida[]) => Math.max(...uso.map(porcentaje))

/** "2.000 registros", o "Registros sin límite". */
export function describir(l: Limites): string[] {
  return medidas.map(({ id, corto }) => {
    const n = l[id]
    if (n === null) return `Sin límite de ${id === 'espacio_mb' ? 'espacio' : id}`
    return `${cantidad(id, n)} ${n === 1 && id === 'personas' ? 'persona' : corto}`
  })
}

const dia = new Intl.DateTimeFormat('es', { dateStyle: 'long', timeZone: 'UTC' })
/** De AAAA-MM-DD a "13 de enero de 2027". */
export const escribirDia = (f: string) => dia.format(new Date(f))
