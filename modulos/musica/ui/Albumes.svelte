<script lang="ts">
  import { Vacio, type ContextoModulo } from '@plataforma/ui'
  import Pantalla from './Pantalla.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { deAlbum } from './tarjetas.ts'
  let { m }: { m: ContextoModulo } = $props()
</script>

<Pantalla {m} titulo="Álbumes">
  {#if biblioteca.albumes.length > 0}<Tarjetas tarjetas={biblioteca.albumes.map(deAlbum)} />
  {:else}<Vacio icono="musica" titulo="Ninguna canción tiene álbum" detalle="Se lee de cada mp3, y quien administra puede escribirlo en Editar datos." />{/if}
</Pantalla>
