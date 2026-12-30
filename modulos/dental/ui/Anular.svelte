<!-- Pide el motivo antes de anular algo que no se borra. -->
<script lang="ts">
  import { Campo, Ventana, crearFormulario, largo, requerido } from '@plataforma/ui'
  let { titulo, detalle, alAnular, alCerrar }: { titulo: string; detalle: string; alAnular: (motivo: string) => Promise<void>; alCerrar: () => void } = $props()
  const f = crearFormulario({ motivo: '' }, { motivo: [requerido('Escribe el motivo.'), largo(1, 300)] }, (d) => alAnular(d.motivo))
</script>

<Ventana {titulo} accion="Anular" {f} {alCerrar}>
  <p>{detalle}</p>
  <Campo etiqueta="Motivo" obligatorio autocomplete="off" bind:valor={f.valores.motivo} error={f.errores.motivo} />
</Ventana>

<style>p { margin: 0; color: var(--texto-suave); }</style>
