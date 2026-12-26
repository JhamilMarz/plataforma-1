import { comoError, type Pagina } from '@plataforma/ui'
import { api } from '../api.ts'

/** Lista que se carga por páginas. */
export function crearLista<T>(ruta: string) {
  let items = $state<T[]>([])
  let siguiente = $state<string | null>(null)
  let error = $state('')
  let cargando = $state(false)
  let pedido = 0

  async function cargar(consulta: Record<string, string> = {}, despues: string | null = null) {
    const este = ++pedido
    cargando = true
    error = ''
    try {
      const p = await api.get<Pagina<T>>(ruta, { ...consulta, despues })
      if (este !== pedido) return // llegó tarde: ya hay otra búsqueda
      items = despues ? [...items, ...p.items] : p.items
      siguiente = p.siguiente
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    } finally {
      if (este === pedido) cargando = false
    }
  }
  return {
    get items() { return items },
    get siguiente() { return siguiente },
    get error() { return error },
    get cargando() { return cargando },
    cargar,
  }
}
