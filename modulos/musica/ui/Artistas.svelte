<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import Pantalla from './Pantalla.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { deArtista } from './tarjetas.ts'
  let { m }: { m: ContextoModulo } = $props()
</script>

<Pantalla {m} titulo="Artistas"><Tarjetas tarjetas={biblioteca.artistas.map(deArtista)} redondas /></Pantalla>
