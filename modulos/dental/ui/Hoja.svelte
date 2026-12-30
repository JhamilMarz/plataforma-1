<!-- Hoja para imprimir o guardar como PDF. Al imprimir solo sale ella. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { Ajustes } from './tipos.gen.ts'
  let { empresa, ajustes, titulo, fecha, firmas = [], copias = [''], children }: {
    empresa: string; ajustes: Ajustes; titulo: string; fecha: string
    /** Quiénes firman, con una línea para cada uno. */
    firmas?: string[]
    /** Se imprime una vez por cada nombre: ['Paciente', 'Clínica']. En pantalla se ve una. */
    copias?: string[]
    children: Snippet
  } = $props()
</script>

<article data-hoja>
  {#each copias as copia, i (copia)}
    <section class={{ otra: i > 0, junta: copias.length > 1 }}>
      <header>
        <div><strong>{empresa}</strong>{#if ajustes.direccion}<span>{ajustes.direccion}</span>{/if}{#if ajustes.telefono}<span>{ajustes.telefono}</span>{/if}</div>
        <div class="fin"><strong>{titulo}</strong><span>{fecha}</span>{#if copia}<span class="copia">Copia: {copia}</span>{/if}</div>
      </header>
      {@render children()}
      {#if firmas.length > 0}<footer>{#each firmas as f (f)}<span>{f}</span>{/each}</footer>{/if}
    </section>
  {/each}
</article>

<style>
  article { max-width: 48rem; padding: var(--e5); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  header { display: flex; justify-content: space-between; gap: var(--e4); margin-bottom: var(--e5); padding-bottom: var(--e4); border-bottom: 1px solid var(--borde); }
  header div { display: grid; align-content: start; }
  .fin { text-align: right; }
  strong { font-size: 1.125rem; }
  span { color: var(--texto-suave); font-size: 0.875rem; }
  footer { display: flex; justify-content: space-around; gap: var(--e6); margin-top: 4rem; break-inside: avoid; }
  footer span { flex: 0 1 16rem; padding-top: var(--e1); border-top: 1px solid var(--borde-control); text-align: center; }
  .otra, .copia { display: none; }
  @media (max-width: 599px) { article { padding: var(--e4); } }
  @media print {
    :global(html) { color-scheme: light; }
    /* Quita todo lo que no es la hoja, para que no deje páginas en blanco. */
    :global(body *:not(:has([data-hoja]), [data-hoja], [data-hoja] *)) { display: none !important; }
    article { position: absolute; inset: 0 0 auto; max-width: none; border: 0; padding: 0; }
    .junta { zoom: 0.82; } /* las dos copias en una hoja */
    .otra { display: block; margin-top: 1.5rem; padding-top: 1.5rem; border-top: 1px dashed var(--borde-control); break-inside: avoid; }
    .copia { display: block; }
    header { margin-bottom: var(--e4); padding-bottom: var(--e2); }
    footer { margin-top: 3rem; }
  }
</style>
