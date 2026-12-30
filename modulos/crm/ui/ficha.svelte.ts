import { comoError, notificar } from '@plataforma/ui'

/** Trae algo al abrir la pantalla y lo vuelve a pedir después de un cambio. */
export function crearFicha<T>(traer: () => Promise<T>) {
  let valor = $state.raw<T | null>(null)
  let error = $state('')
  let pedido = 0

  async function recargar() {
    const este = ++pedido
    try {
      const v = await traer()
      if (este === pedido) [valor, error] = [v, '']
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    }
  }
  $effect(() => { recargar() })

  return {
    get valor() { return valor },
    set valor(v: T | null) { valor = v },
    get error() { return error },
    recargar,
    /** Hace un cambio de un clic y recarga. Si falla, lo dice. */
    async hacer(cambio: () => Promise<unknown>, bien = '') {
      try {
        await cambio()
        if (bien) notificar(bien)
      } catch (e) {
        notificar(comoError(e).message, { tipo: 'error' })
      }
      await recargar()
    },
  }
}
