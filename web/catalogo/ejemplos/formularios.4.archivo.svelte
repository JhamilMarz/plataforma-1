<!-- Archivo y lienzo: Archivo revisa el tipo y el tamaño. Lienzo sirve para firmas, con deshacer; imagen() entrega un PNG y los trazos se pueden guardar como datos. -->
<script lang="ts">
  import { Archivo, Boton, Lienzo, notificar, type Trazo } from '@plataforma/ui'
  let factura = $state<File | null>(null)
  let firma = $state<Trazo[]>([])
  let lienzo: Lienzo

  async function usar() {
    const png = await lienzo.imagen()
    notificar(`Firma lista, pesa ${Math.round(png!.size / 1024)} KB`)
  }
</script>

<div>
  <Archivo etiqueta="Factura" bind:archivo={factura} tipos={['.pdf', '.jpg', '.png']} maximoMB={2} />
  <Lienzo etiqueta="Firma de quien recibe" bind:this={lienzo} bind:trazos={firma} />
  <p><Boton tono="principal" disabled={!firma.length} onclick={usar}>Usar esta firma</Boton></p>
</div>

<style>
  div { display: grid; gap: var(--e5); max-width: 28rem; }
  p { margin: 0; }
</style>
