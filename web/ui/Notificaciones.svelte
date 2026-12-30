<!-- Muestra lo que manda notificar(). Ya está en el marco: un módulo no lo pone. -->
<script lang="ts">
  import Icono from './Icono.svelte'
  import { notificaciones, quitar } from './notificar.svelte.ts'
  const lista = $derived(notificaciones())
  // Un popover queda sobre las ventanas abiertas. Se reabre con cada mensaje.
  function mostrar(nodo: HTMLElement) {
    if (nodo.matches(':popover-open')) nodo.hidePopover()
    if (lista.length) nodo.showPopover()
  }
</script>

<div popover="manual" role="status" {@attach mostrar}>
  {#each lista as n (n.id)}
    <p class={n.tipo}>
      <span>{n.texto}</span>
      {#if n.accion}<button type="button" onclick={() => { quitar(n.id); n.accion!.alElegir() }}>{n.accion.texto}</button>{/if}
      <button type="button" aria-label="Cerrar" onclick={() => quitar(n.id)}><Icono nombre="cerrar" medida={18} /></button>
    </p>
  {/each}
</div>

<style>
  div { position: fixed; inset: auto auto calc(var(--e4) + var(--pie, 0px)) 50%; translate: -50%; width: max-content; max-width: min(30rem, calc(100vw - 2rem)); margin: 0; padding: 0; border: 0; background: none; overflow: visible; }
  p { display: flex; align-items: center; gap: var(--e2); margin: var(--e2) 0 0; border: 1px solid var(--borde-control); padding: var(--e1) var(--e1) var(--e1) var(--e4); border-radius: var(--radio); background: var(--menu-fuerte); color: var(--sobre-menu); box-shadow: var(--sombra); }
  .error { background: var(--peligro); color: var(--fondo); }
  span { margin-right: auto; padding: var(--e2) 0; }
  button { display: grid; place-items: center; min-width: 2.25rem; min-height: 2.25rem; border: 0; border-radius: var(--radio); background: none; font-weight: 600; cursor: pointer; }
  button:focus-visible { outline-color: currentColor; }
  @media (max-width: 599px) { div { bottom: calc(5.5rem + var(--pie, 0px)); } }
</style>
