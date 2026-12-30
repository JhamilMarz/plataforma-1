// El catálogo y lo propio de la persona. Se pide una vez y queda en memoria:
// buscar, ordenar y agrupar no vuelven a consultar al servidor.
import { SvelteSet } from 'svelte/reactivity'
import { comoError, notificar, type ContextoModulo } from '@plataforma/ui'
import { agruparAlbumes, agruparArtistas } from './catalogo.ts'
import type { Biblioteca as Datos, Cancion, DatosCancion, DatosLista, Lista } from './tipos.gen.ts'

const VIGENCIA = 5 * 60_000

class Biblioteca {
  m!: ContextoModulo
  canciones = $state.raw<Cancion[]>([])
  listas = $state.raw<Lista[]>([])
  cargando = $state(true)
  error = $state('')
  porId = $derived(new Map(this.canciones.map((c) => [c.id, c])))
  albumes = $derived(agruparAlbumes(this.canciones))
  artistas = $derived(agruparArtistas(this.canciones))
  favoritas = $derived(this.canciones.filter((c) => c.favorita).sort((a, b) => b.favorita!.localeCompare(a.favorita!)))
  /** Lo que se está guardando, para no enviar dos veces el mismo clic. */
  ocupadas = new SvelteSet<string>()
  #clave = ''
  #pedida = 0

  /** Se llama al abrir cada pantalla. Devuelve si cambió la empresa o la persona. */
  usar(m: ContextoModulo): boolean {
    const clave = `${m.empresa.id}/${m.usuario.id}`
    const otra = clave !== this.#clave
    this.m = m
    if (otra) {
      this.#clave = clave
      this.canciones = []
      this.listas = []
      this.cargando = true
      this.#pedida = 0
    }
    if (Date.now() - this.#pedida > VIGENCIA) void this.cargar()
    return otra
  }

  async cargar() {
    const clave = this.#clave
    this.#pedida = Date.now()
    try {
      const b = await this.m.api.get<Datos>('/')
      if (clave !== this.#clave) return
      this.canciones = b.canciones
      this.listas = b.listas
      this.error = ''
    } catch (e) {
      if (clave !== this.#clave) return
      this.#pedida = 0
      this.error = comoError(e).message
    } finally {
      if (clave === this.#clave) this.cargando = false
    }
  }

  buscar(ids: string[]): Cancion[] {
    return ids.flatMap((id) => this.porId.get(id) ?? [])
  }

  url = (ruta: string) => this.m.api.url(ruta)
  puedeAdministrar = () => this.m.puede('musica.administrar')

  agregarCancion(c: Cancion) {
    this.canciones = [c, ...this.canciones.filter((x) => x.id !== c.id)]
  }
  #cambiar(id: string, c: Partial<Cancion>) {
    this.canciones = this.canciones.map((x) => (x.id === id ? { ...x, ...c } : x))
  }
  #ponerLista(l: Lista) {
    this.listas = [...this.listas.filter((x) => x.id !== l.id), l].sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
  }

  async gusta(c: Cancion) {
    if (this.ocupadas.has(c.id)) return
    this.ocupadas.add(c.id)
    // Se ve al instante, y vuelve atrás si no se pudo guardar.
    this.#cambiar(c.id, { favorita: c.favorita ? null : new Date().toISOString() })
    try {
      await this.m.api.put(`/canciones/${c.id}/favorita`, { favorita: !c.favorita })
    } catch (e) {
      this.#cambiar(c.id, { favorita: c.favorita })
      notificar(comoError(e).message, { tipo: 'error' })
    } finally {
      this.ocupadas.delete(c.id)
    }
  }

  async escuchada(id: string) {
    try {
      await this.m.api.post(`/canciones/${id}/reproduccion`, {})
      const c = this.porId.get(id)
      if (c) this.#cambiar(id, { veces: c.veces + 1, ultima: new Date().toISOString() })
    } catch { /* el historial no vale una interrupción */ }
  }

  async corregir(id: string, d: DatosCancion) {
    const c = await this.m.api.put<Cancion>(`/canciones/${id}`, d)
    this.#cambiar(id, c)
  }
  async cambiarPortada(id: string, jpeg: Blob) {
    const c = await this.m.api.subir<Cancion>(`/canciones/${id}/portada`, jpeg)
    this.#cambiar(id, { portada: c.portada })
  }
  async eliminar(id: string) {
    await this.m.api.delete(`/canciones/${id}`)
    this.canciones = this.canciones.filter((x) => x.id !== id)
    this.listas = this.listas.map((l) => ({ ...l, canciones: l.canciones.filter((x) => x !== id) }))
  }

  async crearLista(d: DatosLista, canciones: string[] = []): Promise<Lista> {
    const l = await this.m.api.post<Lista>('/listas', d)
    this.#ponerLista(l)
    if (canciones.length > 0) await this.agregarALista(l.id, canciones)
    return l
  }
  async cambiarLista(id: string, d: DatosLista) {
    this.#ponerLista(await this.m.api.put<Lista>(`/listas/${id}`, d))
  }
  async eliminarLista(id: string) {
    await this.m.api.delete(`/listas/${id}`)
    this.listas = this.listas.filter((l) => l.id !== id)
  }
  async agregarALista(id: string, canciones: string[]) {
    this.#ponerLista(await this.m.api.post<Lista>(`/listas/${id}/canciones`, { canciones }))
  }
  async ordenarLista(l: Lista, canciones: string[]) {
    this.#ponerLista({ ...l, canciones })
    try {
      this.#ponerLista(await this.m.api.put<Lista>(`/listas/${l.id}/canciones`, { canciones }))
    } catch (e) {
      this.#ponerLista(l)
      notificar(comoError(e).message, { tipo: 'error' })
    }
  }
}

export const biblioteca = new Biblioteca()

/** Ventanas que se abren desde cualquier canción. Las muestra Barra. */
class Ventanas {
  elegirLista = $state.raw<string[] | null>(null)
  editar = $state.raw<Cancion | null>(null)
  eliminar = $state.raw<Cancion | null>(null)
}
export const ventanas = new Ventanas()
