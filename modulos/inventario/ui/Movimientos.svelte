<script lang="ts">
  import { Cabecera, Pestanas, type ContextoModulo } from '@plataforma/ui'
  import TablaMovimientos from './TablaMovimientos.svelte'
  let { m }: { m: ContextoModulo } = $props()
  let tipo = $state('')
</script>

<Cabecera titulo="Movimientos" />
<Pestanas etiqueta="Tipo de movimiento" bind:valor={tipo} opciones={[{ id: '', texto: 'Todos' }, { id: 'venta', texto: 'Ventas' }, { id: 'compra', texto: 'Compras' }, { id: 'ajuste', texto: 'Ajustes' }, { id: 'traslado', texto: 'Traslados' }, { id: 'devolucion_venta', texto: 'Devoluciones' }]} />
<TablaMovimientos {m} {tipo} />
