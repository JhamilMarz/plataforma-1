<!-- Un álbum, un artista o una lista: portada grande, botones y canciones. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Icono, Menu, type NombreIcono, type Opcion } from '@plataforma/ui'
  import BotonTocar from './BotonTocar.svelte'
  import Caratula from './Caratula.svelte'
  import Filas from './Filas.svelte'
  import { ventanas } from './biblioteca.svelte.ts'
  import { resumen } from './catalogo.ts'
  import { reproductor } from './reproductor.svelte.ts'
  import type { Cancion, Lista } from './tipos.gen.ts'

  let { tipo, titulo, detalle, portada, redonda, icono, ruta, canciones, opciones = [], lista, pistas, children }: {
    tipo: string
    titulo: string
    detalle?: string
    portada: string | null | undefined
    redonda?: boolean
    icono?: NombreIcono
    ruta: string
    canciones: Cancion[]
    opciones?: Opcion[]
    lista?: Lista
    pistas?: boolean
    /** Entre los botones y las canciones. */
    children?: Snippet
  } = $props()

  const ids = $derived(canciones.map((c) => c.id))
  const origen = $derived({ nombre: titulo, ruta })
  const suena = $derived(reproductor.sonando && reproductor.origen?.ruta === ruta)
  const todas = $derived<Opcion[]>([
    ...(ids.length > 0 ? [
      { texto: 'Agregar a la cola', alElegir: () => reproductor.agregar(ids, false) },
      { texto: 'Agregar a una lista', alElegir: () => (ventanas.elegirLista = ids) },
    ] : []),
    ...opciones,
  ])
</script>

<header>
  <div class="tapa"><Caratula {portada} nombre={titulo} {redonda} {icono} /></div>
  <div class="datos">
    <span class="tipo">{tipo}</span>
    <h1>{titulo}</h1>
    {#if detalle}<p>{detalle}</p>{/if}
    <p class="suave">{resumen(canciones)}</p>
  </div>
</header>
<div class="botones">
  {#if ids.length > 0}
    <BotonTocar etiqueta="Reproducir" sonando={suena} onclick={() => reproductor.alternarOrigen(ids, origen)} />
    <button type="button" class={{ si: reproductor.aleatorio }} aria-pressed={reproductor.aleatorio} aria-label="Orden aleatorio" title="Orden aleatorio" onclick={reproductor.cambiarAleatorio}><Icono nombre="aleatorio" medida={26} /></button>
  {/if}
  {#if todas.length > 0}<Menu etiqueta="Opciones de {titulo}" opciones={todas} />{/if}
</div>
{@render children?.()}
<Filas {canciones} {origen} {lista} {pistas} />

<style>
  header { display: flex; align-items: flex-end; gap: var(--e5); }
  .tapa { flex: none; width: clamp(8rem, 18vw, 13rem); }
  .tapa > :global(span) { box-shadow: var(--sombra); }
  .datos { min-width: 0; }
  .tipo { font-size: 0.875rem; font-weight: 550; }
  h1 { margin: var(--e1) 0 var(--e2); overflow-wrap: anywhere; font-size: clamp(1.625rem, 4.5vw, 3rem); font-weight: 750; letter-spacing: -0.02em; line-height: 1.1; }
  p { margin: 0; }
  .suave { color: var(--texto-suave); }
  .botones { display: flex; align-items: center; gap: var(--e4); margin: var(--e4) 0; }
  .botones > button { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: 50%; background: none; color: var(--texto-suave); cursor: pointer; }
  .botones > button.si { color: var(--acento); }
  @media (max-width: 599px) {
    header { flex-direction: column; align-items: center; gap: var(--e3); text-align: center; }
    .tapa { width: 11.5rem; }
  }
</style>
