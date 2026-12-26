<!-- Partes de un total. Después de la quinta, el resto se suma en "Otros". -->
<script lang="ts">
  import { color, entero, type Formato } from './escala.ts'
  let { titulo, partes, formato = entero, centro = 'Total' }: { titulo: string; partes: { nombre: string; valor: number }[]; formato?: Formato; /** Texto bajo el total. */ centro?: string } = $props()

  let activa = $state<number | null>(null)
  const total = $derived(partes.reduce((t, p) => t + p.valor, 0))
  const vistas = $derived.by(() => {
    const orden = [...partes].filter((p) => p.valor > 0).sort((a, b) => b.valor - a.valor)
    if (orden.length <= 6) return orden
    return [...orden.slice(0, 5), { nombre: 'Otros', valor: orden.slice(5).reduce((t, p) => t + p.valor, 0) }]
  })
  const agrupa = $derived(partes.filter((p) => p.valor > 0).length > 6)
  const pinta = (i: number) => (agrupa && i === 5 ? 'var(--borde-control)' : color(i))
  const antes = (i: number) => vistas.slice(0, i).reduce((t, p) => t + p.valor, 0) / total
  const porciento = (v: number) => `${((v / total) * 100).toLocaleString('es', { maximumFractionDigits: 1 })} %`
</script>

<!-- La lista ya trae todos los valores: el dibujo es un apoyo. -->
<figure>
  <figcaption>{titulo}</figcaption>
  <svg viewBox="0 0 120 120" aria-hidden="true">
    <!-- pathLength mide el círculo en 100 partes; 0.6 es la separación. -->
    {#each vistas as p, i (p.nombre)}
      <circle role="presentation" class={{ apagada: activa !== null && activa !== i }} cx="60" cy="60" r="50" pathLength="100" style:stroke={pinta(i)}
        stroke-dasharray="{vistas.length > 1 ? Math.max(0.3, (p.valor / total) * 100 - 0.6) : 100} 100" stroke-dashoffset={-antes(i) * 100} transform="rotate(-90 60 60)"
        onpointerenter={() => (activa = i)} onpointerleave={() => (activa = null)} />
    {/each}
    <text x="60" y="60" class="total">{formato(activa === null ? total : vistas[activa]!.valor)}</text>
    <text x="60" y="74">{activa === null ? centro : porciento(vistas[activa]!.valor)}</text>
  </svg>
  <ul>
    {#each vistas as p, i (p.nombre)}
      <li class={{ marcada: activa === i }} onpointerenter={() => (activa = i)} onpointerleave={() => (activa = null)}>
        <i style:background={pinta(i)}></i><span>{p.nombre}</span><b>{formato(p.valor)}</b><small>{porciento(p.valor)}</small>
      </li>
    {:else}<li>Sin datos.</li>{/each}
  </ul>
</figure>

<style>
  figure { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e4) var(--e5); margin: 0; }
  figcaption { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  svg { flex: none; width: 11rem; margin: 0 auto; }
  circle { fill: none; stroke-width: 15; }
  .apagada { opacity: 0.35; }
  text { fill: var(--texto-suave); font-size: 8px; text-anchor: middle; }
  .total { fill: var(--texto); font-size: 14px; font-weight: 650; }
  ul { flex: 1 1 13rem; margin: 0; padding: 0; list-style: none; font-size: 0.875rem; }
  li { display: flex; align-items: center; gap: var(--e2); padding: var(--e1) var(--e2); border-radius: var(--radio); }
  .marcada { background: var(--tenue); }
  i { flex: none; width: 0.625rem; height: 0.625rem; border-radius: 2px; }
  span { margin-right: auto; overflow-wrap: anywhere; }
  b { font-weight: 600; font-variant-numeric: tabular-nums; }
  small { min-width: 3.25rem; color: var(--texto-suave); text-align: right; font-variant-numeric: tabular-nums; }
</style>
