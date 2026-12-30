<!-- Una lista de canciones. Muestra de a 100, para abrir rápido una biblioteca
     grande. -->
<script lang="ts">
  import { Icono, Menu, type Opcion } from '@plataforma/ui'
  import Caratula from './Caratula.svelte'
  import MeGusta from './MeGusta.svelte'
  import { biblioteca, ventanas } from './biblioteca.svelte.ts'
  import { claveAlbum, nombreArtista, reloj, simple } from './catalogo.ts'
  import { reproductor, type Origen } from './reproductor.svelte.ts'
  import type { Cancion, Lista } from './tipos.gen.ts'

  let { canciones, origen, pistas = false, lista }: {
    canciones: Cancion[]
    origen: Origen
    /** En un álbum: el número de pista en vez de la portada. */
    pistas?: boolean
    /** En una lista propia: permite quitar y ordenar. */
    lista?: Lista
  } = $props()

  const PASO = 100
  let visibles = $state(PASO)
  let arrastra = $state<number | null>(null)
  let encima = $state<number | null>(null)
  const ids = $derived(canciones.map((c) => c.id))
  const enlace = (ruta: string) => biblioteca.m.enlace(ruta)

  function tocar(c: Cancion) {
    if (reproductor.actual?.id === c.id && reproductor.origen?.ruta === origen.ruta) reproductor.alternar()
    else reproductor.tocar(ids, origen, c.id)
  }
  function mover(desde: number, hasta: number) {
    if (!lista || desde === hasta || !(hasta in ids)) return
    void biblioteca.ordenarLista(lista, ids.toSpliced(desde, 1).toSpliced(hasta, 0, ids[desde]!))
  }
  function opciones(c: Cancion, i: number): Opcion[] {
    return [
      { texto: 'Reproducir a continuación', alElegir: () => reproductor.agregar([c.id], true) },
      { texto: 'Agregar a la cola', alElegir: () => reproductor.agregar([c.id], false) },
      { texto: 'Agregar a una lista', alElegir: () => (ventanas.elegirLista = [c.id]) },
      ...(lista ? [
        ...(i > 0 ? [{ texto: 'Subir en la lista', alElegir: () => mover(i, i - 1) }] : []),
        ...(i < ids.length - 1 ? [{ texto: 'Bajar en la lista', alElegir: () => mover(i, i + 1) }] : []),
        { texto: 'Quitar de esta lista', alElegir: () => void biblioteca.ordenarLista(lista, ids.toSpliced(i, 1)) },
      ] : []),
      { texto: 'Ir al artista', href: enlace(`/artistas/${encodeURIComponent(simple(nombreArtista(c)))}`) },
      ...(c.album && !pistas ? [{ texto: 'Ir al álbum', href: enlace(`/albumes/${encodeURIComponent(claveAlbum(c))}`) }] : []),
      ...(biblioteca.puedeAdministrar() ? [
        { texto: 'Editar datos', alElegir: () => (ventanas.editar = c) },
        { texto: 'Eliminar de la biblioteca', peligro: true, alElegir: () => (ventanas.eliminar = c) },
      ] : []),
    ]
  }
  function alVer(nodo: HTMLElement) {
    const o = new IntersectionObserver(([e]) => { if (e!.isIntersecting) visibles += PASO }, { rootMargin: '600px' })
    o.observe(nodo)
    return () => o.disconnect()
  }
</script>

