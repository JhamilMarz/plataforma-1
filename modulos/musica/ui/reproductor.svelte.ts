// El reproductor. Hay uno solo y no depende de la pantalla abierta, así que la
// música sigue al navegar.
import { notificar } from '@plataforma/ui'
import { biblioteca } from './biblioteca.svelte.ts'
import { nombreArtista } from './catalogo.ts'
import * as cola from './cola.ts'
import type { Cancion } from './tipos.gen.ts'

/** De dónde se eligió: el nombre y la pantalla de un álbum, una lista... */
export interface Origen { nombre: string; ruta: string }

class Reproductor {
  cola = $state.raw<cola.Cola>(cola.vacia)
  origen = $state.raw<Origen | null>(null)
  sonando = $state(false)
  esperando = $state(false)
  posicion = $state(0)
  duracion = $state(0)
  volumen = $state(1)
  silencio = $state(false)
  aleatorio = $state(false)
  repetir = $state<cola.Repetir>('no')
  /** Cuándo se apaga solo: una hora, o al terminar la canción. */
  apagado = $state<number | 'cancion' | null>(null)
  actual = $derived(this.cola.actual ? biblioteca.porId.get(this.cola.actual) ?? null : null)
  proximas = $derived(cola.proximas(this.cola))

  #audio: HTMLAudioElement | null = null
  #oido = 0
  #ultimoInstante = 0
  #contada = false
  #fallos = 0

  #elemento(): HTMLAudioElement {
    if (this.#audio) return this.#audio
    const a = new Audio()
    a.preload = 'auto'
    a.ontimeupdate = () => this.#avanzar(a)
    a.ondurationchange = () => {
      if (Number.isFinite(a.duration)) this.duracion = a.duration
      this.#informar()
    }
    a.onplaying = () => { this.sonando = true; this.esperando = false; this.#fallos = 0; this.#informar() }
    a.onpause = () => { if (!a.ended) this.sonando = false; this.#informar() }
    a.onwaiting = () => (this.esperando = true)
    a.onseeked = () => { this.#ultimoInstante = a.currentTime; this.posicion = a.currentTime; this.#informar() }
    a.onended = () => this.#termino()
    a.onerror = () => this.#fallo()
    this.#audio = a
    this.#teclasDelEquipo()
    return a
  }

  /** Reproduce estas canciones desde la elegida. Sin elegir, desde el comienzo. */
  tocar(ids: string[], origen: Origen | null, elegida: string | null = null) {
    if (ids.length === 0) return
    this.origen = origen
    this.cola = cola.empezar(ids, elegida, this.aleatorio)
    this.#fallos = 0
    this.#cargar()
  }

  /** Si ya suena desde ahí, pausa o sigue; si no, empieza. */
  alternarOrigen(ids: string[], origen: Origen) {
    if (this.actual && this.origen?.ruta === origen.ruta) this.alternar()
    else this.tocar(ids, origen)
  }

  #cargar() {
    const c = this.actual
    if (!c) return this.detener()
    const a = this.#elemento()
    this.#oido = this.#ultimoInstante = this.posicion = 0
    this.#contada = false
    this.duracion = c.duracion_ms / 1000
    this.esperando = true
    a.src = biblioteca.url(`/canciones/${c.id}/audio`)
    this.#continuar(a)
    this.#presentar(c)
  }

  #continuar(a: HTMLAudioElement) {
    this.sonando = true
    a.play().catch((e: DOMException) => {
      // Otra canción la reemplazó, o el navegador pide un toque de la persona.
      if (e.name !== 'AbortError' && a === this.#audio) { this.sonando = false; this.esperando = false }
    })
  }

  alternar = () => {
    const a = this.#audio
    if (!a || !this.actual) return
    if (!a.paused) a.pause()
    else if (a.error) this.#cargar()
    else this.#continuar(a)
  }

  siguiente = () => this.#ir(cola.siguiente(this.cola, this.repetir, this.aleatorio, false))

  /** Pasados 3 segundos vuelve al inicio de la canción, como un equipo de música. */
  anterior = () => {
    if (this.posicion > 3 || !this.#audio) return this.adelantar(0)
    this.#ir(cola.anterior(this.cola))
  }

  saltar(i: number) { this.#ir(cola.saltar(this.cola, i)) }

  #ir(c: cola.Cola | null) {
    if (!c) {
      this.#audio?.pause()
      this.adelantar(0)
      return
    }
    this.cola = c
    this.#cargar()
  }

  adelantar(segundos: number) {
    const a = this.#audio
    if (!a) return
    this.posicion = Math.min(Math.max(0, segundos), this.duracion || 0)
    a.currentTime = this.posicion
  }

  ponerVolumen(v: number) {
    this.volumen = v
    this.silencio = v === 0
    this.#aplicarVolumen()
  }
  silenciar = () => {
    this.silencio = !this.silencio
    if (!this.silencio && this.volumen === 0) this.volumen = 0.5
    this.#aplicarVolumen()
  }
  #aplicarVolumen() {
    // El oído no percibe el volumen en línea recta: al cuadrado se siente parejo.
    const a = this.#elemento()
    a.volume = this.volumen ** 2
    a.muted = this.silencio
  }

  cambiarAleatorio = () => {
    this.aleatorio = !this.aleatorio
    this.cola = cola.cambiarOrden(this.cola, this.aleatorio)
  }
  cambiarRepetir = () => {
    this.repetir = this.repetir === 'no' ? 'todas' : this.repetir === 'todas' ? 'una' : 'no'
  }

  agregar(ids: string[], enseguida: boolean) {
    const vacia = !this.actual
    this.cola = cola.agregar(this.cola, ids, enseguida)
    if (vacia) { this.origen = null; this.#cargar() }
    else notificar(enseguida ? 'Sonará a continuación' : ids.length === 1 ? 'Agregada a la cola' : 'Agregadas a la cola')
  }
  quitar(i: number) { this.cola = cola.quitar(this.cola, i) }
  mover(desde: number, hasta: number) { this.cola = cola.mover(this.cola, desde, hasta) }

  /** Cuando se elimina una canción de la biblioteca. */
  olvidar(id: string) {
    const suena = this.cola.actual === id
    this.cola = cola.depurar(this.cola, (x) => x !== id)
    if (!suena) return
    const otra = cola.siguiente(this.cola, 'no', this.aleatorio, false)
    if (otra) this.#ir(otra)
    else this.detener()
  }

  detener() {
    if (this.#audio) {
      // Sin eventos: vaciar el audio también avisa un error.
      const a = this.#audio
      a.onerror = a.onpause = a.ontimeupdate = a.onended = a.onplaying = a.onwaiting = a.ondurationchange = a.onseeked = null
      a.pause()
      a.removeAttribute('src')
      a.load()
      this.#audio = null
    }
    this.cola = cola.vacia
    this.origen = null
    this.sonando = this.esperando = false
    this.apagado = null
    if ('mediaSession' in navigator) navigator.mediaSession.metadata = null
  }

  #avanzar(a: HTMLAudioElement) {
    // Se cuenta lo que de verdad sonó, no lo que se adelantó.
    const paso = a.currentTime - this.#ultimoInstante
    if (paso > 0 && paso < 2) this.#oido += paso
    this.#ultimoInstante = this.posicion = a.currentTime
    const c = this.actual
    if (c && !this.#contada && this.#oido >= Math.min(30, c.duracion_ms / 2000)) {
      this.#contada = true
      void biblioteca.escuchada(c.id)
    }
    if (typeof this.apagado === 'number' && Date.now() >= this.apagado) {
      this.apagado = null
      a.pause()
    }
  }

  #termino() {
    if (this.apagado === 'cancion') {
      this.apagado = null
      this.sonando = false
      return this.adelantar(0)
    }
    const c = cola.siguiente(this.cola, this.repetir, this.aleatorio, true)
    if (!c) this.sonando = false
    this.#ir(c)
  }

  #fallo() {
    this.sonando = this.esperando = false
    const titulo = this.actual?.titulo ?? ''
    // Si es la sesión o el permiso, pedir la biblioteca lo detecta y lo resuelve.
    void biblioteca.cargar()
    this.#fallos++
    const c = this.#fallos < 3 && navigator.onLine ? cola.siguiente(this.cola, 'no', this.aleatorio, false) : null
    notificar(navigator.onLine ? `No se pudo reproducir «${titulo}».` : 'No hay conexión. La música seguirá cuando vuelvas a pulsar reproducir.', { tipo: 'error' })
    if (c) this.#ir(c)
  }

