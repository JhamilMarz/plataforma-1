<!-- Pasos y acordeón: un proceso largo por partes, y lo que se usa poco plegado. -->
<script lang="ts">
  import { Acordeon, Boton, Pasos } from '@plataforma/ui'
  let paso = $state(1)
</script>

<Pasos pasos={['Cliente', 'Productos', 'Pago', 'Listo']} actual={paso} />
<p>
  <Boton disabled={paso === 0} onclick={() => paso--}>Atrás</Boton>
  <Boton tono="principal" disabled={paso === 3} onclick={() => paso++}>Continuar</Boton>
</p>
<Acordeon titulo="¿Cómo se calcula el envío?" grupo="dudas" abierto>Según el peso y la ciudad de destino.</Acordeon>
<Acordeon titulo="¿Puedo cambiar un pedido pagado?" grupo="dudas">Sí, mientras no haya salido del almacén.</Acordeon>
