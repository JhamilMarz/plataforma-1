<!-- Encabezado común: título, navegación y lo que va al final. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { titulo, etiqueta, children, final }: { titulo: string; etiqueta: string; children: Snippet; final: Snippet } = $props()
</script>

<header>
  <strong>{titulo}</strong>
  <nav aria-label={etiqueta}>{@render children()}</nav>
  {@render final()}
</header>

<style>
  header {
    display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e5);
    padding: var(--e3) var(--e5); background: var(--superficie); border-bottom: 1px solid var(--borde);
  }
  nav { display: flex; flex-wrap: wrap; gap: var(--e4); flex: 1; }
  nav :global(a) { color: var(--texto-suave); text-decoration: none; padding-block: var(--e1); border-bottom: 2px solid transparent; }
  nav :global(a:hover) { color: var(--texto); }
  nav :global(a[aria-current]) { color: var(--texto); border-color: var(--acento); }
  header > :global(span) { color: var(--texto-suave); font-size: 0.875rem; }
</style>
