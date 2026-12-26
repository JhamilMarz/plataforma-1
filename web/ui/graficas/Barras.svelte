<!-- Comparar cantidades entre pocas categorías, como meses. Con nombres largos
     usa Ranking. -->
<script lang="ts">
  import Ejes, { type Plano, type PropsGrafica } from './Ejes.svelte'
  import { color, entero } from './escala.ts'

  let { apiladas = false, ...resto }: PropsGrafica & { /** Las series forman un total. Sin negativos. */ apiladas?: boolean } = $props()
  const { categorias, series, formato = entero } = $derived(resto)
  const totales = $derived(categorias.map((_, i) => series.reduce((t, s) => t + (s.valores[i] ?? 0), 0)))
  const todos = $derived(apiladas ? totales : series.flatMap((s) => s.valores.map((v) => v ?? 0)))

  /** Barra con las puntas redondas solo en el extremo del dato. */
  function barra(x: number, ancho: number, base: number, punta: number, redonda = true) {
    const signo = punta <= base ? 1 : -1
    const r = redonda ? Math.min(4, ancho / 2, Math.abs(base - punta)) : 0
    return `M${x} ${base}V${punta + signo * r}q0 ${-signo * r} ${r} ${-signo * r}h${ancho - 2 * r}q${r} 0 ${r} ${signo * r}V${base}Z`
  }

  function barrasDe(i: number, { x, y, banda }: Plano) {
    const juntas = apiladas ? 1 : series.length
    const ancho = Math.max(1, Math.min(24, (banda * 0.7) / juntas - 2))
    let suma = 0
    return series.flatMap((s, j) => {
      const v = s.valores[i]
      if (!v) return []
      if (!apiladas) return [{ j, d: barra(x(i) + (j - juntas / 2) * (ancho + 2) + 1, ancho, y(0), y(v)) }]
      const base = y(suma) - (suma ? 2 : 0) // separación entre partes
      suma += v
      return [{ j, d: barra(x(i) - ancho / 2, ancho, base, Math.min(base, y(suma)), suma === totales[i]) }]
    })
  }
  /** Con una serie y espacio, el valor va escrito sobre la barra. */
  const escrito = (i: number, banda: number) => {
    const v = series[0]?.valores[i]
    return series.length === 1 && v && formato(v).length * 7 < banda ? formato(v) : ''
  }
</script>

<Ejes {...resto} minimo={Math.min(0, ...todos)} maximo={Math.max(0, ...todos)}>
  {#snippet dibujo(p)}
    {#each categorias as _, i (i)}
      <g class={{ apagada: p.activa !== null && p.activa !== i }}>
        {#each barrasDe(i, p) as b (b.j)}<path d={b.d} style:fill={color(b.j)} />{/each}
        {#if escrito(i, p.banda)}<text x={p.x(i)} y={p.y(series[0]!.valores[i]!) + (series[0]!.valores[i]! > 0 ? -5 : 14)} text-anchor="middle">{escrito(i, p.banda)}</text>{/if}
      </g>
    {/each}
  {/snippet}
</Ejes>

<style>
  .apagada { opacity: 0.45; }
  text { fill: var(--texto); font-size: 0.75rem; font-variant-numeric: tabular-nums; }
</style>
