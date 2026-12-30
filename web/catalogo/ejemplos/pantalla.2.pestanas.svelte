<!-- Pestañas: partes de una ficha o filtros de una lista. En el celular la fila se desliza. -->
<script lang="ts">
  import { Avatar, Detalle, Panel, Pestanas } from '@plataforma/ui'
  let parte = $state('datos')
</script>

<Pestanas etiqueta="Parte de la ficha" bind:valor={parte} opciones={[
  { id: 'datos', texto: 'Datos' }, { id: 'pedidos', texto: 'Pedidos', cuenta: 12 }, { id: 'pagos', texto: 'Pagos', cuenta: 3 }, { id: 'notas', texto: 'Notas' },
]} />
{#if parte === 'datos'}
  <Panel titulo="Café del Valle" detalle="Cliente desde marzo de 2024">
    {#snippet acciones()}<Avatar nombre="Café del Valle" />{/snippet}
    <Detalle datos={[{ nombre: 'NIT', valor: '1020304050' }, { nombre: 'Correo', valor: 'compras@ejemplo.test' }, { nombre: 'Teléfono', valor: '' }]} />
  </Panel>
{:else}
  <p>Aquí va el contenido de «{parte}».</p>
{/if}
