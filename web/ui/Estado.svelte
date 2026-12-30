<!-- Estado de algo, con color. El texto lo dice por sí solo. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { tipo, children }: { tipo: 'bien' | 'alerta' | 'inactivo'; children: Snippet } = $props()
</script>

<span class={tipo}>{@render children()}</span>

<style>
  .bien { color: var(--bien); }
  .alerta { color: var(--alerta); }
  .inactivo { color: var(--texto-suave); }
</style>
