/** Busca la pantalla de una ruta. Una ruta fija gana a una con variables. */
export function buscarPantalla<T>(pantallas: Record<string, T>, ruta: string): { pantalla: T; params: Record<string, string> } | null {
  const partes = segmentos(ruta)
  let mejor: { pantalla: T; params: Record<string, string>; variables: number } | null = null
  for (const [patron, pantalla] of Object.entries(pantallas)) {
    const p = segmentos(patron)
    if (p.length !== partes.length) continue
    const params: Record<string, string> = {}
    const coincide = p.every((s, i) => {
      if (!s.startsWith(':')) return s === partes[i]
      params[s.slice(1)] = partes[i]!
      return true
    })
    const variables = Object.keys(params).length
    if (coincide && (!mejor || variables < mejor.variables)) mejor = { pantalla, params, variables }
  }
  return mejor
}

function segmentos(ruta: string): string[] {
  return ruta.split('/').filter(Boolean)
}

/** Separa /t/{empresa}/m/{modulo}/{ruta}. */
export function leerUrl(camino: string): { empresa: string; modulo: string; ruta: string } | null {
  const m = /^\/t\/([^/]+)\/m\/([^/]+)(\/.*)?$/.exec(camino)
  return m ? { empresa: m[1]!, modulo: m[2]!, ruta: m[3] ?? '/' } : null
}
