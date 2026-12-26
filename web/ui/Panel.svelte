<!-- Recuadro con título. Dentro de un Tablero, ancho dice cuántas columnas ocupa. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { titulo, detalle, ancho = 2, acciones, children }: {
    titulo?: string
    detalle?: string
    ancho?: 1 | 2 | 3 | 4
    /** Van a la derecha del título, por ejemplo un <Menu>. */
    acciones?: Snippet
    children: Snippet
  } = $props()
</script>

<section data-panel={ancho}>
  {#if titulo}
    <header><h2>{titulo}{#if detalle}<small>{detalle}</small>{/if}</h2>{@render acciones?.()}</header>
  {/if}
  {@render children()}
</section>

<style>
  section { min-width: 0; padding: var(--e4); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  header { display: flex; align-items: start; justify-content: space-between; gap: var(--e3); margin-bottom: var(--e3); }
  h2 { margin: 0; font-size: 1rem; font-weight: 600; }
  small { display: block; color: var(--texto-suave); font-size: 0.8125rem; font-weight: 400; }
</style>
