<!-- Título de la pantalla con su acción principal. En el celular la acción es
     un botón flotante. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'

  let { titulo, accion, children }: {
    titulo: string
    /** Crear algo: "Nuevo producto". Lleva href u onclick. */
    accion?: { texto: string } & ({ href: string } | { onclick: () => void })
    children?: Snippet
  } = $props()
</script>

<div>
  <h1>{titulo}</h1>
  {@render children?.()}
  {#if accion}
    <svelte:element this={'href' in accion ? 'a' : 'button'} class="accion" {...'href' in accion ? { href: accion.href } : { type: 'button', onclick: accion.onclick }}>
      <Icono nombre="mas" /><span>{accion.texto}</span>
    </svelte:element>
  {/if}
</div>

<style>
  div { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2); min-height: var(--control); margin-bottom: var(--e4); }
  h1 { margin-right: auto; }
  .accion {
    display: inline-flex; align-items: center; justify-content: center; gap: var(--e2);
    min-height: var(--control); padding: 0 var(--e4) 0 var(--e3); border: 0; border-radius: var(--radio);
    background: var(--acento); color: var(--sobre-acento); font-weight: 550; text-decoration: none; white-space: nowrap; cursor: pointer;
  }
  .accion:hover { background: var(--acento-fuerte); }
  @media (max-width: 599px) {
    .accion {
      position: fixed; right: var(--e4); bottom: calc(var(--e4) + var(--pie, 0px)); z-index: 3; width: 3.5rem; height: 3.5rem; padding: 0;
      border-radius: 1rem; box-shadow: 0 3px 10px rgb(0 0 0 / 0.3);
    }
    .accion span { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  }
</style>
