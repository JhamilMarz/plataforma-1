<!-- Tabla común. children son las filas, con un <td> por columna.
     En el celular cada fila es de dos líneas: la primera columna arriba, y las
     demás debajo, separadas por puntos. Clases para los <td>:
     - fin: va a la derecha de la primera línea. Una por fila.
     - numero: alinea a la derecha.
     Un <td data-unidad="personas"> muestra esa palabra después del dato, solo
     en el celular, donde no hay títulos de columna. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  let { columnas, acciones = true, children }: {
    /** Una columna numérica es { texto, numero: true }. */
    columnas: (string | { texto: string; numero: boolean })[]
    /** La última columna es de acciones, normalmente un <Menu>. */
    acciones?: boolean
    children: Snippet
  } = $props()
  const lista = $derived(columnas.map((c) => (typeof c === 'string' ? { texto: c, numero: false } : c)))
</script>

<div class={{ acciones }}>
  <table>
    <thead>
      <tr>
        {#each lista as c (c.texto)}<th scope="col" class={{ numero: c.numero }}>{c.texto}</th>{/each}
        {#if acciones}<th scope="col"><span>Acciones</span></th>{/if}
      </tr>
    </thead>
    <tbody>{@render children()}</tbody>
  </table>
</div>

<style>
  /* Llega a los bordes de la página. */
  div { margin-inline: calc(-1 * var(--margen, 0px)); }
  table { width: 100%; border-collapse: separate; border-spacing: 0; }
  div :global(:is(th, td)) { padding: var(--e3); text-align: left; border-bottom: 1px solid var(--borde); overflow-wrap: break-word; }
  div :global(:is(th, td):first-child) { padding-left: var(--margen, var(--e3)); }
  div :global(:is(th, td):last-child) { padding-right: var(--margen, var(--e3)); }
  div :global(td:first-child) { font-weight: 550; }
  div :global(td:first-child a) { text-decoration: none; }
  div :global(td:first-child a:hover) { text-decoration: underline; }
  div :global(.numero) { text-align: right; font-variant-numeric: tabular-nums; white-space: nowrap; }
  div :global(tbody tr:hover td) { background: var(--tenue); }
  th { padding-block: 0.625rem; border-top: 1px solid var(--borde); background: var(--tenue); color: var(--texto-suave); font-size: 0.8125rem; font-weight: 600; text-transform: uppercase; letter-spacing: 0.02em; }
  .acciones :global(td:last-child) { width: 1%; padding-block: var(--e1); text-align: right; white-space: nowrap; }
  span { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }

  @media (min-width: 1024px) { th { position: sticky; top: var(--barra); z-index: 1; } }
  @media (min-width: 600px) and (max-width: 1023px) { div { overflow-x: auto; } }
  @media (max-width: 599px) {
    table, tbody { display: block; }
    thead { display: none; }
    div { border-top: 1px solid var(--borde); }
    div :global(tbody tr) { display: block; position: relative; min-height: 4rem; padding: 0.6875rem var(--margen, var(--e3)); border-bottom: 1px solid var(--borde); }
    .acciones :global(tbody tr) { padding-right: 3.5rem; }
    div :global(td) { display: inline; padding: 0 !important; border: 0; color: var(--texto-suave); font-size: 0.875rem; }
    div :global(td:first-child) { display: block; color: var(--texto); font-size: 1rem; }
    div :global(tr:has(.fin) td:first-child) { padding-right: 7rem !important; }
    div :global(td.fin) { position: absolute; top: 0.75rem; right: var(--margen, var(--e3)); max-width: 6.5rem; color: var(--texto); }
    .acciones :global(td.fin) { right: 3.5rem; }
    .acciones :global(td:last-child) { position: absolute; top: 0.5rem; right: var(--e1); width: auto; }
    div :global(tr:has([data-avatar])) { padding-left: calc(var(--margen, var(--e3)) + 2.875rem); }
    div :global([data-avatar]) { position: absolute; left: var(--margen, var(--e3)); top: 0.9375rem; }
    div :global(td[data-unidad]:not(:empty)::after) { content: '\00a0' attr(data-unidad); }
    /* El punto va entre datos: no antes del primero de la segunda línea. */
    div :global(td:nth-child(n + 3):not(.fin, :empty)::before) { content: '\00a0· '; }
    div :global(td.fin:nth-child(2) + td::before) { content: none; }
    .acciones :global(td:last-child::before) { content: none !important; }
  }
</style>
