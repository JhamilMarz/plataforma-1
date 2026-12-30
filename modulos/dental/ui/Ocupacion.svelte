<!-- Qué tan llena estuvo la agenda, por día de la semana y hora. -->
<script lang="ts">
  import { hora } from './comun.ts'
  import type { Ocupacion } from './tipos.gen.ts'
  let { o }: { o: Ocupacion } = $props()
  const DIAS = ['', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom']
  const dias = $derived([...new Set(o.horas.map((x) => x.dia))])
  const horas = $derived([...new Set(o.horas.map((x) => x.hora))])
  const en = (dia: number, h: number) => o.horas.find((x) => x.dia === dia && x.hora === h)?.porcentaje ?? 0
</script>

<div>
  <table>
    <thead><tr><th scope="col"><span>Hora</span></th>{#each dias as d (d)}<th scope="col">{DIAS[d]}</th>{/each}</tr></thead>
    <tbody>
      {#each horas as h (h)}
        <tr><th scope="row">{hora(h * 60)}</th>{#each dias as d (d)}{const p = $derived(en(d, h))}<td style:--p="{Math.min(p, 100) * 0.55}%">{p} %</td>{/each}</tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  div { overflow-x: auto; }
  table { width: 100%; border-spacing: 2px; border-collapse: separate; font-size: 0.8125rem; font-variant-numeric: tabular-nums; }
  th { color: var(--texto-suave); font-weight: 500; }
  th[scope='row'] { width: 3.5rem; text-align: right; padding-right: var(--e2); }
  th span { position: absolute; clip-path: inset(50%); }
  td { height: 1.75rem; border-radius: 3px; background: color-mix(in oklab, var(--serie-1) var(--p), var(--tenue)); text-align: center; }
</style>
