<!-- Botones, menú y confirmación: un botón principal por pantalla. Lo que no se puede deshacer pide confirmación. -->
<script lang="ts">
  import { Boton, Confirmar, Menu, notificar } from '@plataforma/ui'
  let confirmando = $state(false)
</script>

<p>
  <Boton tono="principal" onclick={() => notificar('Pedido guardado')}>Guardar</Boton>
  <Boton onclick={() => notificar('Pedido archivado', { accion: { texto: 'Deshacer', alElegir: () => notificar('Pedido recuperado') } })}>Archivar</Boton>
  <Boton onclick={() => notificar('No se pudo enviar. Intenta de nuevo.', { tipo: 'error' })}>Enviar</Boton>
  <Boton tono="peligro" onclick={() => (confirmando = true)}>Eliminar</Boton>
  <Boton disabled>No disponible</Boton>
  <Menu etiqueta="Más acciones" opciones={[{ texto: 'Imprimir', alElegir: () => print() }, { texto: 'Ver formularios', href: '#formularios' }]} />
</p>
{#if confirmando}
  <Confirmar titulo="¿Eliminar este pedido?" detalle="El pedido N.º 1000 se borrará y no se podrá recuperar." accion="Eliminar" alConfirmar={async () => { confirmando = false; notificar('Pedido eliminado') }} alCerrar={() => (confirmando = false)} />
{/if}

<style>
  p { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2); margin: 0; }
</style>
