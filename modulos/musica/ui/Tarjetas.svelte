<!-- Álbumes, artistas o listas en tarjetas. En `fila` se deslizan de costado. -->
<script lang="ts" module>
  export interface Tarjeta { clave: string; titulo: string; detalle: string; ruta: string; portada: string | null; ids: string[]; icono?: import('@plataforma/ui').NombreIcono }
</script>

<script lang="ts">
  import BotonTocar from './BotonTocar.svelte'
  import Caratula from './Caratula.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { reproductor } from './reproductor.svelte.ts'
  let { tarjetas, redondas = false, fila = false }: { tarjetas: Tarjeta[]; redondas?: boolean; fila?: boolean } = $props()
</script>

<ul class={{ fila }}>
  {#each tarjetas as t (t.clave)}
    {const suena = $derived(reproductor.sonando && reproductor.origen?.ruta === t.ruta)}
    <li class={{ suena }}>
      <div class="tapa">
        <Caratula portada={t.portada} nombre={t.titulo} redonda={redondas} icono={t.icono} />
        {#if t.ids.length > 0}<div class="tocar"><BotonTocar etiqueta="Reproducir {t.titulo}" sonando={suena} medida={2.75} onclick={() => reproductor.alternarOrigen(t.ids, { nombre: t.titulo, ruta: t.ruta })} /></div>{/if}
      </div>
      <a href={biblioteca.m.enlace(t.ruta)}>{t.titulo}</a>
      <span>{t.detalle}</span>
    </li>
  {/each}
</ul>

<style>
  ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(10.5rem, 1fr)); gap: var(--e2); margin: 0 calc(-1 * var(--e3)); padding: 0; list-style: none; }
  li { position: relative; display: grid; align-content: start; min-width: 0; padding: var(--e3); border-radius: calc(var(--radio) * 1.5); }
  li:hover, li:focus-within { background: var(--tenue); }
  .tapa { position: relative; margin-bottom: var(--e2); }
  .tocar { position: absolute; right: var(--e2); bottom: var(--e2); z-index: 1; opacity: 0; translate: 0 6px; transition: opacity 0.15s, translate 0.15s; border-radius: 50%; box-shadow: var(--sombra); }
  li:is(:hover, :focus-within, .suena) .tocar { opacity: 1; translate: 0; }
  a, li > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  a { color: var(--texto); font-weight: 600; text-decoration: none; }
  a::after { content: ''; position: absolute; inset: 0; }
  li > span { color: var(--texto-suave); font-size: 0.875rem; }
  .fila { grid-auto-flow: column; grid-template-columns: none; grid-auto-columns: 11.5rem; overflow-x: auto; scroll-snap-type: x proximity; scrollbar-width: thin; }
  .fila li { scroll-snap-align: start; }
  @media (hover: none) { .tocar { display: none; } }
  @media (max-width: 599px) {
    ul { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0; }
    .fila { grid-template-columns: none; grid-auto-columns: 9.5rem; scrollbar-width: none; }
  }
  @media (prefers-reduced-motion: reduce) { .tocar { transition: none; } }
</style>
