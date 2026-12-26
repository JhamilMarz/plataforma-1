<!-- Datos de una ficha: nombre a la izquierda y valor a la derecha. -->
<script lang="ts">
  let { datos }: { /** Un valor vacío se muestra como raya. */ datos: { nombre: string; valor: string | number | null | undefined }[] } = $props()
</script>

<dl>{#each datos as d (d.nombre)}<dt>{d.nombre}</dt><dd>{d.valor === '' || d.valor == null ? '–' : d.valor}</dd>{/each}</dl>

<style>
  dl { display: grid; grid-template-columns: minmax(7rem, 12rem) minmax(0, 1fr); gap: var(--e3) var(--e4); margin: 0; }
  dt { color: var(--texto-suave); }
  dd { margin: 0; overflow-wrap: anywhere; }
</style>
