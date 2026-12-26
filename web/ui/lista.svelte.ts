import { untrack } from 'svelte'
import { comoError } from './api.ts'
import type { Pagina } from './contrato.ts'

export const POR_PAGINA = [10, 25, 50, 100]
const CLAVE = 'por-pagina'

function leerPorPagina() {
  try {
    const n = Number(localStorage.getItem(CLAVE))
    return POR_PAGINA.includes(n) ? n : 25
  } catch {
    return 25
  }
}

type Filtros = Record<string, string>

/** Lista por páginas, para <Paginador>. Se llama al iniciar la pantalla. */
export function crearLista<T>(
  /** Pide una página: (consulta) => m.api.get('/', consulta). */
  traer: (consulta: Record<string, string | number | null>) => Promise<Pagina<T>>,
  opciones: {
    /** Al cambiar, vuelve a la primera página: () => ({ q: busca.trim() }). */
    filtros?: () => Filtros
    /** Cuántos hay en total. Solo se pide si la persona lo pulsa. */
    contar?: (filtros: Filtros) => Promise<number>
  } = {},
) {
  let items = $state.raw<T[]>([])
  let siguiente = $state<string | null>(null)
  let error = $state('')
  let cargando = $state(true)
  let porPagina = $state(leerPorPagina())
  let total = $state<number | null>(null)
  // Dónde empieza cada página visitada. Con esto se puede volver atrás.
  let inicios = $state.raw<(string | null)[]>([null])
  let pedido = 0
  let vuelta = 0
  const filtros = $derived(opciones.filtros?.() ?? {})

  async function ir(destino: (string | null)[]) {
    const este = ++pedido
    cargando = true
    error = ''
    try {
      const p = await traer({ ...filtros, despues: destino.at(-1)!, limite: porPagina })
      if (este !== pedido) return // llegó tarde: ya se pidió otra cosa
      // La página quedó vacía, por ejemplo al borrar su última fila.
      if (p.items.length === 0 && destino.length > 1) return await ir(destino.slice(0, -1))
      items = p.items
      siguiente = p.siguiente
      inicios = destino
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    } finally {
      if (este === pedido) cargando = false
    }
  }
  function olvidarTotal() {
    vuelta++
    total = null
  }

  let primera = true
  $effect(() => {
    filtros
    // Al escribir en una búsqueda, espera a que la persona termine.
    const espera = setTimeout(() => { olvidarTotal(); ir([null]) }, untrack(() => primera) ? 0 : 250)
    primera = false
    return () => clearTimeout(espera)
  })

  return {
    get items() { return items },
    get error() { return error },
    get cargando() { return cargando },
    get porPagina() { return porPagina },
    set porPagina(n: number) {
      porPagina = n
      try { localStorage.setItem(CLAVE, String(n)) } catch { /* dura hasta recargar */ }
      ir([null])
    },
    /** Posición de la primera fila de esta página, desde 1. */
    get desde() { return (inicios.length - 1) * porPagina + 1 },
    get total() { return total },
    get puedeContar() { return Boolean(opciones.contar) },
    async contar() {
      const esta = ++vuelta
      try {
        const n = await opciones.contar!($state.snapshot(filtros))
        if (esta === vuelta) total = n
      } catch (e) {
        if (esta === vuelta) error = comoError(e).message
      }
    },
    get haySiguiente() { return siguiente !== null },
    get hayAnterior() { return inicios.length > 1 },
    siguiente: () => ir([...inicios, siguiente]),
    anterior: () => ir(inicios.slice(0, -1)),
    /** Vuelve a pedir la página actual, después de cambiar algo. */
    recargar: () => { olvidarTotal(); return ir(inicios) },
  }
}
export type Lista = Omit<ReturnType<typeof crearLista>, 'items'> & { readonly items: unknown[] }
