<!-- Iconos: el conjunto completo. Se agrega uno en Icono.svelte cuando una pantalla lo necesita. -->
<script lang="ts">
  import { Icono, type NombreIcono } from '@plataforma/ui'
  const nombres: NombreIcono[] = ['menu', 'buscar', 'mas', 'puntos', 'abajo', 'izquierda', 'derecha', 'atras', 'plegar', 'cerrar', 'calendario', 'subir', 'listo', 'empresa', 'personas', 'actividad', 'reproducir', 'pausar', 'anterior', 'siguiente', 'aleatorio', 'repetir', 'corazon', 'volumen', 'silencio', 'cola', 'musica']
</script>

<ul>{#each nombres as n (n)}<li><Icono nombre={n} /> {n}</li>{/each}</ul>

<style>
  ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr)); gap: var(--e3); margin: 0; padding: 0; list-style: none; }
  li { display: flex; align-items: center; gap: var(--e2); }
</style>