  // Los controles de la pantalla bloqueada, los audífonos y el teclado.
  #teclasDelEquipo() {
    if (!('mediaSession' in navigator)) return
    const poner = (accion: MediaSessionAction, f: MediaSessionActionHandler) => {
      try { navigator.mediaSession.setActionHandler(accion, f) } catch { /* no todos los navegadores las tienen todas */ }
    }
    poner('play', this.alternar)
    poner('pause', this.alternar)
    poner('nexttrack', this.siguiente)
    poner('previoustrack', this.anterior)
    poner('seekto', (d) => d.seekTime !== undefined && this.adelantar(d.seekTime))
  }
  #presentar(c: Cancion) {
    if (!('mediaSession' in navigator)) return
    navigator.mediaSession.metadata = new MediaMetadata({
      title: c.titulo, artist: nombreArtista(c), album: c.album,
      artwork: c.portada ? [{ src: new URL(biblioteca.url(`/portadas/${c.portada}`), location.origin).href, sizes: '480x480', type: 'image/jpeg' }] : [],
    })
  }
  #informar() {
    if (!('mediaSession' in navigator) || !this.#audio) return
    navigator.mediaSession.playbackState = this.sonando ? 'playing' : 'paused'
    if (this.duracion > 0) navigator.mediaSession.setPositionState?.({ duration: this.duracion, position: Math.min(this.#audio.currentTime, this.duracion) })
  }
}

export const reproductor = new Reproductor()
