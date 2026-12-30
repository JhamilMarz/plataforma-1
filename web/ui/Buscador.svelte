<!-- Búsqueda de la pantalla. Se muestra en la barra superior; en el celular es
     una lupa que se abre al tocarla. -->
<script lang="ts">
  import Icono from './Icono.svelte'
  let { etiqueta, valor = $bindable() }: { etiqueta: string; valor: string } = $props()
</script>

<!-- Al moverla de lugar, quitarla queda a cargo nuestro y no de Svelte. -->
<label {@attach (nodo) => { document.querySelector('[data-buscador]')?.append(nodo); return () => nodo.remove() }}>
  <Icono nombre="buscar" />
  <input type="search" aria-label={etiqueta} placeholder={etiqueta} bind:value={valor} autocomplete="off" />
</label>

<style>
  label {
    display: flex; align-items: center; gap: var(--e2); width: 100%; max-width: 24rem; min-height: var(--control); padding: 0 var(--e3);
    border: 1px solid var(--borde-control); border-radius: 8px; background: var(--superficie); color: var(--texto-suave); cursor: text;
  }
  label:focus-within { outline: 2px solid var(--acento); }
  input { flex: 1; min-width: 0; padding: 0; border: 0; outline: 0; background: none; color: var(--texto); }
  @media (max-width: 599px) {
    label { width: var(--control); padding: 0; justify-content: center; gap: 0; border-color: transparent; background: none; color: inherit; }
    input { flex: 0 0 0; width: 0; opacity: 0; }
    label:is(:focus-within, :has(input:not(:placeholder-shown))) {
      position: absolute; inset: var(--e1) var(--e2); z-index: 1; width: auto; max-width: none; padding: 0 var(--e3); gap: var(--e2);
      border-color: var(--borde-control); background: var(--superficie);
    }
    label:is(:focus-within, :has(input:not(:placeholder-shown))) input { flex: 1; opacity: 1; }
  }
</style>
