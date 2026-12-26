<!-- Tabla con el estilo común. children son las filas. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { columnas, acciones = true, children }: { columnas: string[]; /** La última columna es de botones. */ acciones?: boolean; children: Snippet } = $props()
</script>

<div class={{ acciones }}>
  <table>
    <thead>
      <tr>
        {#each columnas as c (c)}<th scope="col">{c}</th>{/each}
        {#if acciones}<th scope="col"><span>Acciones</span></th>{/if}
      </tr>
    </thead>
    <tbody>{@render children()}</tbody>
  </table>
</div>

<style>
  div { overflow-x: auto; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  table { width: 100%; border-collapse: collapse; }
  div :global(:is(th, td)) { padding: var(--e2) var(--e4); text-align: left; }
  th { font-size: 0.875rem; color: var(--texto-suave); font-weight: 550; }
  div :global(tbody tr) { border-top: 1px solid var(--borde); }
  .acciones :global(td:last-child) { text-align: right; white-space: nowrap; }
  span { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
</style>
