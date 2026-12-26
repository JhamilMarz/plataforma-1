<!-- Página centrada con un solo asunto, para lo que se ve antes de entrar. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { titulo, children }: { titulo: string; children: Snippet } = $props()
</script>

<main>
  <h1>{titulo}</h1>
  {@render children()}
</main>

<style>
  main {
    display: grid; gap: var(--e4); width: min(24rem, calc(100vw - 2rem)); margin: 12vh auto 0; padding: var(--e5);
    border: 1px solid var(--borde); border-radius: calc(var(--radio) * 2); background: var(--superficie);
  }
</style>
