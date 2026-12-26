<!-- Iconos de línea. Para agregar uno, escribe aquí su trazo en 24 × 24. -->
<script module lang="ts">
  const trazos = {
    menu: 'M4 7h16M4 12h16M4 17h16',
    buscar: 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM20 20l-4-4',
    mas: 'M12 5v14M5 12h14',
    puntos: 'M5 12h.01M12 12h.01M19 12h.01',
    abajo: 'M7 10l5 5 5-5',
    izquierda: 'M14 7l-5 5 5 5',
    derecha: 'M10 7l5 5-5 5',
    atras: 'M19 12H5M11 6l-6 6 6 6',
    plegar: 'M11 7l-5 5 5 5M18 7l-5 5 5 5',
    cerrar: 'M6 6l12 12M18 6L6 18',
    calendario: 'M4 6h16v14H4zM4 10h16M8 3v4M16 3v4',
    subir: 'M12 16V5M8 9l4-4 4 4M4 15v5h16v-5',
    listo: 'M5 13l4 4L19 7',
    empresa: 'M4 20V5h10v15M14 10h6v10M3 20h18M8 9h2M8 13h2',
    personas: 'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM3 20c0-4 2.5-6 6-6s6 2 6 6M16 5a3.5 3.5 0 0 1 0 6M18 14.5c2 .8 3 2.7 3 5.5',
    actividad: 'M12 7v5l3 2M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z',
  }
  export type NombreIcono = keyof typeof trazos
</script>

<script lang="ts">
  let { nombre, medida = 20 }: { nombre: NombreIcono; medida?: number } = $props()
</script>

<svg width={medida} height={medida} viewBox="0 0 24 24" aria-hidden="true" stroke-width={nombre === 'puntos' ? 3 : 1.7}><path d={trazos[nombre]} /></svg>

<style>
  svg { flex: none; fill: none; stroke: currentColor; stroke-linecap: round; stroke-linejoin: round; }
</style>
