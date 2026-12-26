<!-- Color y nombre de cada serie, con su valor si se da. No se exporta. -->
<script lang="ts">
  import { color } from './escala.ts'
  let { nombres, valores }: { nombres: string[]; valores?: string[] } = $props()
</script>

<ul class={{ valores }}>
  {#each nombres as n, i (i)}<li><i style:background={color(i)}></i><span>{n}</span>{#if valores}<b>{valores[i]}</b>{/if}</li>{/each}
</ul>

<style>
  ul { display: flex; flex-wrap: wrap; gap: var(--e1) var(--e4); margin: 0; padding: 0; list-style: none; font-size: 0.875rem; }
  .valores { display: grid; gap: var(--e1); }
  li { display: flex; align-items: center; gap: var(--e2); }
  i { flex: none; width: 0.625rem; height: 0.625rem; border-radius: 2px; }
  span { color: var(--texto-suave); }
  b { margin-left: auto; padding-left: var(--e3); font-weight: 600; font-variant-numeric: tabular-nums; white-space: nowrap; }
</style>
