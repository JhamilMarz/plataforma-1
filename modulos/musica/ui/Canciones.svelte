<script lang="ts">
  import { Boton, Icono, Seleccion, type ContextoModulo } from '@plataforma/ui'
  import Filas from './Filas.svelte'
  import Pantalla from './Pantalla.svelte'
  import Subir from './Subir.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { comparar, nombreArtista, resumen } from './catalogo.ts'
  import { reproductor } from './reproductor.svelte.ts'
  import type { Cancion } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let orden = $state('')
  const criterios: Record<string, (a: Cancion, b: Cancion) => number> = {
    titulo: (a, b) => comparar(a.titulo, b.titulo),
    artista: (a, b) => comparar(nombreArtista(a), nombreArtista(b)) || comparar(a.album, b.album) || a.pista - b.pista,
    album: (a, b) => comparar(a.album, b.album) || a.pista - b.pista,
    duracion: (a, b) => a.duracion_ms - b.duracion_ms,
  }
  const canciones = $derived(criterios[orden] ? biblioteca.canciones.toSorted(criterios[orden]) : biblioteca.canciones)
  const origen = { nombre: 'Canciones', ruta: '/canciones' }

  function mezcladas() {
    if (!reproductor.aleatorio) reproductor.cambiarAleatorio()
    reproductor.tocar(canciones.map((c) => c.id), origen)
  }
</script>

<Pantalla {m} titulo="Canciones">
  {#snippet acciones()}{#if m.puede('musica.administrar')}<Subir />{/if}{/snippet}
  <div class="barra">
    <Boton onclick={mezcladas}><Icono nombre="aleatorio" medida={18} /><span>Mezclar todo</span></Boton>
    <p>{resumen(canciones)}</p>
    <div class="orden"><Seleccion etiqueta="Ordenar por" bind:valor={orden} vacio="Lo más nuevo" opciones={[{ id: 'titulo', texto: 'Título' }, { id: 'artista', texto: 'Artista' }, { id: 'album', texto: 'Álbum' }, { id: 'duracion', texto: 'Duración' }]} /></div>
  </div>
  <Filas {canciones} {origen} />
</Pantalla>

<style>
  .barra { display: flex; flex-wrap: wrap; align-items: end; gap: var(--e3); margin-bottom: var(--e3); }
  p { margin: 0 auto 0 0; padding-bottom: var(--e2); color: var(--texto-suave); }
  .orden { width: 12rem; }
  span { margin-left: var(--e2); }
</style>
