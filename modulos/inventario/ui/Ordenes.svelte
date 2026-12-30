<!-- Ventas o compras: elige la pantalla según la ruta. -->
<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import EditarOrden from './EditarOrden.svelte'
  import ListaOrdenes from './ListaOrdenes.svelte'
  import Orden from './Orden.svelte'
  import type { Tipo } from './textos.ts'
  let { m, tipo }: { m: ContextoModulo; tipo: Tipo } = $props()
  const { id, accion } = $derived(m.params)
</script>

{#if !id || id === 'ver'}
  <ListaOrdenes {m} {tipo} estado={accion} />
{:else if id === 'nueva' || id === 'reponer'}
  <EditarOrden {m} {tipo} reponer={id === 'reponer'} />
{:else if accion}
  <EditarOrden {m} {tipo} {id} copiar={accion === 'repetir'} />
{:else}
  <Orden {m} {tipo} {id} />
{/if}
