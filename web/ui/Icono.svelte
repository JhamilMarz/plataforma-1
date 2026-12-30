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
    plan: 'M4 4h16v5H4zM4 13h7v7H4zM15 13h5v7h-5z',
    personas: 'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM3 20c0-4 2.5-6 6-6s6 2 6 6M16 5a3.5 3.5 0 0 1 0 6M18 14.5c2 .8 3 2.7 3 5.5',
    reproducir: 'M8 5l11 7-11 7z',
    pausar: 'M7 5.5h2.5v13H7zM14.5 5.5H17v13h-2.5z',
    anterior: 'M18 6v12l-9-6zM6 6v12',
    siguiente: 'M6 6v12l9-6zM18 6v12',
    aleatorio: 'M3 7h3.5c4 0 6 10 10 10H20M3 17h3.5c1.6 0 2.9-1.6 4-3.6M13 10.4C14.1 8.5 15.2 7 16.5 7H20M18 4.5l2.5 2.5L18 9.5M18 14.5l2.5 2.5L18 19.5',
    repetir: 'M17 3.5l3 3-3 3M20 6.5H7a3 3 0 0 0-3 3V12M7 20.5l-3-3 3-3M4 17.5h13a3 3 0 0 0 3-3V12',
    corazon: 'M12 20C5.5 15.5 3 12.5 3 9a4.5 4.5 0 0 1 9-1.5A4.5 4.5 0 0 1 21 9c0 3.5-2.5 6.5-9 11z',
    volumen: 'M4 9.5v5h3.5L12 19V5L7.5 9.5zM15.5 9a4 4 0 0 1 0 6M18 6.5a8 8 0 0 1 0 11',
    silencio: 'M4 9.5v5h3.5L12 19V5L7.5 9.5zM16 9.5l5 5M21 9.5l-5 5',
    cola: 'M4 6h16M4 11h16M4 16h8M15 15v5l5-2.5z',
    musica: 'M9 18V6l10-2v12M9 18a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0zM19 16a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0z',
    // Sol de Lucide, licencia ISC: web/plataforma/public/licencias.txt
    sol: 'M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41',
    actividad: 'M12 7v5l3 2M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z',
  }
  export type NombreIcono = keyof typeof trazos
</script>

<script lang="ts">
  let { nombre, medida = 20, lleno = false }: { nombre: NombreIcono; medida?: number; /** Pinta también el interior. */ lleno?: boolean } = $props()
</script>

<svg class={{ lleno }} width={medida} height={medida} viewBox="0 0 24 24" aria-hidden="true" stroke-width={nombre === 'puntos' ? 3 : 1.7}><path d={trazos[nombre]} /></svg>

<style>
  svg { flex: none; fill: none; stroke: currentColor; stroke-linecap: round; stroke-linejoin: round; }
  .lleno { fill: currentColor; }
</style>
