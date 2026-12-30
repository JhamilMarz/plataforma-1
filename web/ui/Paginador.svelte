<!-- Pie de una tabla: total, filas por página y cambio de página. Recibe lo
     que devuelve crearLista. -->
<script lang="ts">
  import { entero } from './graficas/escala.ts'
  import Icono from './Icono.svelte'
  import { POR_PAGINA, type Lista } from './lista.svelte.ts'
  let { lista }: { lista: Lista } = $props()

  async function mover(paso: () => Promise<void>) {
    await paso()
    scrollTo({ top: 0 })
  }
</script>

{#if lista.items.length > 0}
  <div class="paginador" role="group" aria-label="Páginas">
    {#if lista.puedeContar}
      <p class="total">Total: {#if lista.total === null}<button type="button" class="ver" aria-label="Ver el total" onclick={lista.contar}>Ver</button>{:else}<strong>{entero(lista.total)}</strong>{/if}</p>
    {/if}
    <label>
      <select bind:value={() => lista.porPagina, (n) => (lista.porPagina = n)}>
        {#each POR_PAGINA as n (n)}<option value={n}>{n}</option>{/each}
      </select>
      <i>por página</i>
    </label>
    <div>
      <button type="button" aria-label="Página anterior" disabled={!lista.hayAnterior || lista.cargando} onclick={() => mover(lista.anterior)}><Icono nombre="izquierda" /></button>
      <span role="status">{lista.desde} – {lista.desde + lista.items.length - 1}</span>
      <button type="button" aria-label="Página siguiente" disabled={!lista.haySiguiente || lista.cargando} onclick={() => mover(lista.siguiente)}><Icono nombre="derecha" /></button>
    </div>
  </div>
{/if}

<style>
  .paginador {
    display: flex; align-items: center; justify-content: flex-end; gap: var(--e3); min-height: 3.25rem;
    margin-inline: calc(-1 * var(--margen, 0px)); padding: var(--e1) var(--margen, 0px); background: var(--fondo); font-variant-numeric: tabular-nums;
  }
  .total { margin: 0 auto 0 0; white-space: nowrap; color: var(--texto-suave); }
  strong { color: var(--texto); }
  .ver { padding: var(--e2) var(--e1); border: 0; background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
  label { display: flex; align-items: center; gap: var(--e1); color: var(--texto-suave); white-space: nowrap; }
  select { height: 2.125rem; padding: 0 var(--e1); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); }
  div > div { display: flex; align-items: center; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  div > div button { display: grid; place-items: center; width: 2.125rem; height: 2.125rem; padding: 0; border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  div > div button:hover:enabled { background: var(--tenue); }
  button:disabled { color: var(--borde-control); cursor: default; }
  span { min-width: 4.5rem; text-align: center; white-space: nowrap; }
  @media (min-width: 600px) { .paginador { position: sticky; bottom: 0; z-index: 1; border-top: 1px solid var(--borde); } }
  @media (max-width: 1023px) { div > div button, select { height: 2.75rem; } div > div button { width: 2.75rem; } }
  i { font-style: normal; }
  @media (max-width: 599px) { i { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; } .paginador { gap: var(--e2); font-size: 0.875rem; } span { min-width: 4rem; } }
</style>
