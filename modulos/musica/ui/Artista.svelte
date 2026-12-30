<script lang="ts">
  import { Vacio, type ContextoModulo } from '@plataforma/ui'
  import Ficha from './Ficha.svelte'
  import Pantalla from './Pantalla.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { agruparAlbumes, simple } from './catalogo.ts'
  import { deAlbum, deArtista } from './tarjetas.ts'
  let { m }: { m: ContextoModulo } = $props()
  const nombre = $derived(decodeURIComponent(m.params.nombre ?? ''))
  const artista = $derived(biblioteca.artistas.find((a) => simple(a.nombre) === nombre))
  // El álbum completo, aunque ahí participen otros artistas.
  const albumes = $derived.by(() => {
    const suyos = new Set(agruparAlbumes(artista?.canciones ?? []).map((a) => a.clave))
    return biblioteca.albumes.filter((a) => suyos.has(a.clave))
  })
</script>

<Pantalla {m}>
  {#if artista}
    <Ficha tipo="Artista" titulo={artista.nombre} portada={artista.portada} redonda ruta={deArtista(artista).ruta} canciones={artista.canciones} />
    {#if albumes.length > 0}<h2>Álbumes</h2><Tarjetas tarjetas={albumes.map(deAlbum)} fila />{/if}
  {:else}<Vacio icono="musica" titulo="Este artista ya no está" detalle="Pudo cambiar de nombre." accion={{ texto: 'Ver artistas', href: m.enlace('/artistas') }} />{/if}
</Pantalla>

<style>
  h2 { margin: var(--e6) 0 var(--e2); font-size: 1.25rem; }
</style>
