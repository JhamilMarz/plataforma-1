<!-- Botón para elegir uno o varios mp3. -->
<script lang="ts" module>
  import { notificar } from '@plataforma/ui'
  import { subidas } from './subidas.svelte.ts'
  export function recibir(archivos: File[]) {
    const otros = subidas.agregar(archivos)
    if (otros > 0) notificar(otros === 1 ? 'Un archivo no es MP3 y se dejó afuera.' : `${otros} archivos no son MP3 y se dejaron afuera.`, { tipo: 'error' })
  }
</script>

<script lang="ts">
  import { Boton, Icono } from '@plataforma/ui'
  let entrada: HTMLInputElement
</script>

<Boton tono="principal" onclick={() => entrada.click()}><Icono nombre="subir" medida={18} /><span>Subir canciones</span></Boton>
<input bind:this={entrada} type="file" accept=".mp3,audio/mpeg" multiple hidden onchange={() => { recibir([...entrada.files ?? []]); entrada.value = '' }} />

<style>
  span { margin-left: var(--e2); }
</style>
