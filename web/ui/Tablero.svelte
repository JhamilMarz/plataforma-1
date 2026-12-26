<!-- Cuadrícula de un dashboard: cuatro columnas en computadora y dos en el
     celular. Dentro van Indicador (una columna) y Panel (según su ancho). -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { children }: { children: Snippet } = $props()
</script>

<div>{@render children()}</div>

<style>
  div { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--e4); }
  div > :global([data-panel='2']) { grid-column: span 2; }
  div > :global([data-panel='3']) { grid-column: span 3; }
  div > :global([data-panel='4']) { grid-column: span 4; }
  @media (max-width: 1023px) {
    div { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--e3); }
    div > :global(:is([data-panel='3'], [data-panel='4'])) { grid-column: span 2; }
  }
</style>
