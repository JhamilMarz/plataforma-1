<script lang="ts">
  import type { Snippet } from 'svelte'
  let { tipo = 'info', children }: { tipo?: 'info' | 'error'; children: Snippet } = $props()
</script>

<div class={['aviso', tipo]} role={tipo === 'error' ? 'alert' : 'status'}>{@render children()}</div>

<style>
  .aviso { padding: var(--e3) var(--e4); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  .error { border-color: var(--peligro); color: var(--peligro); }
</style>
