<script lang="ts">
  import { Archivo, Campo, ErrorApi, Ventana, notificar } from '@plataforma/ui'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { achicar } from './portada.ts'
  import type { Cancion } from './tipos.gen.ts'
  let { c, alCerrar }: { c: Cancion; alCerrar: () => void } = $props()
  // svelte-ignore state_referenced_locally
  let d = $state({ titulo: c.titulo, artista: c.artista, album: c.album, artista_album: c.artista_album, genero: c.genero, pista: c.pista ? String(c.pista) : '', anio: c.anio ? String(c.anio) : '' })
  let imagen = $state<File | null>(null)
  const numero = (s: string) => (/^\d*$/.test(s.trim()) ? Number(s) : -1) // -1 lo rechaza el servidor, con su mensaje

  async function guardar() {
    const jpeg = imagen && (await achicar(imagen))
    if (imagen && !jpeg) throw new ErrorApi(0, 'imagen', 'No se pudo leer la imagen. Prueba con un JPG o PNG.')
    await biblioteca.corregir(c.id, { ...d, pista: numero(d.pista), anio: numero(d.anio) })
    if (jpeg) await biblioteca.cambiarPortada(c.id, jpeg)
    notificar('Canción actualizada')
    alCerrar()
  }
</script>

<Ventana titulo="Editar datos" accion="Guardar" lado alGuardar={guardar} {alCerrar}>
  {#snippet children(errores)}
    <Campo etiqueta="Título" obligatorio bind:valor={d.titulo} error={errores.titulo} />
    <Campo etiqueta="Artista" bind:valor={d.artista} error={errores.artista} />
    <Campo etiqueta="Álbum" bind:valor={d.album} error={errores.album} />
    <Campo etiqueta="Artista del álbum" bind:valor={d.artista_album} error={errores.artista_album} ayuda="Solo si el álbum junta a varios, por ejemplo «Varios»." />
    <Campo etiqueta="Número de pista" inputmode="numeric" bind:valor={d.pista} error={errores.pista} />
    <Campo etiqueta="Año" inputmode="numeric" bind:valor={d.anio} error={errores.anio} />
    <Campo etiqueta="Género" bind:valor={d.genero} error={errores.genero} />
    <Archivo etiqueta="Otra portada" bind:archivo={imagen} tipos={['.jpg', '.jpeg', '.png', '.webp']} maximoMB={15} />
    <p>MP3 de {c.kbps} kbps, {(c.tamano / 1024 / 1024).toFixed(1)} MB. El archivo no cambia.</p>
  {/snippet}
</Ventana>

<style>
  p { margin: 0; color: var(--texto-suave); font-size: 0.875rem; }
</style>
