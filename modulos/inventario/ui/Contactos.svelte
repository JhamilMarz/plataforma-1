<!-- Clientes o proveedores: la lista, o la ficha de uno con su historial. -->
<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import Contacto from './Contacto.svelte'
  import ListaContactos from './ListaContactos.svelte'
  import type { Tipo } from './textos.ts'
  let { m, tipo }: { m: ContextoModulo; tipo: Tipo } = $props()
</script>

{#if m.params.id}<Contacto {m} {tipo} id={m.params.id} />{:else}<ListaContactos {m} {tipo} />{/if}
