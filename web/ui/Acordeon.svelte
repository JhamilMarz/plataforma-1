<!-- Parte que se abre y se cierra, para lo que se usa poco. Con el mismo
     grupo, abrir una cierra las demás. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'
  let { titulo, abierto = false, grupo, children }: { titulo: string; abierto?: boolean; grupo?: string; children: Snippet } = $props()
</script>

<details open={abierto} name={grupo}>
  <summary>{titulo}<Icono nombre="abajo" medida={18} /></summary>
  <div>{@render children()}</div>
</details>

<style>
  details { border-bottom: 1px solid var(--borde); }
  summary { display: flex; align-items: center; justify-content: space-between; gap: var(--e3); min-height: 3rem; font-weight: 550; cursor: pointer; list-style: none; }
  summary::-webkit-details-marker { display: none; }
  summary > :global(svg) { flex: none; transition: rotate 0.15s; }
  details[open] summary > :global(svg) { rotate: 180deg; }
  div { padding-bottom: var(--e4); }
  @media (prefers-reduced-motion: reduce) { summary > :global(svg) { transition: none; } }
</style>
