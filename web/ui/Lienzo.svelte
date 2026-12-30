<!-- Dibujar con el dedo, un lápiz o el ratón: firmas y marcas a mano. No se
     puede usar con el teclado: ofrece también otra forma, como Archivo. -->
<script module lang="ts">
  /** Puntos en milésimas del ancho del lienzo, para dibujarlos a cualquier tamaño. */
  export type Trazo = [number, number][]
</script>

<script lang="ts">
  import Boton from './Boton.svelte'

  let { etiqueta, trazos = $bindable([]), proporcion = 0.4, soloLeer = false }: {
    etiqueta: string
    trazos?: Trazo[]
    /** Alto dividido entre ancho. */
    proporcion?: number
    soloLeer?: boolean
  } = $props()

  let lienzo: HTMLCanvasElement
  let ancho = $state(0)
  let actual = $state.raw<Trazo | null>(null)

  function pintar(c: HTMLCanvasElement, w: number, color: string) {
    c.width = w
    c.height = w * proporcion
    const x = c.getContext('2d')!
    x.scale(w / 1000, w / 1000)
    x.lineWidth = 5
    x.lineCap = x.lineJoin = 'round'
    x.strokeStyle = color
    for (const t of actual ? [...trazos, actual] : trazos) {
      x.beginPath()
      // Curvas entre puntos medios: el trazo queda suave con pocos puntos.
      x.moveTo(...t[0]!)
      for (let i = 1; i < t.length; i++) {
        const [ax, ay] = t[i - 1]!
        const [bx, by] = t[i]!
        x.quadraticCurveTo(ax, ay, (ax + bx) / 2, (ay + by) / 2)
      }
      x.lineTo(...t.at(-1)!)
      x.stroke()
    }
  }
  $effect(() => { if (ancho) pintar(lienzo, Math.round(ancho * devicePixelRatio), getComputedStyle(lienzo).color) })

  const punto = (e: PointerEvent): [number, number] => {
    const r = lienzo.getBoundingClientRect()
    return [Math.round(((e.clientX - r.left) / r.width) * 1000), Math.round(((e.clientY - r.top) / r.width) * 1000)]
  }
  function empezar(e: PointerEvent) {
    if (soloLeer || e.button !== 0) return
    lienzo.setPointerCapture(e.pointerId)
    actual = [punto(e)]
  }
  function seguir(e: PointerEvent) {
    if (!actual) return
    const nuevos = (e.getCoalescedEvents?.() ?? [e]).map(punto).filter(([x, y], i, l) => { const a = l[i - 1] ?? actual!.at(-1)!; return Math.hypot(x - a[0], y - a[1]) >= 3 })
    if (nuevos.length) actual = [...actual, ...nuevos]
  }
  function terminar() {
    if (actual) trazos = [...trazos, actual]
    actual = null
  }

  /** Imagen PNG con tinta negra y fondo transparente: bind:this y lienzo.imagen(). */
  export function imagen(): Promise<Blob | null> {
    const c = document.createElement('canvas')
    pintar(c, 1000, 'black')
    return new Promise((r) => c.toBlob(r, 'image/png'))
  }
</script>

<div class="lienzo" role="group" aria-label={etiqueta}>
  <span>{etiqueta}</span>
  <canvas bind:this={lienzo} bind:clientWidth={ancho} class={{ soloLeer }} style:aspect-ratio={1 / proporcion}
    onpointerdown={empezar} onpointermove={seguir} onpointerup={terminar} onpointercancel={terminar}>{trazos.length ? 'Con dibujo' : 'Vacío'}</canvas>
  {#if !soloLeer}
    <div>
      <Boton disabled={!trazos.length} onclick={() => (trazos = trazos.slice(0, -1))}>Deshacer</Boton>
      <Boton disabled={!trazos.length} onclick={() => (trazos = [])}>Borrar todo</Boton>
    </div>
  {/if}
</div>

<style>
  .lienzo { display: grid; gap: var(--e2); }
  span { font-weight: 550; }
  canvas { display: block; box-sizing: content-box; width: calc(100% - 2px); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto); touch-action: none; cursor: crosshair; }
  .soloLeer { touch-action: auto; cursor: default; }
  div > div { display: flex; gap: var(--e2); }
</style>
