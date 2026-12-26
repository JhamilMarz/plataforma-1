<!-- Cómo cambia algo en el tiempo. -->
<script lang="ts">
  import Ejes, { type Plano, type PropsGrafica } from './Ejes.svelte'
  import { color, type Serie } from './escala.ts'

  let { area = false, ...resto }: PropsGrafica & { /** Rellena bajo la línea. Solo con una serie. */ area?: boolean } = $props()
  const { series } = $derived(resto)
  const todos = $derived(series.flatMap((s) => s.valores.filter((v) => v !== null)))
  const relleno = $derived(area && series.length === 1)

  /** Tramos seguidos, cortados donde falta un dato. */
  function tramos(s: Serie) {
    const lista: [number, number][][] = [[]]
    s.valores.forEach((v, i) => (v === null ? lista.push([]) : lista.at(-1)!.push([i, v])))
    return lista.filter((t) => t.length)
  }
  const linea = (t: [number, number][], { x, y }: Plano) => 'M' + t.map(([i, v]) => `${x(i)} ${y(v)}`).join('L')
</script>

<!-- El relleno exige empezar en cero; una línea sola, no. -->
<Ejes {...resto} guia minimo={Math.min(...todos, ...(relleno || !todos.length ? [0] : []))} maximo={Math.max(...todos, ...(relleno || !todos.length ? [0] : []))}>
  {#snippet dibujo(p)}
    {#each series as s, j (s.nombre)}
      <g style:color={color(j)}>
        {#each tramos(s) as t (t[0]![0])}
          {#if relleno}<path class="area" d="{linea(t, p)}L{p.x(t.at(-1)![0])} {p.y(0)}L{p.x(t[0]![0])} {p.y(0)}Z" />{/if}
          <path class="linea" d={linea(t, p)} />
          {#if t.length === 1}<circle cx={p.x(t[0]![0])} cy={p.y(t[0]![1])} r="4" />{/if}
        {/each}
        {#if p.activa !== null && s.valores[p.activa] != null}<circle cx={p.x(p.activa)} cy={p.y(s.valores[p.activa]!)} r="5" />{/if}
      </g>
    {/each}
  {/snippet}
</Ejes>

<style>
  .linea { fill: none; stroke: currentColor; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
  .area { fill: currentColor; opacity: 0.1; }
  circle { fill: currentColor; stroke: var(--superficie); stroke-width: 2; }
</style>
