<!-- Elegir o soltar un archivo. Revisa tipo y tamaño; subirlo es del módulo. -->
<script lang="ts">
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'
  import Icono from './Icono.svelte'
  let { etiqueta, archivo = $bindable(), tipos, maximoMB = 5, error, ayuda, obligatorio }: PropsCampo & {
    archivo: File | null
    /** Extensiones: ['.pdf', '.jpg']. */
    tipos: string[]
    maximoMB?: number
  } = $props()

  let rechazo = $state('')
  let encima = $state(false)
  const medida = (n: number) => (n < 1024 * 1024 ? `${Math.max(1, Math.round(n / 1024))} KB` : `${(n / 1024 / 1024).toFixed(1)} MB`)

  function recibir(f: File | undefined) {
    if (!f) return
    rechazo = !tipos.some((t) => f.name.toLowerCase().endsWith(t)) ? `Ese archivo no sirve. Usa ${tipos.join(', ')}.` : f.size > maximoMB * 1024 * 1024 ? `Pesa ${medida(f.size)}. El máximo es ${maximoMB} MB.` : ''
    if (!rechazo) archivo = f
  }
</script>

<Envoltura {etiqueta} error={rechazo || error} ayuda={ayuda ?? `${tipos.join(', ')}, hasta ${maximoMB} MB`} {obligatorio}>
  {#snippet children(a)}
    <div class={['zona', { encima }]} role="presentation" ondragover={(e) => { e.preventDefault(); encima = true }} ondragleave={() => (encima = false)} ondrop={(e) => { e.preventDefault(); encima = false; recibir(e.dataTransfer?.files[0]) }}>
      <Icono nombre="subir" />
      <span>{#if archivo}<strong>{archivo.name}</strong> {medida(archivo.size)}{:else}Elige un archivo o suéltalo aquí{/if}</span>
      <input type="file" accept={tipos.join(',')} {...a} onchange={(e) => { recibir(e.currentTarget.files?.[0]); e.currentTarget.value = '' }} />
    </div>
    {#if archivo}<button type="button" onclick={() => (archivo = null)}>Quitar archivo</button>{/if}
  {/snippet}
</Envoltura>

<style>
  .zona { position: relative; display: flex; align-items: center; justify-content: center; gap: var(--e2); min-height: 5rem; padding: var(--e3); border: 1px dashed var(--borde-control); border-radius: var(--radio); background: var(--superficie); text-align: center; overflow-wrap: anywhere; }
  .zona:hover, .encima { border-color: var(--acento); background: var(--tenue); }
  .zona:focus-within { outline: 2px solid var(--acento); outline-offset: 2px; }
  input { position: absolute; inset: 0; opacity: 0; cursor: pointer; }
  button { justify-self: start; padding: var(--e1) 0; border: 0; background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
</style>
