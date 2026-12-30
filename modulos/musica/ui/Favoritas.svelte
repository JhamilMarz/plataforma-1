<script lang="ts">
  import { Vacio, type ContextoModulo } from '@plataforma/ui'
  import Ficha from './Ficha.svelte'
  import Pantalla from './Pantalla.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  let { m }: { m: ContextoModulo } = $props()
</script>

<Pantalla {m}>
  <Ficha tipo="Solo tú la ves" titulo="Tus me gusta" portada={null} icono="corazon" ruta="/favoritas" canciones={biblioteca.favoritas} />
  {#if biblioteca.favoritas.length === 0}<Vacio icono="corazon" titulo="Todavía no marcaste ninguna" detalle="Toca el corazón de una canción y la encontrarás aquí." accion={{ texto: 'Ver canciones', href: m.enlace('/canciones') }} />{/if}
</Pantalla>