<ol class={{ pistas }}>
  {#each canciones.slice(0, visibles) as c, i (c.id)}
    {const actual = $derived(reproductor.actual?.id === c.id)}
    <li
      class={{ actual, encima: encima === i && arrastra !== null && arrastra !== i, abajo: arrastra !== null && arrastra < i }}
      draggable={lista ? 'true' : undefined}
      ondragstart={(e) => { arrastra = i; e.dataTransfer!.effectAllowed = 'move' }}
      ondragend={() => (arrastra = encima = null)}
      ondragover={(e) => { if (arrastra !== null) { e.preventDefault(); encima = i } }}
      ondrop={(e) => { if (arrastra !== null) { e.preventDefault(); mover(arrastra, i) } }}
    >
      {#if pistas}
        <span class="numero">{#if actual}<Icono nombre={reproductor.sonando ? 'volumen' : 'pausar'} medida={18} />{:else}{c.pista || i + 1}{/if}</span>
      {:else}
        <span class="tapa"><Caratula portada={c.portada} nombre={c.album || c.titulo} />
          {#if actual}<span class="marca"><Icono nombre={reproductor.sonando ? 'volumen' : 'pausar'} medida={20} /></span>{/if}</span>
      {/if}
      <span class="texto">
        <button type="button" class="titulo" aria-label="Reproducir «{c.titulo}» de {nombreArtista(c)}" aria-current={actual ? 'true' : undefined} onclick={() => tocar(c)}>{c.titulo}</button>
        <span class="suave">{nombreArtista(c)}</span>
      </span>
      {#if !pistas}<span class="album suave">{#if c.album}<a href={enlace(`/albumes/${encodeURIComponent(claveAlbum(c))}`)}>{c.album}</a>{/if}</span>{/if}
      <MeGusta {c} />
      <span class="tiempo suave">{reloj(c.duracion_ms / 1000)}</span>
      <Menu etiqueta="Opciones de «{c.titulo}»" opciones={opciones(c, i)} />
    </li>
  {/each}
</ol>
{#if visibles < canciones.length}<div {@attach alVer}></div>{/if}

<style>
  ol { margin: 0 calc(-1 * var(--e2)); padding: 0; list-style: none; }
  li {
    position: relative; display: grid; grid-template-columns: 2.75rem minmax(0, 5fr) minmax(0, 3fr) auto 3.5rem auto; align-items: center; gap: var(--e3);
    min-height: 3.75rem; padding: 0 var(--e2); border-radius: var(--radio); content-visibility: auto; contain-intrinsic-height: 3.75rem;
  }
  .pistas li { grid-template-columns: 2rem minmax(0, 1fr) auto 3.5rem auto; }
  li:hover, li:focus-within { background: var(--tenue); }
  li:has(:popover-open) { content-visibility: visible; }
  .encima { box-shadow: inset 0 2px var(--acento); }
  .encima.abajo { box-shadow: inset 0 -2px var(--acento); }
  .tapa { position: relative; }
  .marca { position: absolute; inset: 0; display: grid; place-items: center; border-radius: var(--radio); background: var(--velo); color: var(--sobre-menu); }
  .numero { display: grid; place-items: center; color: var(--texto-suave); font-variant-numeric: tabular-nums; }
  .texto { display: grid; min-width: 0; }
  .titulo { padding: 0; border: 0; background: none; font-weight: 550; text-align: left; cursor: pointer; }
  /* Toda la fila responde al clic; lo demás queda por encima. */
  .titulo::after { content: ''; position: absolute; inset: 0; }
  .titulo:focus-visible { outline: 0; }
  .titulo:focus-visible::after { outline: 2px solid var(--acento); outline-offset: -2px; border-radius: var(--radio); }
  .titulo, .suave { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .suave { color: var(--texto-suave); font-size: 0.875rem; }
  .actual .titulo, .actual .numero { color: var(--acento); }
  li > :global(button), a { position: relative; z-index: 1; }
  a { color: inherit; text-decoration: none; }
  a:hover { text-decoration: underline; }
  .tiempo { text-align: right; font-variant-numeric: tabular-nums; }
  @media (max-width: 1023px) {
    li { grid-template-columns: 2.75rem minmax(0, 1fr) auto 3rem auto; }
    .album { display: none; }
  }
  @media (max-width: 599px) {
    li { grid-template-columns: 2.75rem minmax(0, 1fr) auto auto; gap: var(--e2); }
    .pistas li { grid-template-columns: 1.5rem minmax(0, 1fr) auto auto; }
    .tiempo { display: none; }
  }
</style>
