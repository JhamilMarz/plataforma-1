<script lang="ts">
  import { Vacio, type ContextoModulo } from '@plataforma/ui'
  import Ficha from './Ficha.svelte'
  import Pantalla from './Pantalla.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { deAlbum } from './tarjetas.ts'
  let { m }: { m: ContextoModulo } = $props()
  const clave = $derived(decodeURIComponent(m.params.clave ?? ''))
  const album = $derived(biblioteca.albumes.find((a) => a.clave === clave))
</script>

<Pantalla {m}>
  {#if album}
    <Ficha tipo="Álbum" titulo={album.nombre} detalle={[album.artista, album.anio || ''].filter(Boolean).join(' · ')} portada={album.portada} ruta={deAlbum(album).ruta} canciones={album.canciones} pistas />
  {:else}<Vacio icono="musica" titulo="Este álbum ya no está" detalle="Pudo cambiar de nombre." accion={{ texto: 'Ver álbumes', href: m.enlace('/albumes') }} />{/if}
</Pantalla>
