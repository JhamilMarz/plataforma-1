export interface Notificacion { id: number; texto: string; tipo: 'bien' | 'error'; accion?: { texto: string; alElegir: () => void } }

let lista = $state<Notificacion[]>([])
let ultimo = 0

export const notificaciones = () => lista
export function quitar(id: number) { lista = lista.filter((n) => n.id !== id) }

/** Mensaje breve que se va solo: notificar('Pedido guardado'). No lo uses para
    un error de un campo ni para algo que la persona deba leer sin falta. */
export function notificar(texto: string, { tipo = 'bien', accion }: { tipo?: Notificacion['tipo']; accion?: Notificacion['accion'] } = {}) {
  const id = ++ultimo
  lista = [...lista.slice(-2), { id, texto, tipo, accion }]
  // Con una acción o un error, hay más tiempo para leer.
  setTimeout(() => quitar(id), accion || tipo === 'error' ? 10_000 : 5000)
}
