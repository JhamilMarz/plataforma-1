<!-- Botón que abre una lista de opciones. Sin children muestra tres puntos. -->
<script module lang="ts">
  export type Opcion = { texto: string; peligro?: boolean } & ({ href: string } | { alElegir: () => void })
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'

  let { etiqueta, titulo, opciones, children }: {
    /** Qué abre, para lectores de pantalla: "Acciones de Ana". */
    etiqueta: string
    /** Texto que encabeza la lista. */
    titulo?: string
    opciones: Opcion[]
    children?: Snippet
  } = $props()

  const id = $props.id()
  let boton: HTMLButtonElement
  let lista: HTMLDivElement

  // La lista flota sobre la página: antes de pintarse, se ubica junto al botón.
  function alCambiar(e: ToggleEvent) {
    if (e.newState === 'open') requestAnimationFrame(ubicar)
  }
  function ubicar() {
    const b = boton.getBoundingClientRect()
    const alto = lista.offsetHeight
    const abajo = b.bottom + 4
    lista.style.top = `${abajo + alto > innerHeight ? Math.max(8, b.top - alto - 4) : abajo}px`
    lista.style.left = `${Math.max(8, Math.min(b.right - lista.offsetWidth, innerWidth - lista.offsetWidth - 8))}px`
  }
</script>

<!-- Al desplazar la página, la lista quedaría lejos de su botón. -->
<svelte:window onscroll={() => lista.hidePopover()} />

<button bind:this={boton} type="button" class={{ puntos: !children }} popovertarget={id} aria-label={etiqueta} title={children ? undefined : etiqueta}>
  {#if children}{@render children()}{:else}<Icono nombre="puntos" />{/if}
</button>
<div bind:this={lista} {id} popover onbeforetoggle={alCambiar}>
  {#if titulo}<strong>{titulo}</strong>{/if}
  {#each opciones as o (o.texto)}
    {#if 'href' in o}
      <a href={o.href} onclick={() => lista.hidePopover()}>{o.texto}</a>
    {:else}
      <button type="button" class={{ peligro: o.peligro }} onclick={() => { lista.hidePopover(); o.alElegir() }}>{o.texto}</button>
    {/if}
  {/each}
</div>

<style>
  button { display: inline-flex; align-items: center; gap: var(--e1); min-height: var(--control); padding: 0; border: 0; border-radius: var(--radio); background: none; font-weight: 550; cursor: pointer; }
  .puntos { justify-content: center; width: var(--control); }
  .puntos:hover { background: var(--borde); }
  div {
    position: fixed; inset: auto; margin: 0; min-width: 12rem; max-width: calc(100vw - 1rem); padding: var(--e1);
    border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto);
    box-shadow: 0 6px 20px rgb(0 0 0 / 0.18); text-align: left;
  }
  strong { display: block; padding: var(--e2) var(--e3); overflow-wrap: anywhere; }
  div a, div button { display: flex; width: 100%; min-height: var(--control); align-items: center; padding: 0 var(--e3); border-radius: var(--radio); color: var(--texto); font-weight: 400; text-decoration: none; }
  div :is(a, button):hover { background: var(--tenue); }
  div .peligro { color: var(--peligro); }
</style>
