<!-- Base de Barras y Lineas: ejes, leyenda, detalle al pasar o con el teclado,
     y los mismos datos en una tabla. No se exporta. -->
<script module lang="ts">
  import type { Formato, Serie } from './escala.ts'
  export interface PropsGrafica {
    /** Qué muestra, para quien no la ve: "Ventas por mes". */
    titulo: string
    categorias: string[]
    /** Hasta ocho, siempre en el mismo orden para que no cambien de color. */
    series: Serie[]
    /** Cómo escribir un valor: (n) => `Bs ${n}`. */
    formato?: Formato
    alto?: number
  }
  export interface Plano { x: (i: number) => number; y: (v: number) => number; banda: number; activa: number | null }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Leyenda from './Leyenda.svelte'
  import { corto, entero, marcas } from './escala.ts'

  let { titulo, categorias, series, formato = entero, alto = 240, minimo, maximo, guia = false, dibujo }: PropsGrafica & {
    minimo: number
    maximo: number
    /** Línea vertical en la categoría activa. */
    guia?: boolean
    dibujo: Snippet<[Plano]>
  } = $props()

  let ancho = $state(0)
  let activa = $state<number | null>(null)
  const id = $props.id()

  const ys = $derived(marcas(minimo, maximo, Math.max(2, Math.round(alto / 60))))
  const izquierda = $derived(Math.max(...ys.map((v) => corto(v).length)) * 7 + 10)
  const banda = $derived(Math.max(0, ancho - izquierda) / Math.max(1, categorias.length))
  const x = $derived((i: number) => izquierda + banda * (i + 0.5))
  const y = $derived((v: number) => 18 + (1 - (v - ys[0]!) / (ys.at(-1)! - ys[0]!)) * (alto - 44))
  // Si las etiquetas no caben, se escribe una de cada tantas.
  const cada = $derived(Math.max(1, Math.ceil((Math.max(...categorias.map((c) => c.length)) * 7 + 10) / (banda || 1))))

  function tecla(e: KeyboardEvent) {
    const n = categorias.length
    const destino = { ArrowRight: Math.min(n - 1, (activa ?? -1) + 1), ArrowLeft: Math.max(0, (activa ?? n) - 1), Home: 0, End: n - 1, Escape: null }[e.key]
    if (destino === undefined) return
    e.preventDefault()
    activa = destino
  }
  const seguir = (e: PointerEvent) => {
    const i = Math.floor((e.clientX - (e.currentTarget as Element).getBoundingClientRect().left - izquierda) / banda)
    activa = i >= 0 && i < categorias.length ? i : null
  }
</script>

<figure aria-labelledby="{id}-t">
  <figcaption id="{id}-t">{titulo}</figcaption>
  {#if series.length > 1}<Leyenda nombres={series.map((s) => s.nombre)} />{/if}
  <!-- Con las flechas se recorre como una lista de valores. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div class="plano" role="group" tabindex="0" aria-label="{titulo}. Usa las flechas para recorrer los valores." bind:clientWidth={ancho}
    onkeydown={tecla} onpointermove={seguir} onpointerdown={seguir} onpointerleave={(e) => { if (e.pointerType === 'mouse') activa = null }} onblur={() => (activa = null)}>
    <svg width={ancho} height={alto} aria-hidden="true">
      {#each ys as v (v)}
        <line class={{ base: v === 0 }} x1={izquierda} x2={ancho} y1={y(v)} y2={y(v)} />
        <text x={izquierda - 8} y={y(v) + 4} text-anchor="end">{corto(v)}</text>
      {/each}
      {#each categorias as c, i (i)}{#if i % cada === 0}<text x={x(i)} y={alto - 6} text-anchor="middle">{c}</text>{/if}{/each}
      {#if guia && activa !== null}<line class="guia" x1={x(activa)} x2={x(activa)} y1={y(ys.at(-1)!)} y2={y(ys[0]!)} />{/if}
      {#if ancho}{@render dibujo({ x, y, banda, activa })}{/if}
    </svg>
    <div class={['detalle', { visible: activa !== null }]} role="status" style:left="{activa === null ? 0 : x(activa)}px" style:translate={activa !== null && x(activa) > ancho / 2 ? 'calc(-100% - 12px)' : '12px'}>
      {#if activa !== null}
        <strong>{categorias[activa]}</strong>
        <Leyenda nombres={series.map((s) => s.nombre)} valores={series.map((s) => { const v = s.valores[activa!]; return v == null ? 'Sin dato' : formato(v) })} />
      {/if}
    </div>
  </div>
  <details>
    <summary>Ver como tabla</summary>
    <div class="tabla">
      <table>
        <thead><tr><td></td>{#each series as s (s.nombre)}<th scope="col">{s.nombre}</th>{/each}</tr></thead>
        <tbody>{#each categorias as c, i (i)}<tr><th scope="row">{c}</th>{#each series as s (s.nombre)}<td>{s.valores[i] == null ? '–' : formato(s.valores[i]!)}</td>{/each}</tr>{/each}</tbody>
      </table>
    </div>
  </details>
</figure>

<style>
  figure { display: grid; gap: var(--e2); min-width: 0; margin: 0; }
  figcaption { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  .plano { position: relative; min-width: 0; touch-action: pan-y; border-radius: var(--radio); }
  svg { display: block; }
  text { fill: var(--texto-suave); font-size: 0.75rem; font-variant-numeric: tabular-nums; }
  line { stroke: var(--borde); shape-rendering: crispEdges; }
  .base, .guia { stroke: var(--borde-control); }
  .detalle { position: absolute; top: 0; z-index: 1; visibility: hidden; min-width: 8rem; padding: var(--e2) var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); box-shadow: var(--sombra); font-size: 0.875rem; pointer-events: none; }
  .visible { visibility: visible; }
  summary { width: max-content; color: var(--texto-suave); font-size: 0.875rem; cursor: pointer; }
  .tabla { overflow-x: auto; }
  table { width: 100%; margin-top: var(--e2); border-collapse: collapse; font-size: 0.875rem; font-variant-numeric: tabular-nums; }
  th, td { padding: var(--e1) var(--e2); border-bottom: 1px solid var(--borde); text-align: right; white-space: nowrap; }
  tbody th { text-align: left; font-weight: 400; }
</style>
