<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import BotonTocar from './BotonTocar.svelte'
  import Caratula from './Caratula.svelte'
  import Filas from './Filas.svelte'
  import Pantalla from './Pantalla.svelte'
  import Subir from './Subir.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { reproductor } from './reproductor.svelte.ts'
  import { cuantas, deAlbum, deArtista, deLista } from './tarjetas.ts'

  let { m }: { m: ContextoModulo } = $props()
  const hora = new Date().getHours()
  const saludo = hora >= 5 && hora < 12 ? 'Buenos días' : hora >= 12 && hora < 19 ? 'Buenas tardes' : 'Buenas noches'

  const gusta = $derived(biblioteca.favoritas)
  const accesos = $derived([
    ...(gusta.length > 0 ? [{ clave: 'gusta', titulo: 'Tus me gusta', detalle: cuantas(gusta.length), ruta: '/favoritas', portada: null, ids: gusta.map((c) => c.id), icono: 'corazon' as const }] : []),
    ...biblioteca.listas.map(deLista),
  ].slice(0, 8))
  const recientes = $derived(biblioteca.canciones.filter((c) => c.ultima).sort((a, b) => b.ultima!.localeCompare(a.ultima!)).slice(0, 8))
  const frecuentes = $derived(biblioteca.canciones.filter((c) => c.veces > 1).sort((a, b) => b.veces - a.veces).slice(0, 8))
  // El catálogo llega de lo más nuevo a lo más antiguo.
  const nuevos = $derived.by(() => {
    const lugar = new Map(biblioteca.canciones.map((c, i) => [c.id, i]))
    const primero = (a: { canciones: { id: string }[] }) => Math.min(...a.canciones.map((c) => lugar.get(c.id)!))
    return biblioteca.albumes.toSorted((a, b) => primero(a) - primero(b)).slice(0, 12)
  })
  const artistas = $derived(biblioteca.artistas.toSorted((a, b) => b.canciones.length - a.canciones.length).slice(0, 12))
</script>

<Pantalla {m} titulo={saludo}>
  {#snippet acciones()}{#if m.puede('musica.administrar')}<Subir />{/if}{/snippet}
  {#if accesos.length > 0}
    <ul>
      {#each accesos as t (t.clave)}
        {const suena = $derived(reproductor.sonando && reproductor.origen?.ruta === t.ruta)}
        <li>
          <div class="tapa"><Caratula portada={t.portada} nombre={t.titulo} icono={t.icono} /></div>
          <a href={m.enlace(t.ruta)}>{t.titulo}</a>
          {#if t.ids.length > 0}<div class="tocar"><BotonTocar etiqueta="Reproducir {t.titulo}" sonando={suena} medida={2.5} onclick={() => reproductor.alternarOrigen(t.ids, { nombre: t.titulo, ruta: t.ruta })} /></div>{/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if recientes.length > 0}<h2>Escuchadas hace poco</h2><Filas canciones={recientes} origen={{ nombre: 'Escuchadas hace poco', ruta: '#recientes' }} />{/if}
  {#if nuevos.length > 0}<h2>Álbumes nuevos</h2><Tarjetas tarjetas={nuevos.map(deAlbum)} fila />{/if}
  {#if frecuentes.length > 0}<h2>Lo que más escuchas</h2><Filas canciones={frecuentes} origen={{ nombre: 'Lo que más escuchas', ruta: '#frecuentes' }} />{/if}
  <h2>Artistas</h2><Tarjetas tarjetas={artistas.map(deArtista)} redondas fila />
</Pantalla>

<style>
  ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr)); gap: var(--e3); margin: 0; padding: 0; list-style: none; }
  li { position: relative; display: flex; align-items: center; gap: var(--e3); min-width: 0; overflow: hidden; border-radius: var(--radio); background: var(--tenue); }
  li:hover { background: var(--borde); }
  .tapa { flex: none; width: 4rem; }
  .tapa > :global(span) { border-radius: 0; }
  a { flex: 1; min-width: 0; overflow: hidden; color: var(--texto); font-weight: 600; text-decoration: none; text-overflow: ellipsis; }
  a::after { content: ''; position: absolute; inset: 0; }
  .tocar { position: relative; z-index: 1; margin-right: var(--e3); }
  h2 { margin: var(--e6) 0 var(--e2); font-size: 1.25rem; }
  @media (max-width: 599px) {
    ul { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--e2); }
    .tapa { width: 3.25rem; }
    a { font-size: 0.875rem; line-height: 1.25; }
    .tocar { display: none; }
  }
</style>
