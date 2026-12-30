<!-- Lugar de lo que está por llegar. Tarda un poco en aparecer, para no
     parpadear cuando la respuesta es rápida. -->
<script lang="ts">
  let { filas = 4 }: { filas?: number } = $props()
</script>

<div role="status" aria-label="Cargando">{#each { length: filas }, i (i)}<i></i>{/each}</div>

<style>
  div { display: grid; gap: var(--e4); padding: var(--e4) 0; animation: ver 0s 0.3s both; }
  i { height: 1rem; border-radius: var(--radio); background: var(--borde); animation: latir 1.4s ease-in-out infinite alternate; }
  i:nth-child(3n + 2) { width: 80%; }
  i:nth-child(3n) { width: 60%; }
  @keyframes ver { from { visibility: hidden; } }
  @keyframes latir { to { opacity: 0.4; } }
  @media (prefers-reduced-motion: reduce) { i { animation: none; } }
</style>
