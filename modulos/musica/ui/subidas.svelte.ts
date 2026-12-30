// La fila de subidas. Va de a una, para no saturar al servidor ni la conexión,
// y sigue aunque se cambie de pantalla.
import { comoError } from '@plataforma/ui'
import { biblioteca } from './biblioteca.svelte.ts'
import { portadaDe } from './portada.ts'
import type { Cancion } from './tipos.gen.ts'

export interface Subida {
  archivo: File
  estado: 'espera' | 'subiendo' | 'lista' | 'repetida' | 'error'
  avance: number
  error: string
}

class Subidas {
  todas = $state<Subida[]>([])
  terminadas = $derived(this.todas.filter((s) => s.estado !== 'espera' && s.estado !== 'subiendo').length)
  activa = $derived(this.terminadas < this.todas.length)
  /** De 0 a 1, según el peso de los archivos. */
  avance = $derived.by(() => {
    const total = this.todas.reduce((t, s) => t + s.archivo.size, 0)
    return total && this.todas.reduce((t, s) => t + s.archivo.size * s.avance, 0) / total
  })
  #trabajando = false

  /** Devuelve cuántos archivos no son mp3. */
  agregar(archivos: File[]): number {
    const mp3 = archivos.filter((f) => /\.mp3$/i.test(f.name))
    if (!this.activa) this.todas = []
    this.todas.push(...mp3.map((archivo): Subida => ({ archivo, estado: 'espera', avance: 0, error: '' })))
    void this.#trabajar()
    return archivos.length - mp3.length
  }

  reintentar() {
    for (const s of this.todas) if (s.estado === 'error') Object.assign(s, { estado: 'espera', avance: 0, error: '' })
    void this.#trabajar()
  }

  cancelar() { this.todas = this.todas.filter((s) => s.estado === 'subiendo') }
  cerrar() { if (!this.activa) this.todas = [] }

  async #trabajar() {
    if (this.#trabajando) return
    this.#trabajando = true
    // Se queda con la empresa donde empezó, aunque se abra otra.
    const { m } = biblioteca
    try {
      for (let s; (s = this.todas.find((x) => x.estado === 'espera')); ) {
        s.estado = 'subiendo'
        try {
          let c = await m.api.subir<Cancion>(`/canciones?nombre=${encodeURIComponent(s.archivo.name)}`, s.archivo, (p) => (s!.avance = p))
          const portada = await portadaDe(s.archivo).catch(() => null)
          // Sin portada la canción igual sirve, y se puede poner después.
          if (portada) c = await m.api.subir<Cancion>(`/canciones/${c.id}/portada`, portada).catch(() => c)
          if (m.empresa.id === biblioteca.m.empresa.id) biblioteca.agregarCancion(c)
          s.estado = 'lista'
        } catch (e) {
          const { estado, message } = comoError(e)
          s.estado = estado === 409 && message.includes('ya está') ? 'repetida' : 'error'
          s.error = message
          // Sin espacio, sin permiso o sin sesión, las demás fallarían igual.
          if ([401, 403, 507].includes(estado)) for (const x of this.todas) if (x.estado === 'espera') Object.assign(x, { estado: 'error', error: message })
        }
        s.avance = 1
      }
    } finally {
      this.#trabajando = false
    }
  }
}

export const subidas = new Subidas()
