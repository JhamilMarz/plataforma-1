<!-- Cómo va la subida. Se ve en cualquier pantalla. -->
<script lang="ts">
  import { Boton, Icono, Progreso } from '@plataforma/ui'
  import { subidas } from './subidas.svelte.ts'
  const total = $derived(subidas.todas.length)
  const listas = $derived(subidas.todas.filter((s) => s.estado === 'lista').length)
  const repetidas = $derived(subidas.todas.filter((s) => s.estado === 'repetida').length)
  const fallidas = $derived(subidas.todas.filter((s) => s.estado === 'error'))
  const canciones = (n: number) => `${n} ${n === 1 ? 'canción' : 'canciones'}`

  // Si no hay nada que revisar, se va solo.
  $effect(() => {
    if (total === 0 || subidas.activa || fallidas.length > 0) return
    const t = setTimeout(() => subidas.cerrar(), 6000)
    return () => clearTimeout(t)
  })
</script>

<svelte:window onbeforeunload={(e) => { if (subidas.activa) e.preventDefault() }} />

{#if total > 0}
  <div role="region" aria-label="Subida de canciones">
    {#if subidas.activa}
      <div class="avance"><Progreso etiqueta="Subiendo {Math.min(subidas.terminadas + 1, total)} de {total}" valor={subidas.avance * 100} /></div>
      <Boton onclick={() => subidas.cancelar()}>Cancelar</Boton>
    {:else}
      <p role="status">
        {#if listas > 0}{listas === 1 ? 'Se subió' : 'Se subieron'} {canciones(listas)}.{/if}
        {#if repetidas > 0}{canciones(repetidas)} ya {repetidas === 1 ? 'estaba' : 'estaban'} en la biblioteca.{/if}
        {#if fallidas.length > 0}No se {fallidas.length === 1 ? 'pudo' : 'pudieron'} subir {canciones(fallidas.length)}.{/if}
      </p>
      {#if fallidas.length > 0}<Boton onclick={() => subidas.reintentar()}>Reintentar</Boton>{/if}
      <button type="button" aria-label="Cerrar" onclick={() => subidas.cerrar()}><Icono nombre="cerrar" /></button>
    {/if}
    {#if fallidas.length > 0}
      <details><summary>Ver qué pasó</summary><ul>{#each fallidas as s, i (i)}<li><strong>{s.archivo.name}</strong> {s.error}</li>{/each}</ul></details>
    {/if}
  </div>
{/if}

<style>
  div[role='region'] { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e4); padding: var(--e2) var(--e4); border-top: 1px solid var(--borde); background: var(--superficie); }
  .avance { flex: 1; min-width: 0; }
  p { flex: 1; margin: 0; }
  button { display: grid; place-items: center; width: var(--control); height: var(--control); border: 0; border-radius: 50%; background: none; cursor: pointer; }
  details { flex-basis: 100%; }
  ul { max-height: 9rem; margin: var(--e2) 0 0; padding-left: var(--e5); overflow-y: auto; overflow-wrap: anywhere; }
</style>
