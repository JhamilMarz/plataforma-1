// La moneda y el teléfono de la empresa, según lo que eligió al registrarse.

// Donde el navegador solo sabe escribir el código.
const propios: Record<string, string> = { PEN: 'S/', VES: 'Bs', DOP: 'RD$' }

/** Símbolo de una moneda: `simboloMoneda(m.empresa.moneda)` es "Bs" para BOB. */
export function simboloMoneda(codigo: string): string {
  if (propios[codigo]) return propios[codigo]
  try {
    return new Intl.NumberFormat('es', { style: 'currency', currency: codigo, currencyDisplay: 'narrowSymbol' })
      .formatToParts(0).find((p) => p.type === 'currency')?.value ?? codigo
  } catch {
    return codigo
  }
}

const telefonos: Record<string, string> = {
  '51': 'Lima', '52': 'Mexico_City Cancun Merida Monterrey Matamoros Chihuahua Ciudad_Juarez Ojinaga Hermosillo Mazatlan Bahia_Banderas Tijuana',
  '53': 'Havana', '54': 'Buenos_Aires', '55': 'Sao_Paulo Manaus Fortaleza Recife Bahia Belem Cuiaba Porto_Velho Rio_Branco Campo_Grande Maceio Araguaina Boa_Vista Noronha Santarem Eirunepe',
  '56': 'Santiago Punta_Arenas Coyhaique', '57': 'Bogota', '58': 'Caracas', '502': 'Guatemala', '503': 'El_Salvador', '504': 'Tegucigalpa',
  '505': 'Managua', '506': 'Costa_Rica', '507': 'Panama', '591': 'La_Paz', '593': 'Guayaquil', '595': 'Asuncion', '598': 'Montevideo',
  '1': 'Santo_Domingo Puerto_Rico New_York Detroit Chicago Denver Phoenix Los_Angeles Anchorage Honolulu Toronto Vancouver Edmonton Winnipeg Halifax Regina St_Johns',
}
/** Código de teléfono del país de una zona horaria: "591" para America/La_Paz.
    Vacío si no se sabe. */
export function codigoTelefono(zona: string): string {
  if (zona.startsWith('America/Argentina/')) return '54'
  const ciudad = zona.split('/').at(-1)!
  return Object.keys(telefonos).find((c) => telefonos[c]!.split(' ').includes(ciudad)) ?? ''
}
