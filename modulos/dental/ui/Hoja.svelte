<!-- Hoja para imprimir o guardar como PDF. Al imprimir solo sale ella. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { Ajustes } from './tipos.gen.ts'
  let { empresa, ajustes, titulo, fecha, children }: { empresa: string; ajustes: Ajustes; titulo: string; fecha: string; children: Snippet } = $props()
</script>

<article data-hoja>
  <header>
    <div><strong>{empresa}</strong>{#if ajustes.direccion}<span>{ajustes.direccion}</span>{/if}{#if ajustes.telefono}<span>{ajustes.telefono}</span>{/if}</div>
    <div class="fin"><strong>{titulo}</strong><span>{fecha}</span></div>
  </header>
  {@render children()}
</article>

<style>
  article { max-width: 48rem; padding: var(--e5); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  header { display: flex; justify-content: space-between; gap: var(--e4); margin-bottom: var(--e5); padding-bottom: var(--e4); border-bottom: 1px solid var(--borde); }
  header div { display: grid; align-content: start; }
  .fin { text-align: right; }
  strong { font-size: 1.125rem; }
  span { color: var(--texto-suave); font-size: 0.875rem; }
  @media (max-width: 599px) { article { padding: var(--e4); } }
  @media print {
    :global(html) { color-scheme: light; }
    :global(body *) { visibility: hidden; }
    article, article :global(*) { visibility: visible; }
    article { position: absolute; inset: 0 0 auto; max-width: none; border: 0; padding: 0; }
  }
</style>
