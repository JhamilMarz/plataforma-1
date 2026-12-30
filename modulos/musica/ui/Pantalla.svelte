<!-- Lo común a todas las pantallas: carga la biblioteca, busca en ella y recibe
     los mp3 que se sueltan encima. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Aviso, Boton, Buscador, Cargando, Icono, Vacio, type ContextoModulo } from '@plataforma/ui'
  import Filas from './Filas.svelte'
  import Subir, { recibir } from './Subir.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { coincide, nombreArtista } from './catalogo.ts'
  import { reproductor } from './reproductor.svelte.ts'
  import { deAlbum, deArtista, deLista } from './tarjetas.ts'

  let { m, titulo, acciones, siempre = false, children }: {
    m: ContextoModulo
    titulo?: string
    acciones?: Snippet
    /** Se muestra aunque todavía no haya canciones. */
    siempre?: boolean
    children: Snippet
  } = $props()

  // Al pasar a la música de otra empresa, la de la anterior se detiene.
  // svelte-ignore state_referenced_locally
  if (biblioteca.usar(m)) reproductor.detener()

  let busca = $state('')
  let encima = $state(false)
  const texto = $derived(busca.trim())
  const canciones = $derived(texto ? biblioteca.canciones.filter((c) => coincide(texto, c.titulo, nombreArtista(c), c.album)) : [])
  const albumes = $derived(texto ? biblioteca.albumes.filter((a) => coincide(texto, a.nombre, a.artista)).slice(0, 12) : [])
  const artistas = $derived(texto ? biblioteca.artistas.filter((a) => coincide(texto, a.nombre)).slice(0, 12) : [])
  const listas = $derived(texto ? biblioteca.listas.filter((l) => coincide(texto, l.nombre)).slice(0, 12) : [])
  const conArchivos = (e: DragEvent) => !(e.target as Element).closest?.('dialog') && biblioteca.puedeAdministrar() && !!e.dataTransfer?.types.includes('Files')
</script>

<svelte:window
  ondragover={(e) => { if (conArchivos(e)) { e.preventDefault(); encima = true } }}
  ondragleave={(e) => { if (!e.relatedTarget) encima = false }}
  ondrop={(e) => { if (conArchivos(e)) { e.preventDefault(); encima = false; recibir([...e.dataTransfer!.files]) } }}
/>

<Buscador etiqueta="¿Qué quieres escuchar?" bind:valor={busca} />

{#if biblioteca.error}
  <Aviso tipo="error">{biblioteca.error} <Boton onclick={() => biblioteca.cargar()}>Reintentar</Boton></Aviso>
{:else if biblioteca.cargando}
  <Cargando filas={6} />
{:else if texto}
  <h1>Resultados</h1>
  {#if canciones.length + albumes.length + artistas.length + listas.length === 0}
    <Vacio titulo="Nada coincide con «{texto}»" detalle="Prueba con menos palabras, o con el nombre del artista." />
  {/if}
  {#if canciones.length > 0}<h2>Canciones</h2><Filas {canciones} origen={{ nombre: `Búsqueda: ${texto}`, ruta: `?${texto}` }} />{/if}
  {#if artistas.length > 0}<h2>Artistas</h2><Tarjetas tarjetas={artistas.map(deArtista)} redondas fila />{/if}
  {#if albumes.length > 0}<h2>Álbumes</h2><Tarjetas tarjetas={albumes.map(deAlbum)} fila />{/if}
  {#if listas.length > 0}<h2>Tus listas</h2><Tarjetas tarjetas={listas.map(deLista)} fila />{/if}
{:else}
  {#if titulo}<div class="cabecera"><h1>{titulo}</h1>{@render acciones?.()}</div>{/if}
  {#if biblioteca.canciones.length === 0 && !siempre}
    <Vacio icono="musica" titulo="Todavía no hay música" detalle={biblioteca.puedeAdministrar() ? 'Sube tus mp3, o suéltalos sobre esta página. El título, el artista y la portada se leen de cada archivo.' : 'Cuando quien administra suba canciones, aparecerán aquí.'} />
    {#if biblioteca.puedeAdministrar()}<div class="centro"><Subir /></div>{/if}
  {:else}{@render children()}{/if}
{/if}

{#if encima}<div class="soltar"><Icono nombre="subir" medida={40} />Suelta tus mp3 para subirlos</div>{/if}

<style>
  h1 { margin-bottom: var(--e4); font-size: 1.625rem; }
  h2 { margin: var(--e5) 0 var(--e2); font-size: 1.1875rem; }
  .cabecera { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2); margin-bottom: var(--e4); }
  .cabecera h1 { margin: 0 auto 0 0; }
  .centro { display: grid; justify-items: center; }
  .soltar {
    position: fixed; inset: var(--e4); z-index: 5; display: grid; place-content: center; justify-items: center; gap: var(--e3); pointer-events: none;
    border: 3px dashed var(--acento); border-radius: 1rem; background: color-mix(in srgb, var(--fondo) 88%, transparent); font-size: 1.25rem; font-weight: 600;
  }
</style>
