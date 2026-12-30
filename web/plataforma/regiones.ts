// Países donde se ofrece, con su moneda y sus zonas horarias. La primera zona es
// la principal. Los nombres los pone el navegador.
const paises: Record<string, [moneda: string, ...zonas: string[]]> = {
  AR: ['ARS', 'America/Argentina/Buenos_Aires'],
  BO: ['BOB', 'America/La_Paz'],
  BR: ['BRL', 'America/Sao_Paulo', 'America/Manaus', 'America/Fortaleza', 'America/Recife', 'America/Bahia', 'America/Belem', 'America/Cuiaba', 'America/Porto_Velho', 'America/Rio_Branco'],
  CA: ['CAD', 'America/Toronto', 'America/Vancouver', 'America/Edmonton', 'America/Winnipeg', 'America/Halifax'],
  CL: ['CLP', 'America/Santiago', 'America/Punta_Arenas'],
  CO: ['COP', 'America/Bogota'],
  CR: ['CRC', 'America/Costa_Rica'],
  CU: ['CUP', 'America/Havana'],
  DO: ['DOP', 'America/Santo_Domingo'],
  EC: ['USD', 'America/Guayaquil'],
  GT: ['GTQ', 'America/Guatemala'],
  HN: ['HNL', 'America/Tegucigalpa'],
  MX: ['MXN', 'America/Mexico_City', 'America/Cancun', 'America/Monterrey', 'America/Chihuahua', 'America/Hermosillo', 'America/Mazatlan', 'America/Tijuana'],
  NI: ['NIO', 'America/Managua'],
  PA: ['USD', 'America/Panama'],
  PE: ['PEN', 'America/Lima'],
  PR: ['USD', 'America/Puerto_Rico'],
  PY: ['PYG', 'America/Asuncion'],
  SV: ['USD', 'America/El_Salvador'],
  US: ['USD', 'America/New_York', 'America/Chicago', 'America/Denver', 'America/Phoenix', 'America/Los_Angeles', 'America/Anchorage', 'Pacific/Honolulu'],
  UY: ['UYU', 'America/Montevideo'],
  VE: ['VES', 'America/Caracas'],
}

interface Opcion { id: string; texto: string }
const porTexto = (a: Opcion, b: Opcion) => a.texto.localeCompare(b.texto, 'es')
const nombrePais = new Intl.DisplayNames('es', { type: 'region' })
const nombreMoneda = new Intl.DisplayNames('es', { type: 'currency' })
const mayuscula = (t: string) => t.charAt(0).toUpperCase() + t.slice(1)

export const opcionesPais: Opcion[] = Object.keys(paises).map((id) => ({ id, texto: nombrePais.of(id) ?? id })).sort(porTexto)

/** Con la moneda actual, por si no es de la lista. */
export function opcionesMoneda(actual: string): Opcion[] {
  const ids = new Set([actual, ...Object.values(paises).map(([m]) => m)])
  return [...ids].map((id) => ({ id, texto: `${mayuscula(nombreMoneda.of(id) ?? id)} (${id})` })).sort(porTexto)
}

export function opcionesZona(actual: string): Opcion[] {
  const lista = Object.entries(paises).flatMap(([p, [, ...zonas]]) =>
    zonas.map((id) => ({ id, texto: zonas.length > 1 ? `${nombrePais.of(p)}: ${ciudad(id)}` : (nombrePais.of(p) ?? id) })))
  if (!lista.some((z) => z.id === actual)) lista.push({ id: actual, texto: actual })
  return lista.sort(porTexto)
}
const ciudad = (zona: string) => zona.split('/').at(-1)!.replaceAll('_', ' ')

/** El país según la zona horaria del equipo, sin pedir la ubicación. Si no se
    reconoce, el del idioma, o ''. */
export function paisProbable(zona: string, idioma: string): string {
  const porZona = Object.entries(paises).find(([, [, ...zonas]]) => zonas.includes(zona))
  if (porZona) return porZona[0]
  if (/^America\/(Argentina\/|Buenos_Aires$|Cordoba$|Mendoza$)/.test(zona)) return 'AR'
  const region = /-([A-Z]{2})\b/.exec(idioma)?.[1] ?? ''
  return region in paises ? region : ''
}

/** Moneda y zona de un país. Respeta la zona del equipo si es de ese país. */
export function regionDe(pais: string, zona: string): { moneda: string; zona: string } {
  const [moneda, principal, ...otras] = paises[pais]!
  return { moneda, zona: otras.includes(zona) ? zona : principal! }
}
