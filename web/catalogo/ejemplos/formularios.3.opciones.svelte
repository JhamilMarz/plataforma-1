<!-- Elegir entre pocas opciones: Eleccion para una, Opciones para varias e Interruptor para algo que se aplica al instante. -->
<script lang="ts">
  import { Eleccion, Interruptor, Opciones, notificar } from '@plataforma/ui'
  let pago = $state('qr')
  let avisos = $state(['correo'])
  let visible = $state(true)
</script>

<div>
  <Eleccion titulo="Forma de pago" bind:valor={pago} opciones={[{ id: 'qr', texto: 'QR', detalle: 'Se confirma al instante' }, { id: 'efectivo', texto: 'Efectivo' }]} />
  <Opciones titulo="Avisar por" bind:elegidas={avisos} opciones={[{ id: 'correo', texto: 'Correo' }, { id: 'mensaje', texto: 'Mensaje' }]} />
  <Interruptor etiqueta="Visible en la tienda" ayuda="Los clientes pueden comprarlo" bind:valor={visible} alCambiar={(v) => notificar(v ? 'Ya es visible' : 'Quedó oculto')} />
</div>

<style>
  div { display: grid; gap: var(--e5); max-width: 28rem; }
</style>
