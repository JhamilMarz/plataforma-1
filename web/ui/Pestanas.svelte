<!-- Elegir qué se ve: partes de una ficha, o el filtro de una lista. En el
     celular la fila se desliza. -->
<script lang="ts">
  let { etiqueta, opciones, valor = $bindable() }: {
    /** Qué se elige, para lectores de pantalla. */
    etiqueta: string
    opciones: { id: string; texto: string; cuenta?: number }[]
    valor: string
  } = $props()
  const nombre = $props.id()
</script>

<!-- Son botones de opción: el teclado y el lector de pantalla ya los conocen. -->
<div role="radiogroup" aria-label={etiqueta}>
  {#each opciones as o (o.id)}
    <label><input type="radio" name={nombre} value={o.id} bind:group={valor} />{o.texto}{#if o.cuenta !== undefined}<span>{o.cuenta}</span>{/if}</label>
  {/each}
</div>

<style>
  div { display: flex; gap: var(--e1); overflow-x: auto; scrollbar-width: none; margin: 0 calc(-1 * var(--margen, 0px)) var(--e4); padding: 0 var(--margen, 0px); border-bottom: 1px solid var(--borde); }
  label { position: relative; display: flex; align-items: center; gap: var(--e2); flex: none; min-height: var(--control); padding: 0 var(--e3); border-bottom: 2px solid transparent; color: var(--texto-suave); cursor: pointer; }
  label:hover { color: var(--texto); }
  label:has(:checked) { border-color: var(--acento); color: var(--acento); font-weight: 600; }
  label:has(:focus-visible) { outline: 2px solid var(--acento); outline-offset: -2px; }
  input { position: absolute; opacity: 0; pointer-events: none; }
  span { padding: 0 var(--e2); border-radius: 1rem; background: var(--tenue); color: var(--texto-suave); font-size: 0.8125rem; font-weight: 500; }
  @media (max-width: 599px) {
    div { gap: var(--e2); border: 0; }
    label { min-height: 2.25rem; border: 0; border-radius: var(--radio); background: var(--tenue); color: var(--texto); }
    label:has(:checked) { background: var(--texto); color: var(--fondo); font-weight: 550; }
  }
</style>
